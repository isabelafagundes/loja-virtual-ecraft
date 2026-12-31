package repo

import (
	"context"

	"ecraft/backend/domain/termobuscado"
)

// TermoBuscadoRepo trata "coracao" e "Coração" como o mesmo termo.
type TermoBuscadoRepo interface {
	// Contar soma mais uma busca, ou guarda o termo na primeira vez.
	Contar(contexto context.Context, termo *termobuscado.TermoBuscado) error
	// ObterMaisBuscados deixa de fora os ocultos.
	ObterMaisBuscados(contexto context.Context, limite int) ([]*termobuscado.TermoBuscado, error)
	// ObterTodos traz também os ocultos, para o painel.
	ObterTodos(contexto context.Context) ([]*termobuscado.TermoBuscado, error)
	Ocultar(contexto context.Context, texto string, oculto bool) error
}
