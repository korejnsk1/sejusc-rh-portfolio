# SEJUSC RH V4

Reescrita do SEJUSC RH em **Go + React**, rodando em containers Docker,
reaproveitando o banco de dados do SEJUSC RH V3 — reorganizado e com
criptografia de campo para dados sensíveis.

## Stack

| Camada     | Tecnologia |
|------------|------------|
| Backend    | Go 1.23, [chi](https://github.com/go-chi/chi) (router), `database/sql` + [sqlx](https://github.com/jmoiron/sqlx), [golang-migrate](https://github.com/golang-migrate/migrate) |
| Frontend   | React 19 + Vite (JSX), CSS por componente, React Router |
| Banco      | MySQL 8.4 |
| Auth       | JWT (access + refresh), senha com bcrypt |
| Containers | Docker / Docker Compose |

> **Responsabilidades:** o frontend (`frontend/`) é mantido pelo Ricardo
> Costa. O backend, banco e infraestrutura Docker (`backend/`,
> `docker-compose.yml`) são desta frente. `frontend/Dockerfile`,
> `frontend/nginx.conf` e `frontend/.dockerignore` foram adicionados aqui
> só para containerizar o app dele — sem tocar no código React.

## Estrutura

```
.
├── backend/                 Go — API REST
│   ├── cmd/api/main.go      ponto de entrada
│   ├── internal/
│   │   ├── config/          carrega e valida variáveis de ambiente/segredos
│   │   ├── crypto/          criptografia de campo (AES-256-GCM) + blind index
│   │   ├── database/        conexão MySQL + runner de migrations
│   │   ├── bootstrap/       seed do admin inicial (idempotente)
│   │   ├── models/          structs de domínio (texto claro) e *Row (banco)
│   │   ├── repository/      único lugar que criptografa/decriptografa
│   │   ├── middleware/      auth (JWT), logging estruturado
│   │   └── server/          router (chi) e *http.Server
│   ├── migrations/          schema versionado (embutido no binário)
│   └── Dockerfile
├── frontend/                 React (Ricardo) — SPA
│   ├── src/lib/api.js        cliente HTTP; BASE_URL default = http://localhost:8080
│   ├── Dockerfile             build multi-stage -> nginx (adicionado aqui)
│   └── nginx.conf             serve o build e faz proxy de /api -> backend (adicionado aqui)
├── docker-compose.yml
├── .env.example
└── scripts/gen-secrets.{ps1,sh}
```

## Por que o banco está "reorganizado e criptografado"

Analisei o dump do V3 (`sejusc_rh_v3_backup_*.sql`, tabela `usuarios`) e
encontrei um problema real: a coluna `senha` era `varchar(50)` — não cabe
nem um hash bcrypt (60 caracteres), o que indica senha em texto claro.
Além disso, CPF, RG, PIS, dados bancários, endereço, telefone e contatos de
emergência estavam todos em texto claro em várias tabelas.

O schema novo (`backend/migrations/000001_init_schema.up.sql`) corrige isso:

- **Sem coluna de senha em texto claro.** `usuarios.password_hash` guarda
  apenas hash bcrypt, gerado e comparado no backend
  (`internal/handlers/auth_handler.go`).
- **Campos sensíveis nunca em texto claro no banco.** CPF, RG, PIS, título
  de eleitor, endereço, telefone, contato de emergência, nome dos pais,
  dados bancários e salário são criptografados com **AES-256-GCM** antes do
  `INSERT`/`UPDATE` e só decriptografados depois do `SELECT`, exclusivamente
  dentro de `internal/repository/*` (ver `internal/crypto/crypto.go` para o
  porquê dessa escolha vs. apenas criptografar o disco).
- **Busca por CPF sem expor o valor.** Como o AES-GCM usa nonce aleatório
  (mesmo CPF gera ciphertexts diferentes a cada vez), buscas e
  `UNIQUE` por CPF usam uma coluna irmã `cpf_hash` — um HMAC-SHA256
  determinístico ("blind index"), nunca reversível.
- **Auditoria estruturada.** `historico_logs` (texto livre) virou
  `audit_logs` (quem, quando, em qual entidade, de onde, com diff em JSON).
- **Timestamps e soft delete** (`created_at`/`updated_at`/`deleted_at`) em
  todas as tabelas principais — nada é apagado de verdade por engano.
- **Nomenclatura consistente** (snake_case, nomes descritivos: `template` →
  `document_templates`, `funcionario_ferias`/`funcionario_transferencias`
  com FKs explícitas, etc.).

⚠️ **Migração dos dados existentes do V3 ainda não está automatizada.** O
dump do V3 tem dados em texto claro num schema diferente; importar exige um
script one-off que leia o dump antigo, criptografe campo a campo com a
mesma `FIELD_ENCRYPTION_KEY` deste ambiente, e insira no schema novo. Isso
não foi gerado ainda porque depende de decisões (quais tabelas importar, o
que fazer com `usuarios.senha` em texto claro — forçar reset de senha no
primeiro acesso é o mais seguro).

## Como rodar

1. **Gere os segredos** (nunca reutilize os do `.env.example`):

   ```powershell
   powershell -File scripts/gen-secrets.ps1
   ```

   Cole o resultado no seu `.env` (copiado de `.env.example`; o `.env` real
   nunca vai pro git — veja `.gitignore`).

2. **Suba os containers:**

   ```bash
   docker compose up --build
   ```

   Isso sobe o MySQL, aplica as migrations automaticamente no boot do
   backend, semeia o usuário admin inicial (a partir de `SEED_ADMIN_*` no
   `.env`) e sobe o frontend.

3. **Acesse:**
   - Frontend: http://localhost:8080
   - API: http://localhost:8001/api/health (só acessível de `localhost`)
   - Login inicial: matrícula `admin`, senha em `SEED_ADMIN_PASSWORD` no
     `.env`.

## Notas de implementação

- **Go local não detectado na máquina que gerou este scaffold** —
  `backend/go.mod` foi escrito à mão (sem `go.sum`); o `Dockerfile` roda
  `go mod tidy` dentro do build para resolver e fixar as versões. Se
  alguém tiver o Go instalado localmente, rode `cd backend && go mod tidy`
  uma vez e commite o `go.sum` gerado, para builds reprodutíveis sem
  depender de rede a cada `docker build`.
- **Escopo do backend:** exemplos completos e funcionais para `usuarios`
  (auth) e `funcionarios` (CRUD básico com todos os campos sensíveis
  criptografados) — o padrão a seguir para as demais entidades
  (`estagiarios`, `beneficiarios`, `documentos` etc., já com schema pronto
  nas migrations).
- **CORS** está restrito a `CORS_ALLOWED_ORIGIN` (por padrão,
  `http://localhost:8080`) — ajuste no `.env` se o frontend rodar em outra
  origem.
- **Frontend em dev** (`npm run dev`, porta 5173): `src/lib/api.js` usa
  `http://localhost:8080` como padrão quando `VITE_API_URL` não está
  definida — ou seja, mesmo rodando o Vite fora do Docker, as chamadas de
  API batem no nginx do container (`docker compose up` precisa estar de
  pé). Para apontar direto pro backend Go em dev, defina
  `VITE_API_URL=http://localhost:8001` num `.env` dentro de `frontend/`.
