package service

import "context"

// ExclusaoContaService apaga a conta e esquece os pedidos dela, tudo ou nada.
type ExclusaoContaService interface {
	Excluir(contexto context.Context, cliente string) error
	// EsquecerPedidos limpa os que estavam em andamento na exclusão e já terminaram.
	EsquecerPedidos(contexto context.Context) error
}
