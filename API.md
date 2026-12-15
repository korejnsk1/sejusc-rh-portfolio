# API — SEJUSC RH V4

Referência de todas as rotas do backend, pra conectar o frontend sem
precisar ler o código Go. Base URL:

- Em container (nginx proxeando `/api`): `http://localhost:8081/api`
- Rodando `npm run dev` fora do container: `http://localhost:8081/api` também
  (o `api.js` já aponta pra lá por padrão — CORS libera `:5173` explicitamente,
  ver `backend/internal/config/config.go`)

## Envelope de resposta

Toda resposta é `{"data": ...}` (sucesso) ou `{"error": "mensagem"}` (erro).
**Não é o corpo puro** — sempre acesse `.data`/`.error`, nunca o JSON raiz
direto. O `api.js` atual do frontend faz `return res.json()` sem desembrulhar
— vai precisar ajustar pra `const { data, error } = await res.json()` (ou
similar) antes de consumir a API de verdade.

```json
// sucesso
{ "data": { "id": 42 } }

// erro
{ "error": "CPF inválido" }
```

Status HTTP usados: `200` OK, `201` Created, `400` corpo/validação inválida,
`401` não autenticado, `403` autenticado mas sem permissão, `404` não
encontrado, `409` conflito (duplicado, ex.: CPF já cadastrado), `500` erro
interno (logado no backend com `request_id`, mensagem genérica pro cliente).

## Autenticação

JWT em `Authorization: Bearer <access_token>`. Access token dura 15min
(`JWT_ACCESS_TTL`), refresh token 7 dias (`JWT_REFRESH_TTL`).

**Login é por CPF, não por matrícula** — bate com a tela
`frontend/src/pages/Login.jsx`, que só coleta CPF. Aceita com ou sem
pontuação (`"123.456.789-00"` ou `"12345678900"`).

### `POST /api/auth/login` — público

```json
// request
{ "cpf": "123.456.789-00", "senha": "..." }

// response 200
{ "data": { "access_token": "...", "refresh_token": "...", "expires_in": 900 } }
```
`401` se CPF/senha errados (mensagem genérica, não revela se o CPF existe),
`403` se a conta está desativada (`ativo=false`).

Depois de **5 tentativas seguidas com senha errada para o mesmo CPF**, a
conta fica bloqueada por **15 minutos** — mesmo com a senha certa, o login
volta `429` nesse período (`Retry-After` no header). É bloqueio por
CONTA, independente de IP; login bem-sucedido zera a contagem. Ver
`internal/handlers/login_lockout.go`.

## Rate limiting

Toda a API (não só login) é limitada por IP de origem — padrão **120
requisições/minuto, rajada de 40** (`RATE_LIMIT_RPM`/`RATE_LIMIT_BURST`
no `.env`). Acima disso, `429` com header `Retry-After`. Ver
`internal/middleware/ratelimit.go`.

### `POST /api/auth/refresh` — público (valida o refresh token, não usa header)

Troca um refresh token válido por um par novo (rotação — o antigo não é
reaproveitado). Papel e status da conta são relidos do banco a cada troca:
se o admin mudou o papel do usuário ou desativou a conta, isso já vale
nesse refresh, sem esperar o access token antigo expirar.

```json
// request
{ "refresh_token": "..." }

// response 200 — mesmo shape do login
{ "data": { "access_token": "...", "refresh_token": "...", "expires_in": 900 } }
```

### `GET /api/auth/me` — autenticado

Retorna a conta do usuário logado (útil pra hidratar sessão após reload).

```json
{ "data": {
  "id": 1, "nome": "Administrador", "matricula": "admin", "role": "admin",
  "cpf": "111.444.777-35", "primeiro_acesso": true, "termo_aceito": false,
  "ativo": true, "created_at": "2026-08-12T17:40:17Z", "updated_at": "..."
} }
```

⚠️ `primeiro_acesso: true` significa que o usuário precisa trocar a senha
(`PUT /api/auth/senha`) antes de usar o resto do sistema — **o backend não
bloqueia isso ainda**, é o frontend que precisa checar esse campo depois do
login/`/me` e redirecionar pra tela de troca de senha antes de liberar
qualquer outra tela.

### `PUT /api/auth/senha` — autenticado

Troca a própria senha. Exige a senha atual (mesmo no primeiro acesso — a
senha inicial foi comunicada pelo admin fora do sistema).

```json
// request
{ "senha_atual": "...", "senha_nova": "..." }   // senha_nova: 8–72 caracteres

// response 200
{ "data": { "status": "senha atualizada" } }
```
`401` se `senha_atual` estiver errada.

### `POST /api/auth/logout` — autenticado

