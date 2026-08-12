// Package audit registra a trilha de auditoria (audit_logs) a partir dos
// handlers HTTP, sem boilerplate repetido de extrair usuário/IP/user-agent
// em cada chamada.
//
// Regra que não pode ser quebrada: DadosAnteriores/DadosNovos NUNCA levam
// campos sensíveis de funcionários, estagiários ou usuários (CPF, RG, PIS,
// endereço, telefone, dados bancários, salário...). O objetivo inteiro da
// criptografia de campo (ver internal/crypto) é esses valores nunca
// existirem em texto claro fora da memória do processo que os
// decriptografou — dumpar o struct inteiro numa coluna JSON de auditoria
// destruiria essa garantia. Por isso Log() recebe só uma mensagem (texto
// livre, já higienizada pelo chamador) e, opcionalmente, um `any` pra
// dados extras — só passe algo aí para entidades sem campo sensível
// (beneficiário, férias, transferência); para funcionário/estagiário/
// usuário, sempre nil.
package audit

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"strings"

	appmiddleware "sejuscrh-v4/backend/internal/middleware"
	"sejuscrh-v4/backend/internal/models"
	"sejuscrh-v4/backend/internal/repository"
)

type Logger struct {
	repo *repository.AuditLogRepository
}

func NewLogger(repo *repository.AuditLogRepository) *Logger {
	return &Logger{repo: repo}
}

// Log grava uma linha de auditoria a partir da requisição atual (extrai
// usuário autenticado, IP e User-Agent). Nunca falha a requisição
// principal — auditoria é best-effort: se a escrita falhar, só loga via
// slog, porque a operação de negócio já teve sucesso quando isso é
// chamado e não faria sentido devolver erro pro cliente por causa disso.
//
//   - acao: "criar", "atualizar", "excluir", "restaurar", "login",
//     "login_falhou", "trocar_senha", "resetar_senha", "trocar_papel"
//   - entidade: "funcionario", "estagiario", "usuario", "beneficiario",
//     "ferias", "transferencia", "sessao"
//   - entidadeID: nil quando não se aplica (ex.: login_falhou sem usuário
//     identificado)
//   - dadosNovos: nil para entidades com campo sensível (ver doc do
//     pacote); para as outras, qualquer struct serializável — é
//     json.Marshal'ado aqui dentro
func (l *Logger) Log(r *http.Request, acao, entidade string, entidadeID *int64, mensagem string, dadosNovos any) {
	entry := &models.AuditLog{
		UsuarioID:  usuarioIDFromRequest(r),
		Acao:       acao,
		Entidade:   entidade,
		EntidadeID: entidadeID,
		Mensagem:   nonEmpty(mensagem),
		IPAddress:  nonEmpty(clientIP(r)),
		UserAgent:  nonEmpty(r.UserAgent()),
	}

	if dadosNovos != nil {
		if raw, err := json.Marshal(dadosNovos); err == nil {
			s := string(raw)
			entry.DadosNovos = &s
		} else {
			slog.Warn("audit: falha ao serializar dados_novos, gravando sem eles", "erro", err)
		}
	}

	if err := l.repo.Create(context.Background(), entry); err != nil {
		slog.Error("audit: falha ao gravar log de auditoria (ação não foi bloqueada)",
			"erro", err, "acao", acao, "entidade", entidade)
	}
}

// LogUsuario é igual a Log, mas permite informar explicitamente o
// usuário_id (usado em login_falhou, onde ainda não há sessão autenticada
// no contexto da requisição, mas já sabemos de qual conta era a
// tentativa).
func (l *Logger) LogUsuario(r *http.Request, usuarioID *int64, acao, entidade string, entidadeID *int64, mensagem string) {
	entry := &models.AuditLog{
		UsuarioID:  usuarioID,
		Acao:       acao,
		Entidade:   entidade,
		EntidadeID: entidadeID,
		Mensagem:   nonEmpty(mensagem),
		IPAddress:  nonEmpty(clientIP(r)),
		UserAgent:  nonEmpty(r.UserAgent()),
	}
	if err := l.repo.Create(context.Background(), entry); err != nil {
		slog.Error("audit: falha ao gravar log de auditoria (ação não foi bloqueada)",
			"erro", err, "acao", acao, "entidade", entidade)
	}
}

func usuarioIDFromRequest(r *http.Request) *int64 {
	claims, ok := appmiddleware.FromContext(r.Context())
	if !ok {
		return nil
	}
	id := claims.UserID
	return &id
}

// clientIP prioriza X-Forwarded-For (o backend fica atrás do nginx do
// frontend, ver frontend/nginx.conf, que já seta esse header) e cai para
// RemoteAddr se ausente.
func clientIP(r *http.Request) string {
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		return strings.TrimSpace(strings.Split(xff, ",")[0])
	}
	return r.RemoteAddr
}

func nonEmpty(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}
