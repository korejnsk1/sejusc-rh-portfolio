// Comando importv3 migra os dados legados do SEJUSC RH V3 (schema
// `sistema_frequenciarh`, texto claro) para o schema criptografado do V4.
//
// Não faz parte da aplicação em execução — é uma ferramenta de operação
// única, rodada manualmente (ver scripts/import_v3.sh) apontando para:
//   - SOURCE_DSN: um MySQL com o dump do V3 já carregado (ex.: um
//     container temporário `mysql_v3_legacy`, nunca o banco de produção
//     direto — sempre trabalhe em cima de uma cópia).
//   - as mesmas variáveis de ambiente (.env) que o backend usa para o
//     banco V4 (DB_HOST, DB_NAME, ..., FIELD_ENCRYPTION_KEY,
//     BLIND_INDEX_KEY) — reaproveita internal/config e internal/crypto
//     para que os dados fiquem criptografados exatamente como o backend
//     esperaria ao lê-los de volta.
//
// Por segurança e para nunca perder trabalho por engano, o comando se
// recusa a rodar se o banco de destino já tiver dados em usuarios,
// funcionarios ou estagiarios — a menos que --force seja passado.
//
// Tabelas migradas: usuarios, funcionarios, estagiarios, beneficiarios,
// funcionario_ferias, funcionario_transferencias, feriados_municipais.
//
// Tabelas propositalmente NÃO migradas (dados/artefatos amarrados ao
// filesystem do servidor antigo ou de baixo valor para testes locais):
// documentos, arquivos_pdf, arquivos_zip, template, historico_logs. Se
// algum dia forem necessárias, seguem o mesmo padrão deste arquivo.
package main

import (
	"crypto/rand"
	"database/sql"
	"flag"
	"fmt"
	"log"
	"strings"
	"time"

	_ "github.com/go-sql-driver/mysql"
	"github.com/jmoiron/sqlx"
	"golang.org/x/crypto/bcrypt"

	"sejuscrh-v4/backend/internal/config"
	"sejuscrh-v4/backend/internal/crypto"
	"sejuscrh-v4/backend/internal/validate"
)

// O V3 guarda a senha original num formato desconhecido/curto demais
// pra ser um hash bcrypt confiável (varchar(50) — bcrypt puro já ocupa
// 60 caracteres), e mesmo que fosse, reaproveitar a senha antiga de uma
// conta real não é desejável (sem saber a política de segurança/uso que
// ela teve no sistema antigo). Em vez disso: CADA usuário importado
// recebe uma senha temporária aleatória PRÓPRIA (nunca compartilhada
// entre contas — ver novaSenhaHash) e primeiro_acesso=1, forçando troca
// no primeiro login (o mesmo fluxo que já existe para usuários criados
// pelo admin). As senhas geradas são impressas num relatório ao final,
// pra você repassar a cada pessoa por um canal seguro — nunca gravadas
// em arquivo nem persistidas além da saída do comando.
const (
	senhaGeradaTamanho = 12
	// Sem caracteres ambíguos (0/O, 1/I/l) — mesmo cuidado do gerador de
	// senha do frontend (frontend/src/lib/generatePassword.js), só que
	// aqui com crypto/rand (CSPRNG) em vez de Math.random(): são
	// credenciais reais de produção, não uma senha de teste local.
	senhaGeradaCharset = "ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnpqrstuvwxyz23456789!@#$%"
)

