package repo

import (
	"context"

	"ecraft/backend/domain/administrador"
)

type AdministradorRepo interface {
	// ObterPorEmail recusa com SemAcesso quem não está na lista.
	ObterPorEmail(contexto context.Context, email string) (*administrador.Administrador, error)
	// ObterTodos vem por nome.
	ObterTodos(contexto context.Context) ([]*administrador.Administrador, error)
	// Criar recusa com AdministradorJaCadastrado um e-mail repetido.
	Criar(contexto context.Context, administrador *administrador.Administrador) error
	Excluir(contexto context.Context, email string) error
}
