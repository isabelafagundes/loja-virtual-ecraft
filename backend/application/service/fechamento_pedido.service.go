package service

import (
	"context"

	"ecraft/backend/domain/pedido"
)

// FechamentoPedidoService muda pedido e estoque juntos: grava tudo ou nada.
type FechamentoPedidoService interface {
	// Fechar grava um pedido novo e reserva as peças. Se a chave já foi usada, devolve
	// o pedido que existe, sem criar outro.
	Fechar(contexto context.Context, novo *pedido.Pedido) (*pedido.Pedido, error)
	// Alterar trava o pedido e os estoques dele enquanto mudar decide. Se mudar devolver
	// erro, nada é gravado. A função pode rodar mais de uma vez.
	Alterar(contexto context.Context, codigo string, mudar func(*pedido.Pedido, pedido.Prateleira) error) (*pedido.Pedido, error)
}