func main() {
	sourceDSN := flag.String("source-dsn", "", "DSN do MySQL de origem (V3), ex.: root:root@tcp(mysql_v3_legacy:3306)/sistema_frequenciarh?parseTime=true&charset=utf8mb4")
	force := flag.Bool("force", false, "permite importar mesmo se o banco de destino já tiver dados")
	flag.Parse()

	if *sourceDSN == "" {
		log.Fatal("importv3: --source-dsn é obrigatório")
	}

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("importv3: config inválida: %v", err)
	}

	src, err := sqlx.Connect("mysql", *sourceDSN)
	if err != nil {
		log.Fatalf("importv3: falha ao conectar na origem (V3): %v", err)
	}
	defer src.Close()

	dst, err := sqlx.Connect("mysql", cfg.MySQLDSN())
	if err != nil {
		log.Fatalf("importv3: falha ao conectar no destino (V4): %v", err)
	}
	defer dst.Close()

	if !*force {
		if err := guardDestinoVazio(dst); err != nil {
			log.Fatalf("importv3: %v\n(passe --force para importar mesmo assim — cuidado, pode duplicar dados)", err)
		}
	}

	enc, err := crypto.NewEncryptor(cfg.FieldEncryptionKey)
	if err != nil {
		log.Fatalf("importv3: %v", err)
	}
	blindKey := cfg.BlindIndexKey

	imp := &importer{
		src:             src,
		enc:             enc,
		blindKey:        blindKey,
		cpfHashesVisto:  map[string]map[string]bool{}, // tabela -> hash -> visto
		setorIDsPorNome: map[string]int64{},
	}

	tx, err := dst.Beginx()
	if err != nil {
		log.Fatalf("importv3: falha ao iniciar transação: %v", err)
	}
	// Nota: log.Fatal/Fatalf chama os.Exit, que NÃO roda `defer` — por
	// isso, ao contrário do resto do código do projeto, cada erro abaixo
	// faz um rollback explícito antes de log.Fatalf (em vez de confiar
	// num único `defer tx.Rollback()`), garantindo a transação desfeita
	// mesmo em saída abrupta, sem depender do servidor MySQL detectar a
	// conexão caída para reverter sozinho.
	fail := func(etapa string, err error) {
		_ = tx.Rollback()
		log.Fatalf("importv3: %s: %v", etapa, err)
	}

	usuarioIDs, err := imp.importUsuarios(tx)
	if err != nil {
		fail("usuarios", err)
	}
	funcionarioIDs, err := imp.importFuncionarios(tx, usuarioIDs)
	if err != nil {
		fail("funcionarios", err)
	}
	if err := imp.importEstagiarios(tx, usuarioIDs); err != nil {
		fail("estagiarios", err)
	}
	if err := imp.importBeneficiarios(tx, funcionarioIDs); err != nil {
		fail("beneficiarios", err)
	}
	if err := imp.importFuncionarioFerias(tx, funcionarioIDs); err != nil {
		fail("funcionario_ferias", err)
	}
	if err := imp.importFuncionarioTransferencias(tx, funcionarioIDs); err != nil {
		fail("funcionario_transferencias", err)
	}
	if err := imp.importFeriadosMunicipais(tx); err != nil {
		fail("feriados_municipais", err)
	}

	if err := tx.Commit(); err != nil {
		log.Fatalf("importv3: falha ao confirmar transação: %v", err)
	}

	fmt.Println()
	fmt.Println("=== Importação concluída ===")
	fmt.Printf("usuarios importados: %d\n", len(usuarioIDs))
	fmt.Printf("funcionarios importados: %d\n", len(funcionarioIDs))
	imp.imprimirSenhasGeradas()
	imp.imprimirAvisos()
}

// gerarSenhaAleatoria sorteia uma senha de senhaGeradaTamanho caracteres
// de senhaGeradaCharset usando crypto/rand (CSPRNG) — nunca math/rand,
// que não é seguro pra segredo nenhum.
func gerarSenhaAleatoria() (string, error) {
	buf := make([]byte, senhaGeradaTamanho)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("gerando senha aleatória: %w", err)
	}
	out := make([]byte, senhaGeradaTamanho)
	for i, b := range buf {
		out[i] = senhaGeradaCharset[int(b)%len(senhaGeradaCharset)]
	}
	return string(out), nil
}

// novaSenhaHash gera uma senha aleatória própria pra este usuário,
// registra em imp.senhasGeradas (pro relatório final) e devolve o hash
// bcrypt pronto pra gravar em password_hash. `nome`/`matricula` só
// identificam a linha no relatório — nunca o CPF, mesmo padrão de nunca
// expor CPF em log/saída usado no resto do projeto.
func (imp *importer) novaSenhaHash(nome, matricula string) (string, error) {
	senha, err := gerarSenhaAleatoria()
	if err != nil {
		return "", err
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(senha), bcrypt.DefaultCost)
	if err != nil {
		return "", fmt.Errorf("gerando hash de senha: %w", err)
	}
	imp.senhasGeradas = append(imp.senhasGeradas, relatorioSenha{Nome: nome, Matricula: matricula, Senha: senha})
	return string(hash), nil
}

// relatorioSenha é uma linha do relatório final de senhas geradas —
// nunca inclui CPF de propósito.
type relatorioSenha struct {
	Nome      string
	Matricula string
	Senha     string
}

func (imp *importer) imprimirSenhasGeradas() {
	if len(imp.senhasGeradas) == 0 {
		return
	}
	fmt.Println()
	fmt.Println("=== Senhas temporárias geradas (repasse por canal seguro — cada uma força troca no primeiro login) ===")
	for _, s := range imp.senhasGeradas {
		fmt.Printf("%-40s %-20s %s\n", s.Nome, s.Matricula, s.Senha)
	}
	fmt.Println()
	fmt.Println("Esta lista NÃO fica salva em nenhum arquivo — copie agora, distribua com segurança, e não deixe este terminal com o histórico exposto.")
}

