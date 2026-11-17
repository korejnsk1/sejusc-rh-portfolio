package frequencia

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Storage grava e lê os arquivos gerados (PDF individual, ZIP em lote) em
// disco, num diretório persistente (ver ARQUIVOS_DIR na config e o volume
// `arquivos_data` no docker-compose.yml — sem volume, os arquivos somem
// toda vez que o container do backend é recriado).
//
// Só o CAMINHO relativo é guardado no banco (`arquivos_pdf.caminho_pdf`,
// `arquivos_zip.caminho_zip`) — mesma convenção do V3. O conteúdo em si
// nunca passa pelo MySQL.
type Storage struct {
	baseDir string
}

func NewStorage(baseDir string) *Storage {
	return &Storage{baseDir: baseDir}
}

// PathPDF monta o caminho relativo (determinístico, sem timestamp) de uma
// folha de frequência individual — sempre o mesmo caminho pro mesmo
// funcionário+mês+ano, então gerar de novo sobrescreve em vez de acumular
// arquivos órfãos.
//
// `recorte` (zero value = período padrão) entra no nome do arquivo — ver
// Recorte.Sufixo — pra folha de um intervalo de dias não sobrescrever a do
// mês inteiro. Vale o mesmo pras outras funções Path* abaixo.
func PathPDF(funcionarioID int64, ano, mes int, recorte Recorte) string {
	return filepath.ToSlash(filepath.Join("frequencia", "pdf", fmt.Sprintf("%d", funcionarioID), fmt.Sprintf("%04d-%02d%s.pdf", ano, mes, recorte.Sufixo())))
}

// PathZip monta o caminho relativo de um lote ZIP — inclui o setor no
// nome (sanitizado) pra não colidir entre setores diferentes no mesmo mês.
func PathZip(setor string, ano, mes int, recorte Recorte) string {
	safe := sanitizeFileComponent(setor)
	return filepath.ToSlash(filepath.Join("frequencia", "zip", fmt.Sprintf("%04d-%02d%s_%s.zip", ano, mes, recorte.Sufixo(), safe)))
}

// PathPDFEstagiario/PathZipEstagiario espelham PathPDF/PathZip, num
// diretório próprio ("pdf-estagiario"/"zip-estagiario") — necessário
// porque o id de um estagiário e o de um funcionário são sequências
// independentes (podem colidir), e um lote de estagiários do mesmo
// setor/mês de um lote de funcionários não pode sobrescrever o outro.
func PathPDFEstagiario(estagiarioID int64, ano, mes int, recorte Recorte) string {
	return filepath.ToSlash(filepath.Join("frequencia", "pdf-estagiario", fmt.Sprintf("%d", estagiarioID), fmt.Sprintf("%04d-%02d%s.pdf", ano, mes, recorte.Sufixo())))
}

func PathZipEstagiario(setor string, ano, mes int, recorte Recorte) string {
	safe := sanitizeFileComponent(setor)
	return filepath.ToSlash(filepath.Join("frequencia", "zip-estagiario", fmt.Sprintf("%04d-%02d%s_%s.zip", ano, mes, recorte.Sufixo(), safe)))
}

func (s *Storage) Save(relPath string, data []byte) error {
	abs := s.absPath(relPath)
	if err := os.MkdirAll(filepath.Dir(abs), 0o755); err != nil {
		return fmt.Errorf("frequencia: criar diretório: %w", err)
	}
	if err := os.WriteFile(abs, data, 0o644); err != nil {
		return fmt.Errorf("frequencia: gravar arquivo: %w", err)
	}
	return nil
}

func (s *Storage) Read(relPath string) ([]byte, error) {
	data, err := os.ReadFile(s.absPath(relPath))
	if err != nil {
		return nil, fmt.Errorf("frequencia: ler arquivo: %w", err)
	}
	return data, nil
}

func (s *Storage) Exists(relPath string) bool {
	_, err := os.Stat(s.absPath(relPath))
	return err == nil
}

func (s *Storage) absPath(relPath string) string {
	return filepath.Join(s.baseDir, filepath.FromSlash(relPath))
}

// sanitizeFileComponent troca qualquer coisa que não seja letra/número/
// hífen/underscore por "_" — evita que um valor de `secretaria_lotacao`
// vindo do banco (ex.: "SECEX/GTRAN", com barra) vire um caminho de
// diretório inesperado. Passa por RemoverAcentos antes: sem isso, uma
// lotação acentuada perderia as letras acentuadas em vez de virar o
// equivalente sem acento (mesmo problema que existia no nome de arquivo
// do funcionário dentro do ZIP, ver internal/handlers).
func sanitizeFileComponent(s string) string {
	var b strings.Builder
	for _, r := range RemoverAcentos(s) {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '-', r == '_':
			b.WriteRune(r)
		default:
			b.WriteRune('_')
		}
	}
	if b.Len() == 0 {
		return "geral"
	}
	return b.String()
}
