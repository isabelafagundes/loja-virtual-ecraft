package usecase

import (
	"context"
	"time"

	"ecraft/backend/application/repo"
	"ecraft/backend/domain/ajuda"
	"ecraft/backend/domain/contato"
)

type ContatoUseCase struct{ repo repo.ContatoRepo }

func NovoContatoUseCase(repo repo.ContatoRepo) *ContatoUseCase { return &ContatoUseCase{repo} }

func (usecase *ContatoUseCase) Obter(contexto context.Context) (*contato.Contato, error) {
	return usecase.repo.Obter(contexto)
}

func (usecase *ContatoUseCase) Salvar(contexto context.Context, dados contato.Dados) error {
	novo, erro := contato.CriarContato(dados)
	if erro != nil {
		return erro
	}
	return usecase.repo.Salvar(contexto, novo)
}

type TextoUseCase struct{ repo repo.TextoRepo }

func NovoTextoUseCase(repo repo.TextoRepo) *TextoUseCase { return &TextoUseCase{repo} }

func (usecase *TextoUseCase) ObterPartes(contexto context.Context) ([]ajuda.Parte, error) {
	escritos, erro := usecase.repo.ObterTodos(contexto)
	return ajuda.Juntar(escritos), erro
}

func (usecase *TextoUseCase) Salvar(contexto context.Context, id, corpo, responsavel string, agora time.Time) error {
	novo, erro := ajuda.CriarTexto(id, corpo, responsavel, agora)
	if erro != nil {
		return erro
	}
	return usecase.repo.Salvar(contexto, novo)
}
