package repo

import (
	"context"
	"time"

	"ecraft/backend/domain/carrinho"
	"ecraft/backend/domain/cliente"
)

type ClienteRepo interface {
	ObterPorID(contexto context.Context, id string) (*cliente.Cliente, error)
	// ObterOuCriar devolve a conta que já existe com o e-mail, ou grava a nova.
	// Duas entradas ao mesmo tempo ficam com a mesma conta.
	ObterOuCriar(contexto context.Context, novo *cliente.Cliente) (*cliente.Cliente, error)
	// Alterar trava a conta enquanto muda.
	Alterar(contexto context.Context, id string, mudar func(*cliente.Cliente) error) (*cliente.Cliente, error)
}

type AcessoRepo interface {
	Criar(contexto context.Context, acesso *cliente.Acesso) error
	// Alterar trava o acesso enquanto muda: um link usado duas vezes ao mesmo tempo só entra uma.
	// Um código que não existe é recusado como um link vencido.
	Alterar(contexto context.Context, codigo string, mudar func(*cliente.Acesso) error) error
	ExcluirVencidos(contexto context.Context, agora time.Time) error
}

type SessaoRepo interface {
	Criar(contexto context.Context, sessao *cliente.Sessao) error
	// Obter recusa com PrecisaEntrar um código que não existe.
	Obter(contexto context.Context, codigo string) (*cliente.Sessao, error)
	Excluir(contexto context.Context, codigo string) error
	ExcluirVencidas(contexto context.Context, agora time.Time) error
}

// CarrinhoRepo guarda o carrinho de quem tem conta. O da visitante fica no navegador.
type CarrinhoRepo interface {
	Obter(contexto context.Context, cliente string) (*carrinho.Carrinho, error)
	// Alterar trava o carrinho da cliente enquanto muda.
	Alterar(contexto context.Context, cliente string, mudar func(*carrinho.Carrinho) (*carrinho.Carrinho, error)) (*carrinho.Carrinho, error)
}