// guardDestinoVazio evita reimportar em cima de dados já existentes por
// engano (duplicaria linhas com o mesmo id explícito e provavelmente
// falharia em chaves únicas, mas de forma confusa).
func guardDestinoVazio(dst *sqlx.DB) error {
	for _, tabela := range []string{"usuarios", "funcionarios", "estagiarios"} {
		var n int
		if err := dst.Get(&n, "SELECT COUNT(*) FROM "+tabela); err != nil {
			return fmt.Errorf("checando tabela %s: %w", tabela, err)
		}
		if n > 0 {
			return fmt.Errorf("tabela %s já tem %d linha(s) — banco de destino não está vazio", tabela, n)
		}
	}
	return nil
}

type importer struct {
	src *sqlx.DB
	enc *crypto.Encryptor

	blindKey []byte

	// senhasGeradas acumula uma linha por usuário importado, pro
	// relatório final (ver novaSenhaHash/imprimirSenhasGeradas).
	senhasGeradas []relatorioSenha

	// cpfHashesVisto rastreia hashes de CPF já usados por tabela, para não
	// violar a UNIQUE KEY em cpf_hash quando o V3 tem CPFs duplicados ou
	// mal formatados (dado real de produção nunca é perfeitamente limpo).
	// Quando um CPF colide ou é inválido, a linha ainda é importada — só o
	// hash fica NULL (perde a garantia de unicidade/busca por esse
	// registro, mas não perde o dado).
	cpfHashesVisto map[string]map[string]bool

	// setorIDsPorNome faz o get-or-create de setores (antes um VARCHAR
	// livre em funcionarios/estagiarios, agora uma tabela própria — ver
	// migrations/000004_setores) durante a importação: cacheia o id já
	// resolvido pra cada nome de lotação visto, pra não repetir a
	// consulta a cada linha. Ver resolverSetorID em tables.go.
	setorIDsPorNome map[string]int64

	avisos []string
}

func (imp *importer) avisar(formato string, args ...any) {
	imp.avisos = append(imp.avisos, fmt.Sprintf(formato, args...))
}

func (imp *importer) imprimirAvisos() {
	if len(imp.avisos) == 0 {
		return
	}
	fmt.Printf("\n%d aviso(s) durante a importação:\n", len(imp.avisos))
	for _, a := range imp.avisos {
		fmt.Println(" - " + a)
	}
}

// cpfEncAndHash criptografa um CPF de origem e calcula o blind index,
// tratando formato inválido e duplicidade (ver cpfHashesVisto acima).
// `tabela` e `id` são usados só para as mensagens de aviso (nunca o CPF
// em si, que não deve aparecer em logs).
func (imp *importer) cpfEncAndHash(tabela string, id int64, cpfRaw sql.NullString) (cpfEnc, cpfHash *string, err error) {
	if !cpfRaw.Valid || strings.TrimSpace(cpfRaw.String) == "" {
		return nil, nil, nil
	}
	encVal, err := imp.enc.Encrypt(cpfRaw.String)
	if err != nil {
		return nil, nil, fmt.Errorf("criptografando cpf de %s#%d: %w", tabela, id, err)
	}

	if !validate.CPF(cpfRaw.String) {
		imp.avisar("%s#%d: CPF de origem não passa na validação (dígito verificador) — valor criptografado e mantido, mas sem índice de busca/unicidade", tabela, id)
		return &encVal, nil, nil
	}

	hash := crypto.BlindIndex(imp.blindKey, cpfRaw.String)
	if imp.cpfHashesVisto[tabela] == nil {
		imp.cpfHashesVisto[tabela] = map[string]bool{}
	}
	if imp.cpfHashesVisto[tabela][hash] {
		imp.avisar("%s#%d: CPF duplicado dentro da mesma tabela na origem — valor criptografado e mantido, mas sem índice de busca/unicidade nesta linha (a primeira ocorrência ficou com o índice)", tabela, id)
		return &encVal, nil, nil
	}
	imp.cpfHashesVisto[tabela][hash] = true
	return &encVal, &hash, nil
}

// encPtr criptografa um campo opcional, retornando nil se vazio/nulo —
// helper para os muitos campos *_enc que só copiam o valor de origem.
func (imp *importer) encPtr(ns sql.NullString) (*string, error) {
	if !ns.Valid || ns.String == "" {
		return nil, nil
	}
	v, err := imp.enc.Encrypt(ns.String)
	if err != nil {
		return nil, err
	}
	return &v, nil
}

