// Package bancoteste prepara um MySQL limpo para os testes de integração.
package bancoteste

import (
	"context"
	"database/sql"
	"os"
	"regexp"
	"strings"
	"testing"

	"ecraft/backend/infrastructure/banco"
	"ecraft/backend/infrastructure/migracao"
)

var nomeSimples = regexp.MustCompile(`^[a-z_]*$`)

// Abrir usa ECRAFT_BANCO_TESTE, que o verificar.mjs preenche. Os pacotes do Go são
// testados ao mesmo tempo, então cada um usa um sufixo e ganha um banco só dele.
func Abrir(t *testing.T, sufixo string) *sql.DB {
	t.Helper()
	conexao := os.Getenv("ECRAFT_BANCO_TESTE")
	if conexao == "" {
		t.Skip("sem ECRAFT_BANCO_TESTE: rode node verificar.mjs")
	}
	if !strings.HasSuffix(conexao, "/ecraft_teste") || !nomeSimples.MatchString(sufixo) {
		t.Fatal("os testes só rodam no banco ecraft_teste")
	}
	contexto := context.Background()
	if sufixo != "" {
		principal := abrir(t, conexao)
		if _, erro := principal.ExecContext(contexto, "CREATE DATABASE IF NOT EXISTS ecraft_teste_"+sufixo); erro != nil {
			t.Fatal(erro)
		}
		conexao += "_" + sufixo
	}
	aberto := abrir(t, conexao)
	if erro := migracao.Subir(contexto, aberto); erro != nil {
		t.Fatal(erro)
	}
	Limpar(t, aberto)
	return aberto
}

func abrir(t *testing.T, conexao string) *sql.DB {
	t.Helper()
	aberto, erro := banco.Abrir(context.Background(), conexao)
	if erro != nil {
		t.Fatal(erro)
	}
	t.Cleanup(func() { aberto.Close() })
	return aberto
}

func Limpar(t *testing.T, aberto *sql.DB) {
	t.Helper()
	for _, tabela := range []string{"administrador", "cliente", "acesso", "pedido", "pagamento_aviso", "produto", "departamento", "estoque_reserva", "estoque_movimentacao", "estoque", "configuracao", "termo_buscado", "banner", "home", "contato", "ajuda_texto", "pagamento_notificacao", "mensagem"} {
		if _, erro := aberto.Exec("DELETE FROM " + tabela); erro != nil {
			t.Fatal(erro)
		}
	}
}
