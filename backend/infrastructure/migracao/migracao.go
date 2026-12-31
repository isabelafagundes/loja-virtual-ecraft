// Package migracao traz os scripts que criam e mudam as tabelas.
// Cada script faz uma mudança só: o MySQL não desfaz um script que falha no meio.
package migracao

import (
	"context"
	"database/sql"
	"embed"
	"fmt"
	"strings"

	"github.com/pressly/goose/v3"
)

//go:embed *.sql
var scripts embed.FS

func Subir(contexto context.Context, banco *sql.DB) error {
	executor, erro := goose.NewProvider(goose.DialectMySQL, banco, scripts)
	if erro != nil {
		return erro
	}
	if _, erro := executor.Up(contexto); erro != nil {
		return fmt.Errorf("scripts do banco: %w", erro)
	}
	return nil
}

// DescerTudo apaga todas as tabelas, e por isso só aceita um banco de testes.
func DescerTudo(contexto context.Context, banco *sql.DB) error {
	var nome string
	if erro := banco.QueryRowContext(contexto, "SELECT COALESCE(DATABASE(), '')").Scan(&nome); erro != nil {
		return erro
	}
	if !strings.HasPrefix(nome, "ecraft_teste") {
		return fmt.Errorf("%q não é um banco de testes: nada foi apagado", nome)
	}
	executor, erro := goose.NewProvider(goose.DialectMySQL, banco, scripts)
	if erro != nil {
		return erro
	}
	_, erro = executor.DownTo(contexto, 0)
	return erro
}
