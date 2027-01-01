package repo

import (
	"context"

	"ecraft/backend/domain/ajuda"
	"ecraft/backend/domain/contato"
)

// ContatoRepo devolve tudo vazio enquanto nada foi salvo.
type ContatoRepo interface {
	Obter(contexto context.Context) (*contato.Contato, error)
	Salvar(contexto context.Context, novo *contato.Contato) error
}

// TextoRepo guarda só o que a família escreveu. O padrão está no domínio.
type TextoRepo interface {
	ObterTodos(contexto context.Context) ([]*ajuda.Texto, error)
	Salvar(contexto context.Context, novo *ajuda.Texto) error
}
