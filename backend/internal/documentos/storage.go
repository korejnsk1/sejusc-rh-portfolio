// Package documentos grava e lê em disco os arquivos anexados a
// funcionários/estagiários (RG digitalizado, diploma, atestado etc.) — a
// contraparte de internal/frequencia/storage.go, mas para uploads
// arbitrários em vez de PDFs/ZIPs gerados pelo próprio sistema.
package documentos

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Storage grava e lê arquivos num diretório persistente (ARQUIVOS_DIR —
// mesmo volume `arquivos_data` usado por internal/frequencia, ver
// docker-compose.yml). Só o caminho relativo é guardado no banco
// (documentos.caminho_arquivo); o conteúdo em si nunca passa pelo MySQL.
type Storage struct {
	baseDir string
}

func NewStorage(baseDir string) *Storage {
	return &Storage{baseDir: baseDir}
}

// NomeArmazenado gera um nome de arquivo único e seguro pra gravar em
// disco: aleatório (evita colisão entre uploads e evita expor o nome
// original — que pode conter espaços, acentos ou caracteres inválidos em
// algum filesystem) mas preservando a extensão original, necessária pro
// SO/navegador abrirem o arquivo corretamente ao baixar de volta.
func NomeArmazenado(nomeOriginal string) (string, error) {
	ext := strings.ToLower(filepath.Ext(nomeOriginal))
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("documentos: gerar nome único: %w", err)
	}
	return hex.EncodeToString(buf) + ext, nil
}

// Save grava o conteúdo sob "documentos/<nomeArmazenado>" e devolve o
// caminho relativo (o que é persistido em documentos.caminho_arquivo).
func (s *Storage) Save(nomeArmazenado string, data []byte) (relPath string, err error) {
	relPath = filepath.ToSlash(filepath.Join("documentos", nomeArmazenado))
	abs := s.absPath(relPath)
	if err := os.MkdirAll(filepath.Dir(abs), 0o755); err != nil {
		return "", fmt.Errorf("documentos: criar diretório: %w", err)
	}
	if err := os.WriteFile(abs, data, 0o644); err != nil {
		return "", fmt.Errorf("documentos: gravar arquivo: %w", err)
	}
	return relPath, nil
}

func (s *Storage) Read(relPath string) ([]byte, error) {
	data, err := os.ReadFile(s.absPath(relPath))
	if err != nil {
		return nil, fmt.Errorf("documentos: ler arquivo: %w", err)
	}
	return data, nil
}

// Delete remove o arquivo físico. Não é chamado pelo fluxo normal de
// exclusão (que é soft — ver models.StatusDocumentoRemovido): existe
// para casos administrativos futuros (ex.: expurgo definitivo depois de
// um período de retenção). Silenciosamente ok se o arquivo já não existir.
func (s *Storage) Delete(relPath string) error {
	if err := os.Remove(s.absPath(relPath)); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("documentos: remover arquivo: %w", err)
	}
	return nil
}

func (s *Storage) absPath(relPath string) string {
	return filepath.Join(s.baseDir, filepath.FromSlash(relPath))
}
