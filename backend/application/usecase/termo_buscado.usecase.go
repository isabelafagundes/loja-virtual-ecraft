package usecase

import (
	"context"
	"time"

	"ecraft/backend/application/repo"
	"ecraft/backend/domain/termobuscado"
)

const quantosMaisBuscados = 5

type TermoBuscadoUseCase struct{ repo repo.TermoBuscadoRepo }

func NovoTermoBuscadoUseCase(repo repo.TermoBuscadoRepo) *TermoBuscadoUseCase {
	return &TermoBuscadoUseCase{repo}
}

func (usecase *TermoBuscadoUseCase) Contar(contexto context.Context, texto string, agora time.Time) error {
	termo, erro := termobuscado.CriarTermoBuscado(texto, agora)
	if erro != nil {
		return erro
	}
	return usecase.repo.Contar(contexto, termo)
}

func (usecase *TermoBuscadoUseCase) ObterMaisBuscados(contexto context.Context) ([]string, error) {
	termos, erro := usecase.repo.ObterMaisBuscados(contexto, quantosMaisBuscados)
	if erro != nil {
		return nil, erro
	}
	textos := []string{}
	for _, termo := range termos {
		textos = append(textos, termo.Dados().Texto)
	}
	return textos, nil
}

func (usecase *TermoBuscadoUseCase) ObterTodos(contexto context.Context) ([]*termobuscado.TermoBuscado, error) {
	return usecase.repo.ObterTodos(contexto)
}

func (usecase *TermoBuscadoUseCase) Ocultar(contexto context.Context, texto string, oculto bool) error {
	return usecase.repo.Ocultar(contexto, texto, oculto)
}
