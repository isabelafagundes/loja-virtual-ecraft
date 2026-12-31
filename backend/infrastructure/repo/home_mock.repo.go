package repo

import (
	"cmp"
	"context"
	"slices"
	"sync"

	"ecraft/backend/domain/banner"
	"ecraft/backend/domain/home"
)

type BannerMockRepo struct {
	trava sync.RWMutex
	porID map[string]banner.Dados
}

func NovoBannerMockRepo() *BannerMockRepo { return &BannerMockRepo{porID: map[string]banner.Dados{}} }

func (repo *BannerMockRepo) ObterTodos(context.Context) ([]*banner.Banner, error) {
	repo.trava.RLock()
	defer repo.trava.RUnlock()
	var todos []*banner.Banner
	for _, dados := range repo.porID {
		todos = append(todos, banner.CarregarBanner(dados))
	}
	slices.SortFunc(todos, func(a, b *banner.Banner) int {
		return cmp.Or(cmp.Compare(a.Dados().Ordem, b.Dados().Ordem), cmp.Compare(a.Dados().ID, b.Dados().ID))
	})
	return todos, nil
}

func (repo *BannerMockRepo) Salvar(_ context.Context, novo *banner.Banner) error {
	repo.trava.Lock()
	defer repo.trava.Unlock()
	repo.porID[novo.Dados().ID] = novo.Dados()
	return nil
}

func (repo *BannerMockRepo) Excluir(_ context.Context, id string) error {
	repo.trava.Lock()
	defer repo.trava.Unlock()
	if _, existe := repo.porID[id]; !existe {
		return banner.NovoBannerNaoEncontrado()
	}
	delete(repo.porID, id)
	return nil
}

type HomeMockRepo struct {
	trava sync.RWMutex
	atual home.Dados
}

func NovoHomeMockRepo() *HomeMockRepo { return &HomeMockRepo{atual: home.Padrao().Dados()} }

func (repo *HomeMockRepo) Obter(context.Context) (*home.Home, error) {
	repo.trava.RLock()
	defer repo.trava.RUnlock()
	return home.CarregarHome(repo.atual), nil
}

func (repo *HomeMockRepo) Salvar(_ context.Context, nova *home.Home) error {
	repo.trava.Lock()
	defer repo.trava.Unlock()
	repo.atual = nova.Dados()
	return nil
}
