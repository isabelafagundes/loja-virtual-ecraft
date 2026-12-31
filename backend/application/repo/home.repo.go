package repo

import (
	"context"

	"ecraft/backend/domain/banner"
	"ecraft/backend/domain/home"
)

type BannerRepo interface {
	// ObterTodos vem na ordem do carrossel, inclusive os que estão fora do ar.
	ObterTodos(contexto context.Context) ([]*banner.Banner, error)
	Salvar(contexto context.Context, banner *banner.Banner) error
	Excluir(contexto context.Context, id string) error
}

// HomeRepo devolve o padrão enquanto nada foi salvo. Um produto excluído sai das vitrines.
type HomeRepo interface {
	Obter(contexto context.Context) (*home.Home, error)
	Salvar(contexto context.Context, home *home.Home) error
}
