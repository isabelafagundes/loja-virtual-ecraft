package usecase

import (
	"context"

	"ecraft/backend/application/repo"
	"ecraft/backend/domain/banner"
	"ecraft/backend/domain/home"
)

type BannerUseCase struct{ repo repo.BannerRepo }

func NovoBannerUseCase(repo repo.BannerRepo) *BannerUseCase { return &BannerUseCase{repo} }

func (usecase *BannerUseCase) ObterTodos(contexto context.Context) ([]*banner.Banner, error) {
	return usecase.repo.ObterTodos(contexto)
}

func (usecase *BannerUseCase) Salvar(contexto context.Context, dados banner.Dados) error {
	novo, erro := banner.CriarBanner(dados)
	if erro != nil {
		return erro
	}
	return usecase.repo.Salvar(contexto, novo)
}

func (usecase *BannerUseCase) Excluir(contexto context.Context, id string) error {
	return usecase.repo.Excluir(contexto, id)
}

type HomeUseCase struct{ repo repo.HomeRepo }

func NovoHomeUseCase(repo repo.HomeRepo) *HomeUseCase { return &HomeUseCase{repo} }

func (usecase *HomeUseCase) Obter(contexto context.Context) (*home.Home, error) {
	return usecase.repo.Obter(contexto)
}

func (usecase *HomeUseCase) Salvar(contexto context.Context, dados home.Dados) error {
	nova, erro := home.CriarHome(dados)
	if erro != nil {
		return erro
	}
	return usecase.repo.Salvar(contexto, nova)
}
