package pedido

import (
	"time"

	"ecraft/backend/domain"
)

// LinhaNoPainel é uma linha da lista de pedidos da família.
type LinhaNoPainel struct {
	domain.ObjetoDeValor `json:"-"`
	Numero               int             `json:"numero"`
	Situacao             Situacao        `json:"situacao"`
	CriadoEm             time.Time       `json:"criadoEm"`
	Nome                 string          `json:"nome"`
	Pecas                int             `json:"pecas"`
	Total                domain.Dinheiro `json:"totalCentavos"`
	ADevolver            domain.Dinheiro `json:"aDevolverCentavos"`
	Devolvendo           bool            `json:"devolvendo"`
}

// PedidoNoPainel tem CPF e telefone: só a família pode receber.
type PedidoNoPainel struct {
	domain.ObjetoDeValor `json:"-"`
	Numero               int                 `json:"numero"`
	Codigo               string              `json:"codigo"`
	Situacao             Situacao            `json:"situacao"`
	CriadoEm             time.Time           `json:"criadoEm"`
	VenceEm              time.Time           `json:"venceEm"`
	Comprador            Comprador           `json:"comprador"`
	Destino              Endereco            `json:"destino"`
	Entrega              ResumoEntrega       `json:"entrega"`
	Itens                []ResumoItem        `json:"itens"`
	Produtos             domain.Dinheiro     `json:"produtosCentavos"`
	Total                domain.Dinheiro     `json:"totalCentavos"`
	Pagamentos           []PagamentoNoPainel `json:"pagamentos"`
	Reembolsos           []Reembolso         `json:"reembolsos"`
	Historico            []Mudanca           `json:"historico"`
	ADevolver            domain.Dinheiro     `json:"aDevolverCentavos"`
	// Livre é o que resta do dinheiro. Devolver tudo isso encerra o pedido.
	Livre             domain.Dinheiro `json:"livreCentavos"`
	Proximo           Passo           `json:"proximo"`
	TemEtiqueta       bool            `json:"temEtiqueta"`
	PodeGerarEtiqueta bool            `json:"podeGerarEtiqueta"`
	PodeTerNota       bool            `json:"podeTerNota"`
	NotaNumero        string          `json:"notaNumero"`
	NotaTemArquivo    bool            `json:"notaTemArquivo"`
}

type PagamentoNoPainel struct {
	domain.ObjetoDeValor `json:"-"`
	ID                   string            `json:"id"`
	Forma                Forma             `json:"forma"`
	Situacao             SituacaoPagamento `json:"situacao"`
	Valor                domain.Dinheiro   `json:"valorCentavos"`
	Devolvido            domain.Dinheiro   `json:"devolvidoCentavos"`
	Restante             domain.Dinheiro   `json:"restanteCentavos"`
	CriadoEm             time.Time         `json:"criadoEm"`
}

func (pedido *Pedido) ResumirNaLista() LinhaNoPainel {
	dados, pecas := pedido.dados, 0
	for _, item := range dados.Itens {
		pecas += item.Quantidade
	}
	return LinhaNoPainel{Numero: dados.Numero, Situacao: dados.Situacao, CriadoEm: dados.CriadoEm, Nome: dados.Comprador.Nome, Pecas: pecas, Total: pedido.Total(), ADevolver: pedido.ADevolver(), Devolvendo: pedido.Devolvendo()}
}

func (pedido *Pedido) ResumirNoPainel(agora time.Time) PedidoNoPainel {
	dados, resumo := pedido.dados, pedido.Resumir(agora)
	painel := PedidoNoPainel{
		Numero: dados.Numero, Codigo: dados.Codigo, Situacao: dados.Situacao, CriadoEm: dados.CriadoEm, VenceEm: dados.VenceEm,
		Comprador: dados.Comprador, Destino: dados.Destino, Entrega: resumo.Entrega, Itens: resumo.Itens, Produtos: resumo.Produtos, Total: resumo.Total,
		Pagamentos: []PagamentoNoPainel{}, Reembolsos: append([]Reembolso{}, dados.Reembolsos...), Historico: append([]Mudanca{}, dados.Historico...),
		ADevolver: resumo.ADevolver, Livre: pedido.livre(), Proximo: pedido.ProximoPasso(),
		TemEtiqueta: dados.Entrega.Etiqueta != "", PodeGerarEtiqueta: dados.Entrega.Etiqueta == "" && pedido.ConferirSePodeGerarEtiqueta() == nil,
		PodeTerNota: pedido.ConferirSeTemNota() == nil, NotaNumero: dados.Nota.Numero, NotaTemArquivo: dados.Nota.Arquivo != "",
	}
	for _, pagamento := range dados.Pagamentos {
		painel.Pagamentos = append(painel.Pagamentos, PagamentoNoPainel{ID: pagamento.ID, Forma: pagamento.Forma, Situacao: pagamento.Situacao, Valor: pagamento.Valor, Devolvido: pagamento.Devolvido, Restante: pedido.Restante(pagamento), CriadoEm: pagamento.CriadoEm})
	}
	return painel
}