Revoga todas as sessões do usuário: qualquer refresh token emitido antes
desta chamada deixa de funcionar (`401 "sessão encerrada"` no próximo
`/api/auth/refresh`), mesmo que ainda não tenha expirado. O access token
em uso continua válido até expirar sozinho (até 15min) — o frontend deve
descartar o token localmente também, não depender só disso.

```json
{ "data": { "status": "sessão encerrada" } }
```

### `POST /api/auth/aceitar-termo` — autenticado

Marca `termo_aceito=true` e `data_termo_aceito=agora` pra o usuário
logado. Sem corpo de requisição.

```json
{ "data": { "status": "termo aceito" } }
```

## Papéis (RBAC)

| Papel | Lê tudo | Cria/edita/desliga (funcionários, estagiários, sub-recursos) | Gerencia usuários |
|---|:---:|:---:|:---:|
| `admin` | ✅ | ✅ | ✅ |
| `rh` | ✅ | ✅ | ❌ |
| `secretaria` | ✅ | ❌ (403 em qualquer POST/PUT/DELETE) | ❌ |

## Funcionários

Modelo `Funcionario` (campos podem vir `null`/ausentes quando não
preenchidos — não confundir com obrigatório):

```jsonc
{
  "id": 1, "nome": "Joana Servidora", "matricula": "1234", "vinculo": "efetivo",
  "cargo": "Analista", "funcao": null,
  "setor_id": 3, "secretaria_lotacao": "GTI", // setor_id é o campo de ESCRITA; secretaria_lotacao é só leitura (nome resolvido — ver seção Setores)
  "status": "ativo", // ativo | ferias | afastado | desligado
  "horario_entrada": "08:00:00", "horario_saida": "14:00:00", "carga_horaria": "30h semanais",
  "cpf": "111.444.777-35", "rg": "...", "orgao_emissor": "...", "pis": "...",
  "titulo_eleitor": "...", "endereco": "...", "telefone": "...",
  "contato_emergencia": "...", "nome_pai": "...", "nome_mae": "...",
  "vencimento_salario": "...", // string, não number — é dado sensível criptografado
  "data_nascimento": "1990-03-20", // "AAAA-MM-DD", nunca RFC3339
  "sexo": "...", "estado_civil": "...", "data_admissao": "2020-01-05",
  "cadastrado_por": null,
  "created_at": "2026-08-12T...Z", "updated_at": "2026-08-12T...Z"
}
```

**Datas são sempre `"AAAA-MM-DD"`** (`data_nascimento`, `data_admissao`,
e as dos sub-recursos abaixo) — não RFC3339. Um `<input type="date">`
manda exatamente esse formato, sem conversão nenhuma necessária.

| Rota | Papel mínimo | Descrição |
|---|---|---|
| `GET /api/funcionarios` | qualquer autenticado | lista, ver filtros abaixo |
| `GET /api/funcionarios/{id}` | qualquer autenticado | um registro |
| `POST /api/funcionarios` | admin/rh | cria — `{"id": N}` |
| `PUT /api/funcionarios/{id}` | admin/rh | **substituição completa** — manda o objeto inteiro, não um patch. `status` é obrigatório no corpo |
| `DELETE /api/funcionarios/{id}` | admin/rh | desliga (soft delete — não apaga, `status` vira `desligado`) |
| `POST /api/funcionarios/{id}/restaurar` | admin/rh | reverte o desligamento |

Filtros de `GET /api/funcionarios` (querystring, todos opcionais):
`nome` (busca parcial), `cargo`, `setor_id`, `status`, `vinculo`
(exatos), `incluir_desligados=true` (por padrão desligados ficam de fora),
`limit` (padrão 50, máx 200), `offset`.

```json
// GET /api/funcionarios?cargo=Analista&limit=20 → 200
{ "data": { "items": [ /* Funcionario[] */ ], "total": 37 } }
```

### Sub-recursos de um funcionário

Mesma política de acesso do funcionário pai (leitura livre, escrita
admin/rh). `DataNascimento`/`DataTransferencia` também em `"AAAA-MM-DD"`.

