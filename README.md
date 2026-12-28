# SEJUSC RH

Sistema de gestão de pessoas para órgãos públicos. Reúne o cadastro de servidores e estagiários, as folhas de frequência em PDF, os documentos gerados a partir de modelos do Word e o calendário de feriados. Tudo fica com trilha de auditoria, e os dados pessoais são criptografados campo a campo no banco.

Foi criado para o setor de Recursos Humanos da **SEJUSC** (Secretaria de Estado de Justiça, Direitos Humanos e Cidadania do Amazonas). Substituiu um sistema anterior que guardava senhas e documentos em texto claro. Não depende de nada da secretaria: o nome do órgão, os setores, os modelos de documento e os feriados são cadastrados pela própria tela, então o sistema roda em qualquer órgão ou empresa.

> Esta é a versão pública para portfólio. Os dados, os endereços de servidor e a identidade visual do governo foram retirados do código e do histórico. As capturas abaixo usam pessoas e números inventados, criados por [`scripts/demo-data.mjs`](scripts/demo-data.mjs).

> **Licença:** o código está aberto para leitura e avaliação, não para uso. Instalar ou usar este sistema numa empresa ou órgão, copiar partes do código ou redistribuí-lo exige autorização por escrito. Veja [LICENSE](LICENSE).

![Dashboard](docs/screenshots/dashboard.png)

## O que o sistema faz

| Módulo | O que resolve |
|---|---|
| **Funcionários** | Ficha completa do servidor: documentos, dados bancários, lotação, vínculo (efetivo ou comissionado), horário, dependentes, férias e transferências entre setores. Filtros por situação (ativo, férias, afastado, desligado) e por lotação. |
| **Estagiários** | Curso, bolsa, vigência do contrato e recesso. O painel avisa quais contratos vencem nos próximos 30 dias. |
| **Frequência** | Gera a folha de ponto mensal em PDF de um servidor, de um setor inteiro ou dos estagiários, já com sábados, domingos e feriados marcados. Os lotes por setor saem num ZIP que fica disponível para download. |
| **Documentos** | O RH sobe um modelo `.docx` com marcadores como `{{nome}}` e `{{cargo}}`, e o sistema preenche os dados da pessoa sem mexer na formatação, no timbrado ou nas imagens do arquivo. |
| **Calendário** | Feriados nacionais calculados (inclusive os móveis, a partir da Páscoa), feriados estaduais e municipais cadastráveis e pontos facultativos. É a base dos dias úteis da frequência. |
| **Administração** | Usuários e papéis, setores, modelos de documento, redefinição de senha e a auditoria de tudo o que foi lido ou alterado. |

| | |
|---|---|
| ![Funcionários](docs/screenshots/funcionarios.png) | ![Estagiários](docs/screenshots/estagiarios.png) |
| ![Frequência](docs/screenshots/frequencia.png) | ![Calendário](docs/screenshots/calendario.png) |
| ![Documentos](docs/screenshots/documentos.png) | ![Auditoria](docs/screenshots/auditoria.png) |
| ![Tema escuro](docs/screenshots/dashboard-escuro.png) | ![Celular](docs/screenshots/mobile.png) |

Um exemplo de folha de frequência gerada, com o timbrado de exemplo, está em [`docs/exemplo-frequencia.pdf`](docs/exemplo-frequencia.pdf).

## Segurança e LGPD

O sistema guarda CPF, RG, PIS, endereço, contas bancárias e salário de todos os servidores. Por isso, a proteção desses dados é o centro do projeto:

- **Criptografia por campo (AES-256-GCM).** Os campos sensíveis são cifrados antes de entrar no banco e só são decifrados na camada de repositório (`backend/internal/repository`). Um dump do banco, ou um backup vazado, não mostra nenhum documento.
- **Busca por CPF sem revelar o CPF.** Como a cifra usa um nonce aleatório, o mesmo CPF gera um texto cifrado diferente a cada gravação. A busca e a regra de CPF único usam um *blind index*: um HMAC-SHA256 com chave própria, que não pode ser revertido.
- **Senhas com bcrypt.** Contas importadas ou redefinidas pelo administrador são obrigadas a trocar a senha no primeiro acesso, e a pessoa precisa aceitar o termo de uso antes de entrar.
- **Sessão com JWT de curta duração** e *refresh token*. O logout revoga no banco todas as sessões da conta.
- **Bloqueio por conta depois de várias senhas erradas**, verificado antes do bcrypt para não gastar CPU com força bruta. Há também um limite de requisições por IP em toda a API.
- **Três papéis (RBAC)**, verificados no servidor:

  | Papel | Lê | Edita cadastros | Gerencia usuários |
  |---|:-:|:-:|:-:|
  | `admin` | ✓ | ✓ | ✓ |
  | `rh` | ✓ | ✓ | |
  | `secretaria` | ✓ | | |

