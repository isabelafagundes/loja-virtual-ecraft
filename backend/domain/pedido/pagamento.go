package pedido

import (
	"errors"
	"slices"
	"time"

	"ecraft/backend/domain"
)

type Forma string

const (
	Pix    Forma = "pix"
	Cartao Forma = "cartao"
	Boleto Forma = "boleto"
	Saldo  Forma = "saldo"
)

type SituacaoPagamento string

const (
	Pendente            SituacaoPagamento = "pendente"
	Aprovado            SituacaoPagamento = "aprovado"
	Recusado            SituacaoPagamento = "recusado"
	PagamentoCancelado  SituacaoPagamento = "cancelado"
	PagamentoDevolvido  SituacaoPagamento = "devolvido"
	pagamentosPorPedido                   = 10
)

// Um pagamento só avança. Assim um aviso atrasado não desfaz um mais novo.
var avanco = map[SituacaoPagamento]int{Pendente: 1, Recusado: 2, PagamentoCancelado: 2, Aprovado: 3, PagamentoDevolvido: 4}

// Pagamento é uma tentativa. O pedido pode ter várias: recusou o cartão, pagou no Pix.
type Pagamento struct {
	domain.Entidade `json:"-"`
	ID              string
	Forma           Forma
	Situacao        SituacaoPagamento
	Valor           domain.Dinheiro
	// Devolvido é quanto deste pagamento já voltou para a cliente.
	Devolvido domain.Dinheiro
	CriadoEm  time.Time
}

func (pagamento Pagamento) liquido() domain.Dinheiro {
	if pagamento.Situacao != Aprovado {
		return 0
	}
	return pagamento.Valor - pagamento.Devolvido
}

// devolver só cresce, porque os avisos podem chegar fora de ordem.
func (pagamento *Pagamento) devolver(total domain.Dinheiro) {
	pagamento.Devolvido = min(pagamento.Valor, max(pagamento.Devolvido, total))
	if pagamento.Devolvido == pagamento.Valor {
		pagamento.Situacao = PagamentoDevolvido
	}
}

// Prazos dizem por quanto tempo a peça fica guardada em cada forma de pagar.
type Prazos struct{ Pix, Boleto time.Duration }

func (prazos Prazos) de(forma Forma) time.Duration {
	if forma == Pix {
		return prazos.Pix
	}
	// O cartão em análise também pode levar dias.
	return prazos.Boleto
}

type PagamentoInvalido struct{ domain.FalhaDominio }

func pagamentoInvalido() error {
	return PagamentoInvalido{domain.NovaFalhaDominio(domain.DadoInvalido, "PAGAMENTO_INVALIDO", "Não entendemos os dados do pagamento.")}
}

// ReceberPagamento anota o que o provedor confirmou e muda o pedido se for o caso.
// Repetir a mesma informação não tem efeito.
func (pedido *Pedido) ReceberPagamento(novo Pagamento, prateleira Prateleira, prazos Prazos, agora time.Time) error {
	if novo.ID == "" || novo.Valor <= 0 || novo.Devolvido < 0 || novo.Devolvido > novo.Valor || avanco[novo.Situacao] == 0 || !slices.Contains([]Forma{Pix, Cartao, Boleto, Saldo}, novo.Forma) {
		return pagamentoInvalido()
	}
	if novo.Situacao == PagamentoDevolvido {
		novo.Devolvido = novo.Valor
	} else if novo.Devolvido == novo.Valor {
		novo.Situacao = PagamentoDevolvido
	}
	posicao := slices.IndexFunc(pedido.dados.Pagamentos, func(anterior Pagamento) bool { return anterior.ID == novo.ID })
	if posicao >= 0 && novo.Situacao == Aprovado && pedido.dados.Pagamentos[posicao].Situacao == Aprovado {
		pedido.dados.Pagamentos[posicao].devolver(novo.Devolvido)
		return nil
	}
	if posicao >= 0 && avanco[novo.Situacao] <= avanco[pedido.dados.Pagamentos[posicao].Situacao] {
		return nil
	}
	novo.CriadoEm = novo.CriadoEm.UTC()
	if posicao >= 0 {
		pedido.dados.Pagamentos[posicao].Situacao, pedido.dados.Pagamentos[posicao].Devolvido = novo.Situacao, novo.Devolvido
	} else {
		pedido.dados.Pagamentos = append(pedido.dados.Pagamentos, novo)
	}
	switch novo.Situacao {
	case Pendente:
		return pedido.prorrogar(novo.CriadoEm.Add(prazos.de(novo.Forma)), prateleira)
	case Aprovado:
		return pedido.quitar(novo, prateleira, agora)
	case PagamentoDevolvido:
		// Pode ser a notícia de uma devolução pedida no painel, que chegou antes da resposta.
		var origem *Reembolso
		for posicao := range pedido.dados.Reembolsos {
			if reembolso := &pedido.dados.Reembolsos[posicao]; reembolso.Pagamento == novo.ID && reembolso.Situacao == ReembolsoAndando {
				origem = reembolso
			}
		}
		return pedido.encerrarSemDinheiro(origem, prateleira, agora)
	}
	return nil
}