| Rota | Descrição |
|---|---|
| `GET /api/funcionarios/{id}/beneficiarios` | lista dependentes |
| `POST /api/funcionarios/{id}/beneficiarios` | `{"nome": "...", "parentesco": "...", "data_nascimento": "..."}` → `{"id": N}` |
| `DELETE /api/funcionarios/{id}/beneficiarios/{beneficiarioID}` | remove |
| `GET /api/funcionarios/{id}/ferias` | lista períodos de férias |
| `POST /api/funcionarios/{id}/ferias` | `{"periodo_aquisicao": "2025-2026", "periodo_utilizacao": "jan/2027"}` → `{"id": N}` |
| `DELETE /api/funcionarios/{id}/ferias/{feriasID}` | remove |
| `GET /api/funcionarios/{id}/transferencias` | lista histórico de lotação |
| `POST /api/funcionarios/{id}/transferencias` | `{"data_transferencia": "...", "para_setor_id": N}` → `{"id": N}` — ver nota abaixo |
| `DELETE /api/funcionarios/{id}/transferencias/{transferenciaID}` | remove (só o registro de histórico — não desfaz a mudança de setor) |

`404` se `{id}` do funcionário não existir (ou estiver desligado) ao criar
um sub-recurso.



**`POST .../transferencias` faz duas coisas numa transação só:** grava o
histórico **e** atualiza `funcionarios.setor_id` de verdade — antes só
fazia a primeira parte (bug corrigido). O corpo manda só `para_setor_id`
(precisa existir e estar `ativo` em `/api/setores` — `404`/`400` senão);
o setor de origem (`de_lotacao` no histórico) é resolvido automaticamente
a partir do setor atual do funcionário, o cliente não manda isso.

### Documentos anexados

Upload/download de arquivos (RG digitalizado, diploma, atestado etc.)
vinculados a exatamente um funcionário OU um estagiário. Conteúdo nunca
passa pelo MySQL — só metadados (nome, tipo, checksum, tamanho); o
arquivo em si fica em disco.

| Rota | Papel mínimo | Descrição |
|---|---|---|
| `GET /api/funcionarios/{id}/documentos` (`?incluir_arquivados=true`) | qualquer autenticado | lista documentos do funcionário (só `ativo` por padrão) |
| `GET /api/estagiarios/{id}/documentos` (`?incluir_arquivados=true`) | qualquer autenticado | idem, para estagiário |
| `POST /api/documentos` | admin/rh | upload — `multipart/form-data` |
| `GET /api/documentos/{id}` | qualquer autenticado | baixa o arquivo (`404` se removido) |
| `PUT /api/documentos/{id}/arquivar` | admin/rh | `status` → `arquivado` |
| `PUT /api/documentos/{id}/reativar` | admin/rh | `status` → `ativo` |
| `DELETE /api/documentos/{id}` | admin/rh | exclusão lógica (`status` → `removido`, arquivo continua em disco) |

`POST /api/documentos` — campos do form (não é JSON, é multipart):
- `arquivo` (obrigatório): o arquivo em si.
- `funcionario_id` **ou** `estagiario_id` (exatamente um dos dois, obrigatório).
- `tipo_documento` (opcional, texto livre — ex.: `"RG"`, `"Diploma"`).

Limites: até **10 MiB**, extensões `.pdf`, `.jpg`, `.jpeg`, `.png`, `.doc`,
`.docx` (checado pela extensão do nome do arquivo, não pelo conteúdo —
suficiente pro caso de uso, ver comentário em
`internal/validate/documento.go`).

```jsonc
{ "data": {
  "id": 7, "nome_original": "rg_frente.pdf",
  "checksum_sha256": "d211de...", "tamanho_bytes": 245678,
  "tipo_documento": "RG", "funcionario_id": 42, "estagiario_id": null,
  "status": "ativo", "enviado_por": 1, "created_at": "2026-08-13T12:20:34Z"
} }
```

No download, o backend recalcula o SHA-256 do que está em disco e recusa
servir (`500`) se não bater com o `checksum_sha256` gravado no upload —
sinal de corrupção do arquivo em disco.

## Templates de documento

Modelos `.docx` com placeholders `{{campo}}` (declaração, atestado,
ofício) usados pra gerar um documento já preenchido com os dados de um
funcionário/estagiário. Diferente de "Documentos anexados" acima: aqui o
`.docx` do MODELO fica no banco (`document_templates.conteudo`, BLOB —
não em disco), e "gerar" não persiste nada — é transformação pura, pode
ser repetido quantas vezes quiser, sempre com os dados mais atuais.

| Rota | Papel mínimo | Descrição |
|---|---|---|
| `GET /api/document-templates` | qualquer autenticado | lista templates (sem o `.docx` em si) |
| `POST /api/document-templates` | admin/rh | upload — `multipart/form-data` |
| `DELETE /api/document-templates/{id}` | admin/rh | exclusão física (sem soft-delete — nada referencia um template por FK) |
| `GET /api/document-templates/{id}/gerar` (`?tipo_pessoa=&pessoa_id=&ano=`) | qualquer autenticado | gera o `.docx` preenchido e devolve pra download |
| `POST /api/document-templates/{id}/gerar-lote` | admin/rh | gera o mesmo modelo pra várias pessoas e devolve um `.zip` |

