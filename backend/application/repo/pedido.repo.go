package repo

import (
	"context"
	"time"

	"ecraft/backend/domain/pedido"
)

// PedidoRepo só lê. Quem grava é o FechamentoPedidoService, junto com o estoque.
type PedidoRepo interface {
	ObterPorCodigo(contexto context.Context, codigo string) (*pedido.Pedido, error)
	ObterPorNumero(contexto context.Context, numero int) (*pedido.Pedido, error)
	ObterPorChave(contexto context.Context, chave string) (*pedido.Pedido, error)
	// ObterPorEmail traz os pedidos de um e-mail em minúsculas, do mais novo para o mais antigo.
	// Os de uma conta excluída não vêm.
	ObterPorEmail(contexto context.Context, email string) ([]*pedido.Pedido, error)
	// ObterEsperando traz os que aguardam pagamento, do que vence antes para o que vence depois.
	ObterEsperando(contexto context.Context) ([]*pedido.Pedido, error)
	// ObterParaSeparar traz os que já foram pagos, do mais antigo para o mais novo.
	ObterParaSeparar(contexto context.Context) ([]*pedido.Pedido, error)
	// ObterDevolvendo traz os que têm uma devolução sem resposta do provedor.
	ObterDevolvendo(contexto context.Context) ([]*pedido.Pedido, error)
	// Buscar traz do mais novo para o mais antigo.
	Buscar(contexto context.Context, filtro pedido.Filtro) ([]*pedido.Pedido, error)
}

// VendaRepo conta as peças vendidas de cada produto. Pedido sem pagamento, cancelado ou reembolsado não conta.
type VendaRepo interface {
	ContarPorProduto(contexto context.Context, desde time.Time) (map[string]int, error)
}