- **Auditoria estruturada**: quem fez, quando, de qual IP, em qual registro, e o que mudou em JSON.
- **Segredos só no ambiente.** As chaves são geradas por `scripts/gen-secrets`, e o backend não sobe se elas faltarem ou tiverem o tamanho errado.

## Stack

| Camada | Tecnologia |
|---|---|
| Backend | Go 1.23, [chi](https://github.com/go-chi/chi), [sqlx](https://github.com/jmoiron/sqlx), [golang-migrate](https://github.com/golang-migrate/migrate) (as migrations vão embutidas no binário), [go-pdf/fpdf](https://github.com/go-pdf/fpdf) |
| Frontend | React 19, Vite, React Router 7, Tailwind CSS 4, lucide-react |
| Banco | MySQL 8.4 |
| Infra | Docker Compose (banco, API e nginx servindo o build e fazendo o proxy de `/api`), GitHub Actions para os testes do backend |

```
backend/
  cmd/api/              ponto de entrada
  internal/crypto/      AES-256-GCM e blind index
  internal/repository/  único lugar que cifra e decifra
  internal/handlers/    HTTP (auth, funcionários, estagiários, frequência...)
  internal/frequencia/  PDF da folha, dias úteis, feriados
  internal/doctemplate/ preenchimento de modelos .docx
  internal/audit/       trilha de auditoria
  migrations/           schema versionado
frontend/src/           SPA em React
scripts/                segredos, importação do sistema antigo, dados de demonstração
```

A referência de todas as rotas da API está em [API.md](API.md).

## Como rodar

Você só precisa do Docker.

```bash
cp .env.example .env
sh scripts/gen-secrets.sh          # no Windows: powershell -File scripts/gen-secrets.ps1
# cole as chaves geradas no .env e defina SEED_ADMIN_CPF / SEED_ADMIN_PASSWORD
docker compose up --build
```

- Sistema: http://localhost:8081. A API fica atrás do nginx, em `/api`.
- Entre com o CPF e a senha do `SEED_ADMIN_*`. No primeiro acesso, o sistema pede a troca de senha e o aceite do termo.
- Dados de demonstração (com Node 18 ou mais recente): `node scripts/demo-data.mjs http://localhost:8081 <CPF do admin> <senha>`. O script cria 8 setores, 36 servidores e 14 estagiários fictícios pela API, então passa pela mesma criptografia que um cadastro de verdade.
- Testes do backend: `bash scripts/test.sh`, que sobe um MySQL descartável num contêiner.

### Para usar em outro órgão

O nome do órgão, os setores, os modelos de documento e o termo de uso ficam na própria interface ou no `.env`. Só dois pontos ainda refletem a origem do sistema:

- `backend/internal/frequencia/assets/timbrado_vertical.jpg` é o fundo da folha de frequência. Aqui vai um timbrado de exemplo; troque pela arte do seu órgão.
- Os feriados estaduais calculados são os do Amazonas (`feriados_nacionais.go`), e o calendário cadastra novos feriados com a UF AM. Os de outra UF podem ser cadastrados na tela de Calendário, ou a lista do arquivo pode ser trocada.

## Autoria

Desenvolvido na Gerência de Tecnologia da Informação (GTI) da SEJUSC.

- **Guilherme Oliveira** ([@korejnsk1](https://github.com/korejnsk1)): backend em Go, modelagem e criptografia do banco, geração de PDF e de documentos, importação do sistema anterior, Docker e CI.
- **Ricardo Costa** ([@astreuw](https://github.com/astreuw)), desenvolvedor e analista de cibersegurança: frontend em React (telas, navegação, temas claro e escuro, versão para celular).

## Licença

Todos os direitos reservados. Você pode ler o código e rodá-lo localmente com dados fictícios para avaliar o trabalho. Usar em produção, copiar ou redistribuir exige autorização por escrito: peça pelo perfil [@korejnsk1](https://github.com/korejnsk1). Termos completos em [LICENSE](LICENSE).