O modelo "Declaração Anual de Bens" já vem cadastrado (migration 000013).

`POST /api/document-templates` — campos do form (multipart):
- `arquivo` (obrigatório): o `.docx` do modelo. Rejeitado (`400`) se não
  for um `.docx` válido (zip com `word/document.xml`) — testado no
  upload, não só na hora de gerar.
- `nome` (opcional — padrão: nome do arquivo sem a extensão).
- `tipo` (opcional, texto livre — o frontend usa `declaracao`/
  `atestado`/`oficio`/`outro`, mas o backend não valida um conjunto
  fechado).

Limite: até **5 MiB**, só `.docx`.

`GET /api/document-templates/{id}/gerar` — query params:
- `tipo_pessoa` (obrigatório): `"funcionario"` ou `"estagiario"`.
- `pessoa_id` (obrigatório): id do funcionário/estagiário.
- `ano` (opcional, padrão: ano atual): valor de `{{ano}}`.

Resposta: o `.docx` gerado (`Content-Type:
application/vnd.openxmlformats-officedocument.wordprocessingml.document`,
`Content-Disposition: attachment`), não o envelope `{data}` de costume —
mesmo padrão de `GET /api/funcionarios/{id}/frequencia`.

`POST /api/document-templates/{id}/gerar-lote` — corpo JSON:

```jsonc
{ "tipo_pessoa": "funcionario", "pessoa_ids": [1, 2, 3], "ano": 2027 } // ano opcional
```

Até 2000 pessoas por lote; ids repetidos são ignorados. Resposta: um `.zip`
(`application/zip`) com um `.docx` por pessoa. Se algum id não existir,
responde `404` dizendo qual e não gera nada.

Placeholders disponíveis hoje (comparação case-insensitive —
`{{NOME}}` e `{{nome}}` são equivalentes):

| Placeholder | Funcionário | Estagiário |
|---|---|---|
| `{{nome}}` | ✅ | ✅ |
| `{{cpf}}` | ✅ (formatado `000.000.000-00`) | ✅ (formatado) |
| `{{cargo}}` | ✅ | ✅ |
| `{{setor}}` | ✅ | ✅ |
| `{{matricula}}` | ✅ | ✅ (é o RA) |
| `{{funcao}}` | ✅ | — |
| `{{vinculo}}` | ✅ (rótulo: "Efetivo"/"Em Comissão") | — |
| `{{curso}}` | — | ✅ |
| `{{data_atual}}` | ✅ (data da geração, `dd/mm/aaaa`) | ✅ |
| `{{ano}}` | ✅ (ano de referência informado, ou o atual) | ✅ |
| `{{lotacao}}` | ✅ (`EXECUTIVA/SETOR`, ex.: `SECEX/GERH`) | ✅ |

**Só funcionário** (adicionados 18/08/2026, motivados por uma Ficha
Funcional real trazida pelo usuário — ver BACKLOG.md item 3):

| Placeholder | Origem |
|---|---|
| `{{endereco}}`, `{{telefone}}`, `{{rg}}`, `{{orgao_emissor}}`, `{{pis}}`, `{{titulo_eleitor}}`, `{{zona_secao}}`, `{{contato_emergencia}}`, `{{nome_pai}}`, `{{nome_mae}}`, `{{carteira_profissional}}` | campos já existentes na tabela `funcionarios`, nunca mapeados pro Go até agora |
| `{{naturalidade}}`, `{{nacionalidade}}`, `{{raca}}`, `{{tipo_sanguineo}}`, `{{servico_militar}}` | idem |
| `{{sexo}}` | rótulo "Masculino"/"Feminino" |
| `{{estado_civil}}` | texto livre, como cadastrado |
| `{{pcd}}` | "Sim"/"Não" |
| `{{pcd_tipo}}` | texto livre |
| `{{grau_instrucao}}` | rótulo em português (ex.: "Superior Completo") — lista fechada, ver `migrations/000007_ficha_funcional` |
| `{{carga_horaria}}`, `{{horario_entrada}}`, `{{horario_saida}}`, `{{descanso_semanal}}` | jornada |
| `{{data_nascimento}}`, `{{data_admissao}}`, `{{data_nomeacao}}`, `{{data_posse}}`, `{{data_publicacao}}`, `{{inicio_atividades}}`, `{{data_desligamento}}` | formatadas `dd/mm/aaaa`, vazio se não preenchido |
| `{{doe_nomeacao}}`, `{{doe_desligamento}}` | texto livre |
| `{{executiva_pasta}}` | **derivado**, não é campo próprio — sobe a cadeia `setor_pai_id` do setor do funcionário até achar o setor de topo e usa o nome dele (ver `SetorRepository.ResolverExecutivaPasta`); setor sem hierarquia cadastrada devolve o próprio nome |
| `{{beneficiario1_nome}}` … `{{beneficiario5_nome}}`, `{{beneficiarioN_parentesco}}`, `{{beneficiarioN_nascimento}}` (N de 1 a 5) | os beneficiários do funcionário (mesmo endpoint de `/funcionarios/{id}/beneficiarios`), ordenados por nome; slots sem beneficiário correspondente ficam com valor vazio — nunca sobra `{{beneficiarioN_nome}}` literal por causa de "faltar" beneficiário |

