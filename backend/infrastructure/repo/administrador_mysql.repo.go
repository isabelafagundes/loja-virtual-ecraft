package repo

import (
	"context"
	"database/sql"

	"ecraft/backend/domain/administrador"
	"ecraft/backend/infrastructure/banco"
)

type AdministradorMySQLRepo struct{ banco *sql.DB }

func NovoAdministradorMySQLRepo(banco *sql.DB) *AdministradorMySQLRepo {
	return &AdministradorMySQLRepo{banco: banco}
}

func (repo *AdministradorMySQLRepo) ObterPorEmail(contexto context.Context, email string) (*administrador.Administrador, error) {
	achados, erro := repo.carregar(contexto, "email = ?", email)
	if erro != nil {
		return nil, erro
	}
	if len(achados) == 0 {
		return nil, administrador.NovoSemAcesso()
	}
	return achados[0], nil
}

func (repo *AdministradorMySQLRepo) ObterTodos(contexto context.Context) ([]*administrador.Administrador, error) {
	return repo.carregar(contexto, "TRUE")
}

func (repo *AdministradorMySQLRepo) carregar(contexto context.Context, condicao string, valores ...any) ([]*administrador.Administrador, error) {
	var todos []*administrador.Administrador
	erro := percorrer(contexto, repo.banco, "SELECT email, nome, criado_em FROM administrador WHERE "+condicao+" ORDER BY nome, email", valores, func(ler func(...any) error) error {
		var dados administrador.Dados
		erro := ler(&dados.Email, &dados.Nome, &dados.CriadoEm)
		todos = append(todos, administrador.CarregarAdministrador(dados))
		return erro
	})
	return todos, erro
}

func (repo *AdministradorMySQLRepo) Criar(contexto context.Context, novo *administrador.Administrador) error {
	dados := novo.Dados()
	_, erro := repo.banco.ExecContext(contexto, "INSERT INTO administrador (email, nome, criado_em) VALUES (?, ?, ?)", dados.Email, dados.Nome, dados.CriadoEm.UTC())
	if banco.ChaveRepetida(erro) {
		return administrador.NovoAdministradorJaCadastrado()
	}
	return erro
}

func (repo *AdministradorMySQLRepo) Excluir(contexto context.Context, email string) error {
	return excluir(contexto, repo.banco, "DELETE FROM administrador WHERE email = ?", email, administrador.NovoAdministradorNaoExiste())
}
