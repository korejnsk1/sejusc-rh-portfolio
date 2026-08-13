package repository

import (
	"testing"

	"github.com/jmoiron/sqlx"

	"sejuscrh-v4/backend/internal/crypto"
	"sejuscrh-v4/backend/internal/testsupport"
)

// setupTestDB é um atalho fino sobre internal/testsupport — mantém as
// assinaturas de chamada dos testes deste pacote curtas (uma linha) sem
// duplicar a lógica de conexão/migration/limpeza, que mora só em
// testsupport (compartilhada com os testes de internal/server).
func setupTestDB(t *testing.T) (*sqlx.DB, *crypto.Encryptor, []byte) {
	t.Helper()
	db := testsupport.DB(t)
	testsupport.Reset(t, db)
	return db, testsupport.Encryptor(t), testsupport.BlindKey()
}
