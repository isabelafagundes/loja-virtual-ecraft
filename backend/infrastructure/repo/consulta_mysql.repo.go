package repo

import (
	"context"
	"database/sql"
	"strings"
)

// O que os repositórios MySQL têm em comum.

type leitor interface {
	QueryContext(contexto context.Context, consulta string, valores ...any) (*sql.Rows, error)
}

func percorrer(contexto context.Context, origem leitor, consulta string, valores []any, usar func(ler func(...any) error) error) error {
	linhas, erro := origem.QueryContext(contexto, consulta, valores...)
	if erro != nil {
		return erro
	}
	defer linhas.Close()
	for linhas.Next() {
		if erro := usar(linhas.Scan); erro != nil {
			return erro
		}
	}
	return linhas.Err()
}

// inserir grava todas as linhas num comando só.
func inserir(contexto context.Context, transacao *sql.Tx, destino string, linhas [][]any) error {
	if len(linhas) == 0 {
		return nil
	}
	grupo := "(" + interrogacoes(len(linhas[0])) + ")"
	var valores []any
	for _, linha := range linhas {
		valores = append(valores, linha...)
	}
	_, erro := transacao.ExecContext(contexto, "INSERT INTO "+destino+" VALUES "+grupo+strings.Repeat(", "+grupo, len(linhas)-1), valores...)
	return erro
}

func excluir(contexto context.Context, banco *sql.DB, comando, id string, naoEncontrado error) error {
	resultado, erro := banco.ExecContext(contexto, comando, id)
	if erro != nil {
		return erro
	}
	if apagadas, erro := resultado.RowsAffected(); erro != nil || apagadas > 0 {
		return erro
	}
	return naoEncontrado
}

func interrogacoes(quantidade int) string {
	return strings.TrimSuffix(strings.Repeat("?, ", quantidade), ", ")
}
