package repo

import (
	"context"
	"database/sql"

	"ecraft/backend/domain/departamento"
	"ecraft/backend/infrastructure/banco"
)

type DepartamentoMySQLRepo struct{ banco *sql.DB }

func NovoDepartamentoMySQLRepo(banco *sql.DB) *DepartamentoMySQLRepo {
	return &DepartamentoMySQLRepo{banco: banco}
}

func (repo *DepartamentoMySQLRepo) ObterTodos(contexto context.Context) ([]*departamento.Departamento, error) {
	return repo.carregar(contexto, "TRUE")
}

func (repo *DepartamentoMySQLRepo) ObterPorID(contexto context.Context, id string) (*departamento.Departamento, error) {
	achados, erro := repo.carregar(contexto, "d.id = ?", id)
	if erro != nil {
		return nil, erro
	}
	if len(achados) == 0 {
		return nil, departamento.NovoDepartamentoNaoEncontrado()
	}
	return achados[0], nil
}

func (repo *DepartamentoMySQLRepo) carregar(contexto context.Context, filtro string, valores ...any) ([]*departamento.Departamento, error) {
	var todos []departamento.Dados
	erro := percorrer(contexto, repo.banco, `SELECT d.id, d.nome, d.frase, d.foto, d.ordem, s.id, s.nome
		FROM departamento d LEFT JOIN subdepartamento s ON s.departamento_id = d.id
		WHERE `+filtro+` ORDER BY d.ordem, d.id, s.posicao`, valores, func(ler func(...any) error) error {
		var dados departamento.Dados
		var subID, subNome sql.NullString
		if erro := ler(&dados.ID, &dados.Nome, &dados.Frase, &dados.Foto, &dados.Ordem, &subID, &subNome); erro != nil {
			return erro
		}
		if len(todos) == 0 || todos[len(todos)-1].ID != dados.ID {
			todos = append(todos, dados)
		}
		if subID.Valid {
			atual := &todos[len(todos)-1]
			atual.Subdepartamentos = append(atual.Subdepartamentos, departamento.Subdepartamento{ID: subID.String, Nome: subNome.String})
		}
		return nil
	})
	if erro != nil {
		return nil, erro
	}
	departamentos := make([]*departamento.Departamento, 0, len(todos))
	for _, dados := range todos {
		departamentos = append(departamentos, departamento.CarregarDepartamento(dados))
	}
	return departamentos, nil
}

func (repo *DepartamentoMySQLRepo) Salvar(contexto context.Context, novo *departamento.Departamento) error {
	dados := novo.Dados()
	return banco.Transacao(contexto, repo.banco, func(transacao *sql.Tx) error {
		if _, erro := transacao.ExecContext(contexto, `INSERT INTO departamento (id, nome, frase, foto, ordem) VALUES (?, ?, ?, ?, ?) AS novo
			ON DUPLICATE KEY UPDATE nome = novo.nome, frase = novo.frase, foto = novo.foto, ordem = novo.ordem`,
			dados.ID, dados.Nome, dados.Frase, dados.Foto, dados.Ordem); erro != nil {
			return erro
		}
		if _, erro := transacao.ExecContext(contexto, "DELETE FROM subdepartamento WHERE departamento_id = ?", dados.ID); erro != nil {
			return erro
		}
		var subs [][]any
		for posicao, sub := range dados.Subdepartamentos {
			subs = append(subs, []any{dados.ID, sub.ID, sub.Nome, posicao})
		}
		return inserir(contexto, transacao, "subdepartamento (departamento_id, id, nome, posicao)", subs)
	})
}

func (repo *DepartamentoMySQLRepo) Excluir(contexto context.Context, id string) error {
	return excluir(contexto, repo.banco, "DELETE FROM departamento WHERE id = ?", id, departamento.NovoDepartamentoNaoEncontrado())
}
