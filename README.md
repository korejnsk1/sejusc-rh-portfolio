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
>
> **Conectando o frontend na API:** ver [API.md](API.md) — todas as rotas,
> formato de request/response, papéis e regras de acesso, sem precisar ler
> Go. O backend já está pronto pra conectar: CORS libera tanto
> `localhost:8081` (build containerizado) quanto `localhost:5173`
> (`npm run dev` do Vite rodando fora do container).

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
│   ├── src/lib/api.js        cliente HTTP; BASE_URL default = http://localhost:8081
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

## Deploy

Este sistema fica hospedado no mesmo servidor do **hub GTI**
(`10.0.0.10`), então:

- **Porta pública: 8081** (`FRONTEND_PORT` no `.env`). Escolhida para não
  colidir com o que o hub GTI já usa nessa máquina.
- O backend nunca é exposto além de `127.0.0.1` no host — só o nginx do
  frontend fala com ele, via rede interna do `docker-compose`. Se `8001`
  (`BACKEND_PORT`) colidir com outro serviço local do host, troque só essa
  variável, sem tocar em código.
- Antes do primeiro `docker compose up` em produção, confirme com quem
  administra o hub GTI que `8081`/`8001` estão livres nesse host
  (`ss -tlnp` ou `docker ps` no servidor).
- `CORS_ALLOWED_ORIGIN` em produção deve apontar para
  `http://10.0.0.10:8081` (ou o domínio, se houver um na frente).

## Papéis de usuário (RBAC)

Três papéis, aplicados em `usuarios.role` e checados em
`internal/middleware.RequireRole` nas rotas do backend:

| Papel        | Vê tudo | Edita (funcionários, estagiários, documentos...) | Gerencia usuários |
|--------------|:-------:|:-------------------------------------------------:|:------------------:|
| `admin`      | ✅ | ✅ | ✅ (único papel que pode) |
| `rh`         | ✅ | ✅ | ❌ |
| `secretaria` | ✅ | ❌ (somente leitura) | ❌ |

- O admin inicial (semeado via `SEED_ADMIN_*`) sempre nasce com
  `role=admin`. Os demais usuários (rh/secretaria) são cadastrados por ele
  depois — a rota de gestão de usuários (`POST /api/usuarios`, só
  `admin`) ainda não foi implementada neste scaffold, é o próximo passo
  natural para vocês criarem as contas da Secretária e do RH.
- Todo endpoint de escrita novo (`POST`/`PUT`/`DELETE`) deve seguir o
  padrão já usado em `/funcionarios` em
  [internal/server/router.go](backend/internal/server/router.go): rota de
  leitura fora do `RequireRole` (qualquer papel autenticado), rota de
  escrita dentro de `middleware.RequireRole("admin", "rh")`.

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
   - Frontend: http://localhost:8081
   - API: http://localhost:8001/api/health (só acessível de `localhost`)
   - Login inicial: CPF em `SEED_ADMIN_CPF`, senha em `SEED_ADMIN_PASSWORD`
     no `.env` — o sistema autentica por **CPF**, não por matrícula (a
     matrícula continua existindo como identificador interno, mas ninguém
     digita ela pra entrar; ver `frontend/src/pages/Login.jsx` e
     `AuthHandler.Login`).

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
  `http://localhost:8081`) — ajuste no `.env` se o frontend rodar em outra
  origem.
- **Frontend em dev** (`npm run dev`, porta 5173): `src/lib/api.js` usa
  `http://localhost:8081` como padrão quando `VITE_API_URL` não está
  definida — ou seja, mesmo rodando o Vite fora do Docker, as chamadas de
  API batem no nginx do container (`docker compose up` precisa estar de
  pé). Para apontar direto pro backend Go em dev, defina
  `VITE_API_URL=http://localhost:8001` num `.env` dentro de `frontend/`.
