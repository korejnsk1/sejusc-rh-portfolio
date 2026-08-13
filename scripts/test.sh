#!/usr/bin/env bash
# Roda a suíte de testes do backend inteira: unitários (sem dependência
# externa) + integração (repository/handlers contra um MySQL de teste de
# verdade — ver internal/testsupport).
#
# Sobe um MySQL efêmero dedicado a testes (nunca o banco de
# desenvolvimento/produção), roda `go test` contra ele dentro da imagem
# de build do backend (tem a toolchain Go), e derruba o container no
# final (sucesso ou falha).
#
# Uso:
#   bash scripts/test.sh              # tudo
#   bash scripts/test.sh ./internal/repository/...   # só um pacote
#
# IMPORTANTE: `-p 1` (pacotes em série, não em paralelo) é obrigatório —
# os testes de internal/repository e internal/server compartilham o MESMO
# banco de teste; rodar os pacotes em paralelo faz um truncar/inserir
# enquanto o outro está no meio de um teste, gerando falhas
# intermitentes que não são bug de produto nenhum, só corrida entre
# pacotes de teste na mesma tabela.
set -euo pipefail

PACOTES="${1:-./...}"
LEGACY_CONTAINER="mysql_test_backend"
ROOT_PASSWORD="testroot"
DB_NAME="sejuscrh_v4_test"
BUILDER_IMAGE="sejuscrh-import-builder"

cleanup() {
  echo "Removendo MySQL de teste ($LEGACY_CONTAINER)..."
  docker rm -f "$LEGACY_CONTAINER" >/dev/null 2>&1 || true
}
trap cleanup EXIT

echo "==> Descobrindo a rede docker do projeto..."
NETWORK="$(docker network ls --filter label=com.docker.compose.project=sejuscrh-v4 --format '{{.Name}}' | head -n1)"
if [[ -z "$NETWORK" ]]; then
  echo "Não encontrei a rede docker do projeto sejuscrh-v4 — suba o stack primeiro (docker compose up -d db)." >&2
  exit 1
fi

echo "==> Subindo MySQL de teste..."
docker rm -f "$LEGACY_CONTAINER" >/dev/null 2>&1 || true
docker run -d --name "$LEGACY_CONTAINER" --network "$NETWORK" \
  -e MYSQL_ROOT_PASSWORD="$ROOT_PASSWORD" \
  -e MYSQL_DATABASE="$DB_NAME" \
  mysql:8.4 >/dev/null

echo "==> Aguardando MySQL de teste aceitar conexões..."
for i in $(seq 1 40); do
  if docker exec "$LEGACY_CONTAINER" mysqladmin ping -uroot -p"$ROOT_PASSWORD" --silent 2>/dev/null; then
    break
  fi
  sleep 2
  if [[ "$i" == 40 ]]; then
    echo "MySQL de teste não respondeu a tempo." >&2
    exit 1
  fi
done

echo "==> Buildando a imagem de build do backend (toolchain Go)..."
docker build --target build -t "$BUILDER_IMAGE" ./backend

echo "==> Rodando os testes ($PACOTES)..."
docker run --rm --network "$NETWORK" \
  -e TEST_DB_HOST="$LEGACY_CONTAINER" \
  -e TEST_DB_PORT=3306 \
  -e TEST_DB_USER=root \
  -e TEST_DB_PASSWORD="$ROOT_PASSWORD" \
  -e TEST_DB_NAME="$DB_NAME" \
  "$BUILDER_IMAGE" \
  sh -c "cd /src && go build ./... && go vet ./... && go test -p 1 $PACOTES"

echo "==> Testes concluídos."
