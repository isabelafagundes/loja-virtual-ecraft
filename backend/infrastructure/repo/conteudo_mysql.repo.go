package repo

import (
	"context"
	"database/sql"
	"errors"

	"ecraft/backend/domain/ajuda"
	"ecraft/backend/domain/contato"
)

type ContatoMySQLRepo struct{ banco *sql.DB }

func NovoContatoMySQLRepo(banco *sql.DB) *ContatoMySQLRepo { return &ContatoMySQLRepo{banco: banco} }

func (repo *ContatoMySQLRepo) Obter(contexto context.Context) (*contato.Contato, error) {
	var dados contato.Dados
	erro := repo.banco.QueryRowContext(contexto, "SELECT whatsapp, email, horario, razao_social, cnpj, endereco FROM contato WHERE id = 1").
		Scan(&dados.WhatsApp, &dados.Email, &dados.Horario, &dados.RazaoSocial, &dados.CNPJ, &dados.Endereco)
	if erro != nil && !errors.Is(erro, sql.ErrNoRows) {
		return nil, erro
	}
	return contato.CarregarContato(dados), nil
}

func (repo *ContatoMySQLRepo) Salvar(contexto context.Context, novo *contato.Contato) error {
	dados := novo.Dados()
	_, erro := repo.banco.ExecContext(contexto, "REPLACE INTO contato (id, whatsapp, email, horario, razao_social, cnpj, endereco) VALUES (1, ?, ?, ?, ?, ?, ?)",
		dados.WhatsApp, dados.Email, dados.Horario, dados.RazaoSocial, dados.CNPJ, dados.Endereco)
	return erro
}

type TextoMySQLRepo struct{ banco *sql.DB }

func NovoTextoMySQLRepo(banco *sql.DB) *TextoMySQLRepo { return &TextoMySQLRepo{banco: banco} }

func (repo *TextoMySQLRepo) ObterTodos(contexto context.Context) ([]*ajuda.Texto, error) {
	var todos []*ajuda.Texto
	erro := percorrer(contexto, repo.banco, "SELECT id, corpo, mudado_em, responsavel FROM ajuda_texto ORDER BY id", nil, func(ler func(...any) error) error {
		var dados ajuda.Dados
		erro := ler(&dados.ID, &dados.Corpo, &dados.MudadoEm, &dados.Responsavel)
		todos = append(todos, ajuda.CarregarTexto(dados))
		return erro
	})
	return todos, erro
}

func (repo *TextoMySQLRepo) Salvar(contexto context.Context, novo *ajuda.Texto) error {
	dados := novo.Dados()
	_, erro := repo.banco.ExecContext(contexto, "REPLACE INTO ajuda_texto (id, corpo, mudado_em, responsavel) VALUES (?, ?, ?, ?)", dados.ID, dados.Corpo, dados.MudadoEm.UTC(), dados.Responsavel)
	return erro
}