Um placeholder no template sem correspondência na tabela acima (ex.:
erro de digitação) **não vira espaço em branco** — o texto
`{{assim_mesmo}}` continua literal no documento gerado, pra quem gerou
perceber o problema.

**Nota de segurança, decisão deliberada:** diferente da Frequência
(que nunca inclui CPF — arquivo fica em disco fora do banco
criptografado), aqui o CPF entra no documento gerado. Mesmo nível de
exposição que já existia em `GET /funcionarios/{id}`/`GET
/estagiarios/{id}` (qualquer papel autenticado já lê o CPF em texto
claro por ali) — gerar um documento não abre acesso a nada que a pessoa
já não tivesse.

## Estagiários

Mesmíssimo padrão de Funcionários — rotas, filtros, formato de resposta e
regra de acesso idênticos, só trocando `/funcionarios` por `/estagiarios`.

```jsonc
{
  "id": 1, "nome": "Carlos Estagiario", "cargo": null,
  "setor_id": 3, "secretaria_lotacao": "GTI", // mesmo padrão de Funcionário: setor_id na escrita, secretaria_lotacao só leitura
  "curso": "Ciência da Computação",
  "periodo_ano": null, "turno_modalidade": null, "status": "ativo",
  "ra": "20231234", "cpf": "111.444.777-35",
  "nome_emergencia": "Maria Mae", "parentesco_emergencia": null,
  "contato_emergencia": "(92)99999-0000",
  "banco": "Bradesco", "agencia": "1234", "conta_corrente": "56789-0",
  "valor_bolsa": "1200.00", "auxilio_transporte": null,
  "etnia_raca": null, "tipo_sanguineo": null, "estado_civil": null,
  "pcd": false, "tipo_deficiencia": null, "laudo_medico": false,
  "data_inicio_curso": null, "data_fim_curso": null,
  "inicio_contrato": null, "final_contrato": null,
  "data_inicio_estagio": "2026-02-01", "data_fim_estagio": "2027-02-01",
  // usados na folha de frequência (ver seção Frequência) — existiam na
  // migration desde o início mas só passaram a ser lidos/escritos agora
  "horario": "08:00 às 14:00", "horario_entrada": "08:00", "horario_saida": "14:00",
  "recesso_inicio": null, "recesso_final": null,
  "cadastrado_por": null, "created_at": "...", "updated_at": "..."
}
```

| Rota | Papel mínimo |
|---|---|
| `GET /api/estagiarios` (`?nome=`, `?curso=`, `?setor_id=`, `?status=`, `?incluir_desligados=`, `?limit=`, `?offset=`) | qualquer autenticado |
| `GET /api/estagiarios/{id}` | qualquer autenticado |
| `POST /api/estagiarios` | admin/rh |
| `PUT /api/estagiarios/{id}` (substituição completa, `status` obrigatório) | admin/rh |
| `DELETE /api/estagiarios/{id}` (soft delete) | admin/rh |
| `POST /api/estagiarios/{id}/restaurar` | admin/rh |
| `GET /api/estagiarios/{id}/documentos` | qualquer autenticado |

Documentos anexados (upload/download) ficam documentados na seção
"Documentos anexados" logo abaixo de Funcionários — mesma rota
`POST /api/documentos` serve os dois, só troca `funcionario_id` por
`estagiario_id` no form.

## Busca global

`GET /api/busca?q=...&limit=...` — autenticado, qualquer papel. Busca
unificada de funcionários e estagiários por **nome, matrícula ou cargo**
(matrícula só existe em funcionário — estagiário nunca teve esse campo,
nem no V3), alimenta o `CommandPalette.jsx`. `q` é obrigatório (`400` se
vazio); `limit` é opcional, padrão 10, máximo 50.

Resultado mesclado e ordenado por nome (funcionários e estagiários juntos,
não em blocos separados). **Nunca inclui CPF** nem qualquer campo
criptografado — é busca rápida, não cadastro completo (esse já existe via
`GET /api/funcionarios/{id}` / `GET /api/estagiarios/{id}`).

