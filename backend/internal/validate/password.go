package validate

// MinPasswordLength e MaxPasswordLength delimitam senhas aceitas em todo o
// sistema (criação de usuário, troca de senha, reset por admin).
//
// O máximo existe porque bcrypt (usado em todo hash de senha, ver
// golang.org/x/crypto/bcrypt) trunca silenciosamente ou retorna erro para
// senhas acima de 72 bytes — sem validar isso antes, uma senha longa vira
// um 500 genérico no meio do bcrypt.GenerateFromPassword em vez de um 400
// claro de validação.
const (
	MinPasswordLength = 8
	MaxPasswordLength = 72
)

// Password valida o tamanho de uma senha antes de qualquer hash. Retorna
// uma mensagem de erro pronta para resposta HTTP, ou "" se válida.
func Password(senha string) string {
	switch {
	case len(senha) < MinPasswordLength:
		return "a senha precisa ter pelo menos 8 caracteres"
	case len(senha) > MaxPasswordLength:
		return "a senha pode ter no máximo 72 caracteres"
	default:
		return ""
	}
}
