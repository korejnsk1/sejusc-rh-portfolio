#!/usr/bin/env bash
# Importa um dump do SEJUSC RH V3 (schema `sistema_frequenciarh`, texto
# claro) para o banco criptografado do V4, usando backend/cmd/importv3.
#
# O que este script faz, passo a passo:
#   1. Sobe (ou reaproveita) o serviço `db` deste projeto via docker
#      compose.
#   2. Sobe um container MariaDB TEMPORÁRIO (`mysql_v3_legacy`) na mesma
#      rede, e carrega o dump nele. Nunca conecta direto num banco V3 de
#      produção — sempre trabalha em cima do arquivo de dump que você já
#      baixou.
#   3. Builda a imagem de build do backend (tem toolchain Go) e roda
#      `go run ./cmd/importv3` dentro dela, também na mesma rede, para
#      que enxergue tanto o `db` (destino) quanto o `mysql_v3_legacy`
#      (origem).
#   4. Remove o container temporário no final (sucesso ou falha).
#
# Pré-requisitos:
#   - .env já preenchido (DB_*, FIELD_ENCRYPTION_KEY, BLIND_INDEX_KEY —
#     ver .env.example / scripts/gen-secrets.sh).
#   - Rodar a partir da raiz do repositório.
#
# Uso:
#   bash scripts/import_v3.sh caminho/para/dump.sql [--force]
#
# --force: importa mesmo que o banco de destino já tenha dados em
# usuarios/funcionarios/estagiarios (ver guardDestinoVazio em
# backend/cmd/importv3/main.go). Sem --force, o comando aborta para não
# duplicar dados por engano.
set -euo pipefail

DUMP_FILE="${1:-}"
FORCE_FLAG=""
if [[ "${2:-}" == "--force" ]]; then
  FORCE_FLAG="--force"
fi

if [[ -z "$DUMP_FILE" ]]; then
  echo "Uso: bash scripts/import_v3.sh caminho/para/dump.sql [--force]" >&2
  exit 1
fi
if [[ ! -f "$DUMP_FILE" ]]; then
  echo "Arquivo não encontrado: $DUMP_FILE" >&2
  exit 1
fi
if [[ ! -f .env ]]; then
  echo ".env não encontrado — copie .env.example, preencha e gere os segredos com scripts/gen-secrets.sh antes de importar." >&2
  exit 1
fi

LEGACY_CONTAINER="mysql_v3_legacy_import"
LEGACY_ROOT_PASSWORD="import-temp-$(date +%s)"
LEGACY_DB="sistema_frequenciarh"
BUILDER_IMAGE="sejuscrh-import-builder"

cleanup() {
  echo "Removendo container temporário $LEGACY_CONTAINER..."
  docker rm -f "$LEGACY_CONTAINER" >/dev/null 2>&1 || true
}
trap cleanup EXIT

echo "==> Subindo o serviço db (destino V4)..."
docker compose up -d db

echo "==> Descobrindo a rede docker do projeto..."
NETWORK="$(docker network ls --filter label=com.docker.compose.project=sejuscrh-v4 --format '{{.Name}}' | head -n1)"
if [[ -z "$NETWORK" ]]; then
  echo "Não encontrei a rede docker do projeto sejuscrh-v4. O serviço db subiu corretamente?" >&2
  exit 1
fi
echo "    rede: $NETWORK"

echo "==> Aguardando db ficar saudável..."
until [[ "$(docker compose ps db --format '{{.Health}}')" == "healthy" ]]; do
  sleep 2
done

echo "==> Subindo MariaDB temporário para receber o dump do V3..."
docker rm -f "$LEGACY_CONTAINER" >/dev/null 2>&1 || true
docker run -d --name "$LEGACY_CONTAINER" --network "$NETWORK" \
  -e MARIADB_ROOT_PASSWORD="$LEGACY_ROOT_PASSWORD" \
  -e MARIADB_DATABASE="$LEGACY_DB" \
  mariadb:10.6 >/dev/null

echo "==> Aguardando MariaDB temporário aceitar conexões..."
for i in $(seq 1 60); do
  if docker exec "$LEGACY_CONTAINER" mariadb -uroot -p"$LEGACY_ROOT_PASSWORD" -e "SELECT 1" >/dev/null 2>&1; then
    break
  fi
  sleep 2
  if [[ "$i" == 60 ]]; then
    echo "MariaDB temporário não respondeu a tempo." >&2
    exit 1
  fi
done

echo "==> Carregando o dump ($DUMP_FILE) no container temporário..."
docker exec -i "$LEGACY_CONTAINER" mariadb -uroot -p"$LEGACY_ROOT_PASSWORD" "$LEGACY_DB" < "$DUMP_FILE"

echo "==> Buildando a imagem de build do backend (toolchain Go)..."
docker build --target build -t "$BUILDER_IMAGE" ./backend

echo "==> Rodando a importação..."
docker run --rm --network "$NETWORK" \
  --env-file .env \
  -e DB_HOST=db \
  -e DB_PORT=3306 \
  "$BUILDER_IMAGE" \
  sh -c "cd /src && go run ./cmd/importv3 --source-dsn='root:${LEGACY_ROOT_PASSWORD}@tcp(${LEGACY_CONTAINER}:3306)/${LEGACY_DB}?parseTime=true&charset=utf8mb4' ${FORCE_FLAG}"

echo "==> Importação concluída."