func (pedido *Pedido) prorrogar(prazo time.Time, prateleira Prateleira) error {
	if pedido.dados.Situacao != AguardandoPagamento || !prazo.After(pedido.dados.VenceEm) {
		return nil
	}
	pedido.dados.VenceEm = prazo
	for _, item := range prateleira {
		if erro := item.Prorrogar(pedido.reserva(), prazo); erro != nil {
			return erro
		}
	}
	return nil
}

func (pedido *Pedido) quitar(novo Pagamento, prateleira Prateleira, agora time.Time) error {
	// Ela excluiu a conta e o endereço já foi apagado: não há para onde mandar.
	if pedido.Apagado() {
		return nil
	}
	// Um valor menor não quita. Num pedido já pago, é pagamento em dobro. Os dois ficam em ADevolver.
	if novo.Valor < pedido.Total() || !slices.Contains([]Situacao{AguardandoPagamento, Cancelado}, pedido.dados.Situacao) {
		return nil
	}
	observacao := ""
	if pedido.dados.Situacao == Cancelado {
		// Pagou depois do prazo: o pedido volta se ainda houver todas as peças.
		if erro := pedido.Reservar(prateleira); erro != nil {
			for _, item := range prateleira {
				item.Liberar(pedido.reserva())
			}
			if errors.As(erro, new(SemEstoque)) {
				return nil
			}
			return erro
		}
		observacao = "O pagamento chegou depois do prazo"
	}
	for _, item := range prateleira {
		if erro := item.Vender(pedido.reserva(), agora); erro != nil {
			return erro
		}
	}
	return pedido.mudar(Pago, Loja, observacao, agora)
}

func (pedido *Pedido) vendido() bool { return slices.Contains(Vendidas, pedido.dados.Situacao) }

// recebido desconta o que já foi devolvido.
func (pedido *Pedido) recebido() domain.Dinheiro {
	soma := domain.Dinheiro(0)
	for _, pagamento := range pedido.dados.Pagamentos {
		soma += pagamento.liquido()
	}
	return soma
}

// ADevolver é o dinheiro que entrou sem um pedido para entregar: atrasado, a menos ou em dobro.
func (pedido *Pedido) ADevolver() domain.Dinheiro {
	if pedido.vendido() {
		return max(0, pedido.recebido()-pedido.Total())
	}
	return pedido.recebido()
}

// PodePagar vale também depois de uma recusa, enquanto as peças estiverem guardadas.
func (pedido *Pedido) PodePagar(agora time.Time) bool {
	return pedido.dados.Situacao == AguardandoPagamento && !pedido.Vencido(agora) && len(pedido.dados.Pagamentos) < pagamentosPorPedido
}

// ConferirSePodePagar explica à cliente por que não dá mais.
func (pedido *Pedido) ConferirSePodePagar(agora time.Time) error {
	if pedido.PodePagar(agora) {
		return nil
	}
	mensagem := "Este pedido não está mais esperando pagamento."
	if pedido.Vencido(agora) {
		mensagem = "O prazo para pagar este pedido acabou."
	} else if pedido.dados.Situacao == AguardandoPagamento {
		mensagem = "Foram muitas tentativas neste pedido. Fale com a gente para terminar a compra."
	}
	return MudancaProibida{domain.NovaFalhaDominio(domain.Conflito, "NAO_PODE_PAGAR", mensagem)}
}

// UltimoPagamento é o que a página mostra. Vazio quando ela ainda não tentou pagar.
func (pedido *Pedido) UltimoPagamento() Pagamento {
	for _, pagamento := range pedido.dados.Pagamentos {
		if pagamento.Situacao == Aprovado {
			return pagamento
		}
	}
	if total := len(pedido.dados.Pagamentos); total > 0 {
		return pedido.dados.Pagamentos[total-1]
	}
	return Pagamento{}
}

// Pendentes são os que o provedor ainda pode aprovar.
func (pedido *Pedido) Pendentes() []string {
	var ids []string
	for _, pagamento := range pedido.dados.Pagamentos {
		if pagamento.Situacao == Pendente {
			ids = append(ids, pagamento.ID)
		}
	}
	return ids
}
