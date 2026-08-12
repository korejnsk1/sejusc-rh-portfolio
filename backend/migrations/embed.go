// Package migrations embute os arquivos .sql deste diretório no binário do
// backend via go:embed, para que `docker compose up` aplique o schema
// automaticamente no boot (ver internal/database.Migrate), sem exigir um
// passo manual de `migrate` ou acesso ao arquivo em disco no container final.
package migrations

import "embed"

//go:embed *.sql
var FS embed.FS