```json
{ "data": { "items": [
  { "tipo": "funcionario", "id": 1, "nome": "FULANO DE TAL",
    "matricula": "123.456-7 A", "cargo": "ASSESSOR IV",
    "secretaria_lotacao": "SECID/UNIDADE MÓVEL", "status": "ativo" },
  { "tipo": "estagiario", "id": 32, "nome": "CICLANA DA SILVA",
    "cargo": "ESTAGIÁRIO", "secretaria_lotacao": "SEDCA", "status": "arquivado" }
] } }
```

## Setores

Catálogo de setores/lotações da secretaria — antes um texto livre repetido
em cada funcionário/estagiário (`secretaria_lotacao`), agora uma entidade
própria referenciada por `setor_id`. Sem rota de `DELETE`: "remover" um
setor é desativá-lo (`ativo: false`) — não pode sumir de verdade porque
funcionários/estagiários já cadastrados apontam pra ele; um setor
desativado só fica de fora de **novas** atribuições (`400` se tentar usar
o id dele em `POST/PUT` de funcionário/estagiário/transferência), quem já
estava nele continua normalmente.

```json
// Setor
{ "id": 3, "nome": "GTI", "ativo": true, "created_at": "...", "updated_at": "..." }
```

| Rota | Papel mínimo | Descrição |
|---|---|---|
| `GET /api/setores` (opcional `?ativo=true\|false`) | qualquer autenticado | lista — leitura livre, usada nos formulários de funcionário/estagiário |
| `POST /api/setores` — `{"nome": "..."}` | admin/rh | cria → `{"id": N}`. `409` se o nome já existir |
| `PUT /api/setores/{id}` — `{"nome": "...", "ativo": true\|false}` | admin/rh | substituição completa (nome + ativo) |

## Configurações

Linha única (`id` sempre `1`) de configurações globais do sistema — hoje só
a URL do painel Power BI embutido no Dashboard (antes hard-coded no
frontend). Leitura livre — todo mundo que abre o Dashboard precisa ler
`painel_bi_url` —, escrita só admin.

```json
// Configuração
{ "id": 1, "painel_bi_url": "https://app.powerbi.com/view?r=...", "updated_por": 1, "updated_at": "..." }
```

| Rota | Papel mínimo | Descrição |
|---|---|---|
| `GET /api/configuracoes` | qualquer autenticado | lê a configuração atual |
| `PUT /api/configuracoes/painel-bi` — `{"painel_bi_url": "https://..."}` | admin | `400` se a URL não for `http(s)` válida |

## Feriados

Usados pelo calendário e, por baixo dos panos, pelo cálculo de dias úteis
da folha de frequência.

```json
// Feriado
{ "id": 1, "estado": "AM", "data": "2026-08-15", "descricao": "Feriado Teste", "ponto_facultativo": false }
```

| Rota | Papel mínimo |
|---|---|
| `GET /api/feriados` (opcional `?ano=2026`) | qualquer autenticado |
| `POST /api/feriados` — `{"estado", "data", "descricao"?, "ponto_facultativo"?}` | admin/rh |
| `DELETE /api/feriados/{id}` | admin/rh |

`409` se já existir feriado pro mesmo estado+data.

## Frequência

A funcionalidade central do sistema (era literalmente chamado
"sistema_frequenciarh" no V3): folha de frequência individual em PDF e
lotes por setor em ZIP. **Gerar é admin/rh; baixar (já gerado) é qualquer
papel autenticado** — mesmo padrão de leitura-livre/escrita-restrita do
resto da API.

O PDF replica o documento oficial da SEJUSC (timbrado do órgão, grade Matutino/Vespertino com Entrada/Assinatura/Saída/
Assinatura x2 por dia, mês calendário completo por página). Dias são
classificados como útil, sábado, domingo, feriado ou ponto facultativo —
feriados nacionais/estaduais (AM) são calculados automaticamente
(`internal/frequencia/feriados_nacionais.go`) e mesclados com os
municipais cadastrados em `/api/feriados`.

⚠️ O PDF **nunca** contém CPF — só nome, matrícula, cargo, função,
lotação e horário. O arquivo fica em disco (volume `arquivos_data`), fora
do banco criptografado, então decidimos não colocar nele nenhum dado que
exigiria a mesma proteção que tem no MySQL.

**Limitação conhecida:** férias não são marcadas automaticamente na folha
ainda (precisaria de datas exatas de início/fim, que o schema atual não
guarda — `funcionario_ferias` é texto livre).

### Funcionário — mês calendário

