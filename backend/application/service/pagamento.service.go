package service

import (
	"context"
	"time"

	"ecraft/backend/domain"
	"ecraft/backend/domain/pedido"
)

type Cobranca struct {
	domain.ObjetoDeValor `json:"-"`
	Codigo               string
	Numero               int
	Total                domain.Dinheiro
	ParcelasMaximas      int
}

type Aviso struct {
	domain.ObjetoDeValor `json:"-"`
	ID                   string `json:"id"`
	Pagamento            string `json:"pagamento"`
}

// AvisoFalso é um aviso sem a assinatura do provedor.
type AvisoFalso struct{ domain.FalhaDominio }

func NovoAvisoFalso() AvisoFalso {
	return AvisoFalso{domain.NovaFalhaDominio(domain.SemPermissao, "AVISO_FALSO", "Aviso sem assinatura válida.")}
}

type PagamentoNaoEncontrado struct{ domain.FalhaDominio }

func NovoPagamentoNaoEncontrado() PagamentoNaoEncontrado {
	return PagamentoNaoEncontrado{domain.NovaFalhaDominio(domain.NaoEncontrado, "PAGAMENTO_NAO_ENCONTRADO", "Não achamos este pagamento. Volte ao pedido e toque em Pagar agora.")}
}

// PagamentoService é quem recebe o dinheiro. Hoje é simulado, depois será o Mercado Pago.
type PagamentoService interface {
	// Iniciar devolve o endereço da página onde a cliente paga.
	Iniciar(contexto context.Context, cobranca Cobranca) (string, error)
	// Obter diz também de qual pedido é o pagamento.
	Obter(contexto context.Context, id string) (codigo string, pagamento pedido.Pagamento, erro error)
	BuscarDoPedido(contexto context.Context, codigo string) ([]pedido.Pagamento, error)
	// Cancelar impede que um Pix ou boleto pendente ainda seja pago.
	Cancelar(contexto context.Context, id string) error
	// LerAviso só aceita o que o provedor assinou. O aviso diz qual pagamento mudou, não como ele está.
	LerAviso(corpo []byte, assinatura string) (Aviso, error)
}

// AvisoService lembra os avisos já tratados.
type AvisoService interface {
	JaTratado(contexto context.Context, id string) (bool, error)
	Anotar(contexto context.Context, id string, em time.Time) error
}

// SimuladorService faz, na demonstração, o papel da cliente na página do provedor.
// Cada ação devolve o aviso assinado que o provedor mandaria para a loja.
type SimuladorService interface {
	Pagar(contexto context.Context, codigo string, forma pedido.Forma, recusar bool) (corpo []byte, assinatura string, erro error)
	ConfirmarPendente(contexto context.Context, codigo string) (corpo []byte, assinatura string, erro error)
}
