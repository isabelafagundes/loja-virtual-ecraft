package repo

import (
	"context"
	"database/sql"
	"errors"

	"ecraft/backend/domain/termobuscado"
)

type TermoBuscadoMySQLRepo struct{ banco *sql.DB }

func NovoTermoBuscadoMySQLRepo(banco *sql.DB) *TermoBuscadoMySQLRepo {
	return &TermoBuscadoMySQLRepo{banco: banco}
}

func (repo *TermoBuscadoMySQLRepo) Contar(contexto context.Context, termo *termobuscado.TermoBuscado) error {
	dados := termo.Dados()
	_, erro := repo.banco.ExecContext(contexto, `INSERT INTO termo_buscado (texto, vezes, oculto, ultima_em) VALUES (?, ?, FALSE, ?) AS novo
		ON DUPLICATE KEY UPDATE vezes = termo_buscado.vezes + 1, ultima_em = novo.ultima_em`, dados.Texto, dados.Vezes, dados.UltimaEm.UTC())
	return erro
}

func (repo *TermoBuscadoMySQLRepo) ObterMaisBuscados(contexto context.Context, limite int) ([]*termobuscado.TermoBuscado, error) {
	return repo.carregar(contexto, "WHERE NOT oculto ORDER BY vezes DESC, texto LIMIT ?", limite)
}

func (repo *TermoBuscadoMySQLRepo) ObterTodos(contexto context.Context) ([]*termobuscado.TermoBuscado, error) {
	return repo.carregar(contexto, "ORDER BY vezes DESC, texto")
}

func (repo *TermoBuscadoMySQLRepo) carregar(contexto context.Context, complemento string, valores ...any) ([]*termobuscado.TermoBuscado, error) {
	var todos []*termobuscado.TermoBuscado
	erro := percorrer(contexto, repo.banco, "SELECT texto, vezes, oculto, ultima_em FROM termo_buscado "+complemento, valores, func(ler func(...any) error) error {
		var dados termobuscado.Dados
		if erro := ler(&dados.Texto, &dados.Vezes, &dados.Oculto, &dados.UltimaEm); erro != nil {
			return erro
		}
		todos = append(todos, termobuscado.CarregarTermoBuscado(dados))
		return nil
	})
	return todos, erro
}

func (repo *TermoBuscadoMySQLRepo) Ocultar(contexto context.Context, texto string, oculto bool) error {
	// O UPDATE não diferencia "não existe" de "já estava assim".
	var achado string
	erro := repo.banco.QueryRowContext(contexto, "SELECT texto FROM termo_buscado WHERE texto = ?", texto).Scan(&achado)
	if errors.Is(erro, sql.ErrNoRows) {
		return termobuscado.NovoTermoNaoEncontrado()
	}
	if erro != nil {
		return erro
	}
	_, erro = repo.banco.ExecContext(contexto, "UPDATE termo_buscado SET oculto = ? WHERE texto = ?", oculto, achado)
	return erro
}