| Rota | Papel mínimo | Descrição |
|---|---|---|
| `POST /api/funcionarios/{id}/frequencia/gerar?ano=&mes=` | admin/rh | gera (ou regenera, sobrescrevendo) a folha daquele mês → `{"id", "caminho"}` |
| `GET /api/funcionarios/{id}/frequencia?ano=&mes=` | qualquer autenticado | baixa o PDF (`application/pdf`); `404` se ainda não foi gerado |
| `POST /api/frequencia/zip?ano=&mes=&setor_id=` | admin/rh | gera a folha de cada funcionário ativo do setor (reaproveitando as que já existem) e empacota num `.zip` → `{"id", "caminho", "total_funcionarios"}`. `setor_id` precisa existir (`404` senão) — não precisa estar `ativo`: é leitura, não atribuição nova |

### Estagiário — período 21 a 20 (não é mês calendário)

Mesmíssimo padrão de funcionário, mas `mes` é o mês de **início** do
período (dia 21 até o dia 20 do mês seguinte — confirmado contra a fonte
real do V3, `converte_estagiario.py`: só estagiário usa esse período).
`?mes=8&ano=2026` gera a folha de 21/08 a 20/09/2026. Sem matrícula/função
no PDF (não se aplicam); folha tem uma coluna "Horário" a mais por dia; e
marca **RECESSO** na grade quando o estagiário tem
`recesso_inicio`/`recesso_final` cadastrados e o dia cai dentro do
intervalo (prioridade: fim de semana > ponto facultativo > recesso >
feriado).

| Rota | Papel mínimo | Descrição |
|---|---|---|
| `POST /api/estagiarios/{id}/frequencia/gerar?ano=&mes=` | admin/rh | gera (ou regenera) a folha do período que começa em `mes`/`ano` → `{"id", "caminho"}` |
| `GET /api/estagiarios/{id}/frequencia?ano=&mes=` | qualquer autenticado | baixa o PDF; `404` se ainda não foi gerado |
| `POST /api/frequencia/zip/estagiarios?ano=&mes=&setor_id=` | admin/rh | gera a folha de cada estagiário ativo do setor e empacota num `.zip` → `{"id", "caminho", "total_estagiarios"}` |

### Lotes ZIP — listagem/download compartilhados

Lote de funcionário e de estagiário usam a mesma listagem/download
(gerar é que tem rota própria, porque lê de tabelas diferentes) —
distinguíveis pelo campo `tipo`: `"frequencia"` (funcionário) ou
`"frequencia_estagiario"` (estagiário).

| Rota | Papel mínimo | Descrição |
|---|---|---|
| `GET /api/frequencia/zip` (`?mes=`, `?ano=`, `?secretaria_lotacao=`, `?limit=`, `?offset=`) | qualquer autenticado | lista os lotes já gerados, dos dois tipos |
| `GET /api/frequencia/zip/{id}` | qualquer autenticado | baixa o `.zip` (`application/zip`) |

`ano`/`mes` são opcionais em todas as rotas de frequência — padrão é o
mês/ano atuais do servidor.

### Intervalo de dias dentro do mês (`dia_inicio`/`dia_fim`)

Todas as rotas de gerar/baixar acima (PDF e ZIP, funcionário e
estagiário) aceitam também `?dia_inicio=&dia_fim=` (opcionais) para gerar
a folha só de um intervalo de dias do mês `mes`/`ano` — ex.:
`?ano=2026&mes=11&dia_inicio=5&dia_fim=15`. Regras:

- Precisa valer `1 <= dia_inicio <= dia_fim <= último dia do mês` (`400` senão).
  Só um dos dois informado → o outro assume o 1º/último dia do mês.
- O cabeçalho da folha mostra `PERÍODO: 05/11 a 15/11` no lugar de `MÊS:`.
- O arquivo gerado ganha o sufixo `_05-15` (ex.: `2026-11_05-15.pdf`), então
  não sobrescreve a folha do mês inteiro — o `GET` de download precisa
  receber os mesmos `dia_inicio`/`dia_fim` usados no `POST` de geração.
- **Funcionário:** intervalo `1..último dia` é tratado como o mês inteiro (mesmo arquivo/cabeçalho).
- **Estagiário:** o intervalo usa os dias do mês calendário `mes` e
  **substitui** o período padrão "21 a 20".
- No lote ZIP, o campo `mes` do registro passa a ser o rótulo do período (`"05/11 a 15/11"`).

## Gestão de usuários (só `admin`)

```jsonc
// Usuario
{
  "id": 2, "nome": "Fulano RH", "matricula": "rh1", "role": "rh",
  "cargo": null, "cpf": "111.444.777-35", "primeiro_acesso": true,
  "termo_aceito": false, "ativo": true,
  "created_at": "...", "updated_at": "..."
}
```

