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
	Formas               []pedido.Forma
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

// Devolucao pede a volta de todo ou parte de um pagamento.
type Devolucao struct {
	domain.ObjetoDeValor `json:"-"`
	// Chave é a mesma em toda tentativa: o provedor nunca devolve duas vezes com ela.
	Chave     string
	Codigo    string
	Pagamento pedido.Pagamento
	Valor     domain.Dinheiro
}

// DevolucaoRecusada é uma resposta definitiva do provedor: tentar de novo igual não adianta.
type DevolucaoRecusada struct{ domain.FalhaDominio }

func NovaDevolucaoRecusada(mensagem string) error {
	return DevolucaoRecusada{domain.NovaFalhaDominio(domain.Conflito, "DEVOLUCAO_RECUSADA", mensagem)}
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
	// Devolver responde como o pagamento ficou. Um erro que não seja DevolucaoRecusada quer
	// dizer que não se sabe: pode ter dado certo.
	Devolver(contexto context.Context, devolucao Devolucao) (pedido.Pagamento, error)
	// LerAviso só aceita o que o provedor assinou. O aviso diz qual pagamento mudou, não como ele está.
	LerAviso(corpo []byte, assinatura string) (Aviso, error)
}

// AvisoService lembra os avisos já tratados.
type AvisoService interface {
	JaTratado(contexto context.Context, id string) (bool, error)
	Anotar(contexto context.Context, id string, em time.Time) error
}

// ResultadoDoAviso diz o que a loja fez com o que o provedor mandou.
type ResultadoDoAviso string

const (
	AvisoTratado  ResultadoDoAviso = "tratado"
	AvisoRecusado ResultadoDoAviso = "recusado"
	AvisoFalhou   ResultadoDoAviso = "falhou"
)

// Notificacao é a linha que a família vê para investigar um problema.
type Notificacao struct {
	domain.ObjetoDeValor `json:"-"`
	ID                   string           `json:"id"`
	Pagamento            string           `json:"pagamento"`
	Pedido               int              `json:"pedido"`
	Resultado            ResultadoDoAviso `json:"resultado"`
	Detalhe              string           `json:"detalhe"`
	Vezes                int              `json:"vezes"`
	PrimeiraEm           time.Time        `json:"primeiraEm"`
	UltimaEm             time.Time        `json:"ultimaEm"`
}

// NotificacaoService junta numa linha só as cópias do mesmo aviso.
type NotificacaoService interface {
	Registrar(contexto context.Context, nova Notificacao) error
	// ObterUltimas vem da mais nova para a mais antiga.
	ObterUltimas(contexto context.Context, limite int) ([]Notificacao, error)
	ApagarAntesDe(contexto context.Context, data time.Time) error
}

type FormaDesligada struct{ domain.FalhaDominio }

func NovaFormaDesligada() FormaDesligada {
	return FormaDesligada{domain.NovaFalhaDominio(domain.DadoInvalido, "FORMA_DESLIGADA", "Esta forma de pagamento não está disponível agora. Escolha outra.")}
}

// SimuladorService faz, na demonstração, o papel da cliente na página do provedor.
// Cada ação devolve o aviso assinado que o provedor mandaria para a loja.
type SimuladorService interface {
	Pagar(contexto context.Context, codigo string, forma pedido.Forma, recusar bool) (corpo []byte, assinatura string, erro error)
	ConfirmarPendente(contexto context.Context, codigo string) (corpo []byte, assinatura string, erro error)
}
