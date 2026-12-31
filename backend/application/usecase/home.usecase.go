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

type HomeUseCase struct{ repo repo.HomeRepo }

func NovoHomeUseCase(repo repo.HomeRepo) *HomeUseCase { return &HomeUseCase{repo} }

func (usecase *HomeUseCase) Obter(contexto context.Context) (*home.Home, error) {
	return usecase.repo.Obter(contexto)
}