| Rota | Descrição |
|---|---|
| `GET /api/usuarios` (`?role=admin\|rh\|secretaria`, `?ativo=true\|false`) | lista todas as contas |
| `POST /api/usuarios` | cria conta — ver corpo abaixo |
| `PUT /api/usuarios/{id}` | `{"nome": "...", "cargo": "...", "role": "...", "ativo": true}` — substituição completa desses 4 campos (não é patch parcial: manda todos de volta, `nome` é obrigatório). Nunca troca CPF nem senha |
| `POST /api/usuarios/{id}/resetar-senha` | `{"senha_temporaria": "..."}` — força troca no próximo login |

```json
// POST /api/usuarios
{
  "nome": "Fulano RH", "matricula": "rh1", "senha": "senhaTemporaria123",
  "role": "rh", "cargo": "Analista de RH", "cpf": "111.444.777-35"
}
// → 201 { "data": { "id": 3 } }
```
`cpf` é **obrigatório** (é a credencial de login) e validado (dígito
verificador). `senha` é a senha temporária inicial: 8–72 caracteres,
`primeiro_acesso` nasce `true`.

Duas travas em `PUT /api/usuarios/{id}`: o próprio admin não consegue
alterar a própria conta por essa rota (`400` — evita se rebaixar/desativar
sem querer), e o último admin ativo do sistema não pode ser
rebaixado/desativado (`409`).

## Dashboard

`GET /api/dashboard/metricas` — autenticado, qualquer papel (leitura
livre, nenhum campo sensível). Recalculado a cada chamada, sem cache.

```json
{ "data": {
  "funcionarios_ativos": 428,
  "estagiarios_ativos": 40,
  "funcionarios_em_ferias": 0,
  "aniversariantes_do_mes": [
    { "id": 69, "nome": "FULANO DE TAL", "cargo": "ASSESSOR III", "dia": 7 }
  ],
  "estagios_vencendo_em_30_dias": [
    { "id": 12, "nome": "CICLANA SILVA", "cargo": "ESTAGIÁRIA", "data_fim_estagio": "2026-09-01" }
  ]
} }
```

- `aniversariantes_do_mes`: só funcionários (estagiários nunca tiveram
  campo de data de nascimento, nem no V3), ordenado por dia.
- `estagios_vencendo_em_30_dias`: estagiários ativos com
  `data_fim_estagio` dentro dos próximos 30 dias (janela fixa por ora).
- `funcionarios_em_ferias`: conta por `status = 'ferias'` — não há uma
  métrica de "férias próximas" ainda porque o período de férias hoje é
  texto livre (`funcionario_ferias.periodo_utilizacao`), sem datas
  computáveis.
- Não inclui "documentos pendentes" — o módulo de Documentos (upload/
  download) ainda não existe (ver BACKLOG.md item 5).

## Auditoria (só `admin`)

Toda criação/edição/exclusão/restauração de funcionário, estagiário,
sub-recurso ou usuário, e todo login (sucesso ou falha), gera uma linha
aqui automaticamente — não precisa chamar nada explicitamente.

`GET /api/audit-logs` — filtros opcionais: `?usuario_id=`, `?entidade=`
(`funcionario`, `estagiario`, `usuario`, `beneficiario`, `ferias`,
`transferencia`, `sessao`), `?entidade_id=`, `?acao=` (`criar`,
`atualizar`, `excluir`, `restaurar`, `login`, `login_falhou`,
`trocar_senha`, `resetar_senha`, `trocar_papel`), `?de=AAAA-MM-DD`,
`?ate=AAAA-MM-DD`, `?limit=`, `?offset=`.

```json
{ "data": { "items": [ {
  "id": 5, "usuario_id": 1, "usuario_nome": "Administrador",
  "acao": "excluir", "entidade": "funcionario", "entidade_id": 1,
  "mensagem": "funcionário desligado",
  "ip_address": "172.20.0.1", "user_agent": "curl/8.12.1",
  "created_at": "2026-08-12T17:59:27Z"
} ], "total": 11 } }
```

⚠️ Por design, `mensagem`/`dados_novos` **nunca** contêm CPF, RG, dados
bancários, salário ou qualquer outro campo criptografado de
funcionário/estagiário/usuário — só um resumo com nome + cargo/curso (ver
`internal/audit/audit.go`). Para beneficiário/férias/transferência
(entidades sem campo sensível), `dados_novos` vem com o registro completo.

## `GET /api/health` — público

```json
{ "data": { "status": "ok" } }
```
Usado pelo healthcheck do container — `503` se o MySQL estiver fora do ar.