// resolverSetorID resolve o id do setor a partir do nome livre vindo do
// V3 (get-or-create): reaproveita o id já cacheado se esse nome já foi
// visto nesta importação; senão, insere um setor novo — ou, se outra
// linha já inseriu esse mesmo nome primeiro, recupera o id existente via
// o idiom `ON DUPLICATE KEY UPDATE id = LAST_INSERT_ID(id)` (atômico,
// sem race mesmo sem o cache). Nome vazio/nulo devolve nil (funcionário/
// estagiário sem setor).
func (imp *importer) resolverSetorID(tx *sqlx.Tx, nome sql.NullString) (*int64, error) {
	if !nome.Valid || strings.TrimSpace(nome.String) == "" {
		return nil, nil
	}
	n := strings.TrimSpace(nome.String)
	if id, ok := imp.setorIDsPorNome[n]; ok {
		return &id, nil
	}

	res, err := tx.Exec(`INSERT INTO setores (nome) VALUES (?) ON DUPLICATE KEY UPDATE id = LAST_INSERT_ID(id)`, n)
	if err != nil {
		return nil, fmt.Errorf("resolvendo setor %q: %w", n, err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return nil, fmt.Errorf("obtendo id do setor %q: %w", n, err)
	}
	imp.setorIDsPorNome[n] = id
	return &id, nil
}

func nullStrPtr(ns sql.NullString) *string {
	if !ns.Valid || ns.String == "" {
		return nil
	}
	v := ns.String
	return &v
}

// nullTimePtr converte um sql.NullTime de origem para *time.Time,
// tratando como NULL tanto a ausência de valor quanto as datas
// "zero"/inválidas que o MySQL legado permitia gravar (ex.: '0000-00-00',
// comum em dados antigos com sql_mode permissivo) — o driver as escaneia
// como time.Time{} (ano 1), que o MySQL 8 em modo estrito do V4 rejeita
// na escrita ("Incorrect date value: '0000-00-00'").
func nullTimePtr(nt sql.NullTime) *time.Time {
	if !nt.Valid || nt.Time.Year() <= 1 {
		return nil
	}
	v := nt.Time
	return &v
}

// simNaoParaBool converte o padrão de texto livre "SIM"/"NÃO" usado no V3
// (estagiarios.pcd, estagiarios.laudo_medico) para o TINYINT(1) do V4.
func simNaoParaBool(ns sql.NullString) bool {
	return ns.Valid && strings.EqualFold(strings.TrimSpace(ns.String), "SIM")
}

// mapRoleUsuario traduz o ENUM do V3 ('admin','editor','viewer') para o
// ENUM do V4 ('admin','rh','secretaria'). Editor tinha permissão de
// edição plena no V3 (equivalente a RH no V4); viewer era somente
// leitura (equivalente a secretaria).
func mapRoleUsuario(v3role string) string {
	switch v3role {
	case "admin":
		return "admin"
	case "editor":
		return "rh"
	default:
		return "secretaria"
	}
}

// normalizarMatricula descarta o valor-lixo 'NOT NULL' que ficou gravado
// como DEFAULT da coluna no V3 (erro de definição de schema lá — o valor
// literal da string "NOT NULL" foi usado como default em vez de uma
// constraint de verdade) e gera uma matrícula provisória única quando a
// origem não tem nada aproveitável, já que o V4 exige matrícula
// UNIQUE/NOT NULL.
func normalizarMatricula(id int64, ns sql.NullString) string {
	v := strings.TrimSpace(ns.String)
	if !ns.Valid || v == "" || strings.EqualFold(v, "NOT NULL") || strings.EqualFold(v, "NOTNULL") {
		return fmt.Sprintf("IMPORTADO-%d", id)
	}
	return v
}

// mapStatusFuncionario normaliza o texto livre de status do V3 para o
// ENUM fechado do V4. Quando não reconhece o valor original, cai em
// "ativo" (opção mais segura para não esconder um servidor ativo de
// verdade) e devolve o texto original para ser preservado em
// outras_anotacoes, em vez de simplesmente descartado.
func mapStatusFuncionario(ns sql.NullString) (status string, perdido string) {
	if !ns.Valid || strings.TrimSpace(ns.String) == "" {
		return "ativo", ""
	}
	v := strings.ToLower(strings.TrimSpace(ns.String))
	switch {
	case strings.Contains(v, "inativ"), strings.Contains(v, "deslig"), strings.Contains(v, "demit"), strings.Contains(v, "exonerad"), strings.Contains(v, "aposentad"):
		return "desligado", ""
	case strings.Contains(v, "féria"), strings.Contains(v, "feria"):
		return "ferias", ""
	case strings.Contains(v, "afast"), strings.Contains(v, "licen"):
		return "afastado", ""
	case strings.Contains(v, "ativ"):
		return "ativo", ""
	default:
		return "ativo", ns.String
	}
}
