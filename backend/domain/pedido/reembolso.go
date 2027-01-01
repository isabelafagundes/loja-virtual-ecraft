package pedido

import (
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"ecraft/backend/domain"
)

type SituacaoReembolso string

const (
	// ReembolsoAndando já foi pedido ao provedor, mas a resposta ainda não chegou.
	ReembolsoAndando  SituacaoReembolso = "andando"
	ReembolsoFeito    SituacaoReembolso = "feito"
	ReembolsoRecusado SituacaoReembolso = "recusado"
)

// Reembolso devolve todo ou parte de um pagamento. É anotado antes de falar com o provedor:
// se a resposta se perder, a loja repete com o mesmo ID e o dinheiro não sai duas vezes.
type Reembolso struct {
	domain.Entidade `json:"-"`
	ID              string            `json:"id"`
	Pagamento       string            `json:"pagamento"`
	Valor           domain.Dinheiro   `json:"valorCentavos"`
	Motivo          string            `json:"motivo"`
	Responsavel     string            `json:"responsavel"`
	Em              time.Time         `json:"em"`
	VoltamPecas     bool              `json:"voltamPecas"`
	Situacao        SituacaoReembolso `json:"situacao"`
	// Recusa é a explicação do provedor.
	Recusa string `json:"recusa"`
}

type (
	// ReembolsoMudou avisa que outra pessoa devolveu algo enquanto esta olhava a tela.
	ReembolsoMudou       struct{ domain.FalhaDominio }
	ReembolsoEmAndamento struct{ domain.FalhaDominio }
)

const letrasMaximasNoMotivo = 200

// PedirReembolso separa o valor. O restante visto é o que estava na tela de quem pediu.
// Repetir o mesmo ID não tem efeito.
func (pedido *Pedido) PedirReembolso(novo Reembolso, restanteVisto domain.Dinheiro, agora time.Time) error {
	if anterior := pedido.acharReembolso(novo.ID); anterior != nil {
		if anterior.Pagamento != novo.Pagamento || anterior.Valor != novo.Valor {
			return invalido("Esta devolução já foi feita com outro valor. Abra o pedido de novo.")
		}
		return nil
	}
	if len(novo.ID) < letrasMinimasNaChave || len(novo.ID) > letrasMaximasNaChave {
		return invalido("Não entendemos o envio. Abra o pedido de novo.")
	}
	posicao := slices.IndexFunc(pedido.dados.Pagamentos, func(pagamento Pagamento) bool { return pagamento.ID == novo.Pagamento })
	if posicao < 0 {
		return domain.NovoDadoErrado("pagamento", "Escolha qual pagamento devolver.")
	}
	restante := pedido.Restante(pedido.dados.Pagamentos[posicao])
	if restante != restanteVisto {
		return ReembolsoMudou{domain.NovaFalhaDominio(domain.Conflito, "REEMBOLSO_MUDOU", fmt.Sprintf("Este pedido mudou enquanto você olhava: agora dá para devolver até %s. Confira e envie de novo.", restante))}
	}
	novo.Motivo = strings.TrimSpace(novo.Motivo)
	switch {
	case restante == 0:
		return domain.NovoDadoErrado("valor", "Não há mais nada para devolver neste pagamento.")
	case novo.Valor <= 0:
		return domain.NovoDadoErrado("valor", "Escreva o valor. Exemplo: 24,90")
	case novo.Valor > restante:
		return domain.NovoDadoErrado("valor", fmt.Sprintf("Só dá para devolver até %s.", restante))
	case novo.Motivo == "":
		return domain.NovoDadoErrado("motivo", "Conte o motivo.")
	case utf8.RuneCountInString(novo.Motivo) > letrasMaximasNoMotivo:
		return domain.NovoDadoErrado("motivo", fmt.Sprintf("O motivo pode ter até %d letras.", letrasMaximasNoMotivo))
	case novo.Responsavel == "":
		return invalido("Falta dizer quem está devolvendo.")
	case novo.VoltamPecas && (!pedido.vendido() || pedido.livre() != novo.Valor):
		return invalido("Os produtos só voltam sozinhos ao estoque quando todo o dinheiro é devolvido. Ajuste pela tela de estoque.")
	}
	novo.Situacao, novo.Recusa, novo.Em = ReembolsoAndando, "", agora.UTC()
	pedido.dados.Reembolsos = append(pedido.dados.Reembolsos, novo)
	return nil
}

// ConfirmarReembolso recebe o pagamento como o provedor diz que ficou.
func (pedido *Pedido) ConfirmarReembolso(id string, atual Pagamento, prateleira Prateleira, agora time.Time) error {
	reembolso := pedido.acharReembolso(id)
	if reembolso == nil || reembolso.Pagamento != atual.ID {
		return pagamentoInvalido()
	}
	if reembolso.Situacao == ReembolsoFeito {
		return nil
	}
	reembolso.Situacao, reembolso.Recusa = ReembolsoFeito, ""
	feitos := domain.Dinheiro(0)
	for _, outro := range pedido.dados.Reembolsos {
		if outro.Pagamento == atual.ID && outro.Situacao == ReembolsoFeito {
			feitos += outro.Valor
		}
	}
	for posicao := range pedido.dados.Pagamentos {
		if pagamento := &pedido.dados.Pagamentos[posicao]; pagamento.ID == atual.ID {
			pagamento.devolver(max(atual.Devolvido, feitos))
		}
	}
	return pedido.encerrarSemDinheiro(reembolso, prateleira, agora)
}

// RecusarReembolso libera o valor para outra tentativa.
func (pedido *Pedido) RecusarReembolso(id, explicacao string) {
	if reembolso := pedido.acharReembolso(id); reembolso != nil && reembolso.Situacao == ReembolsoAndando {
		reembolso.Situacao, reembolso.Recusa = ReembolsoRecusado, explicacao
	}
}

// ReembolsosAndando são os que ainda esperam a resposta do provedor.
func (pedido *Pedido) ReembolsosAndando() []Reembolso {
	return slices.DeleteFunc(slices.Clone(pedido.dados.Reembolsos), func(reembolso Reembolso) bool { return reembolso.Situacao != ReembolsoAndando })
}

func (pedido *Pedido) acharReembolso(id string) *Reembolso {
	posicao := slices.IndexFunc(pedido.dados.Reembolsos, func(reembolso Reembolso) bool { return reembolso.ID == id })
	if posicao < 0 {
		return nil
	}
	return &pedido.dados.Reembolsos[posicao]
}

// Restante é o que ainda dá para devolver de um pagamento.
func (pedido *Pedido) Restante(pagamento Pagamento) domain.Dinheiro {
	restante := pagamento.liquido()
	for _, reembolso := range pedido.dados.Reembolsos {
		if reembolso.Pagamento == pagamento.ID && reembolso.Situacao == ReembolsoAndando {
			restante -= reembolso.Valor
		}
	}
	return max(0, restante)
}

// livre é o dinheiro do pedido que não foi nem está sendo devolvido.
func (pedido *Pedido) livre() domain.Dinheiro {
	soma := domain.Dinheiro(0)
	for _, pagamento := range pedido.dados.Pagamentos {
		soma += pedido.Restante(pagamento)
	}
	return soma
}

// encerrarSemDinheiro muda o pedido para reembolsado quando não sobrou nada dele.
// O reembolso é nulo quando a devolução foi feita direto no site do provedor.
func (pedido *Pedido) encerrarSemDinheiro(reembolso *Reembolso, prateleira Prateleira, agora time.Time) error {
	if !pedido.vendido() || pedido.recebido() > 0 {
		return nil
	}
	responsavel, motivo, voltam := Loja, "Pagamento devolvido", false
	if reembolso != nil {
		responsavel, motivo, voltam = reembolso.Responsavel, reembolso.Motivo, reembolso.VoltamPecas
	}
	if erro := pedido.mudar(Reembolsado, responsavel, motivo, agora); erro != nil || !voltam {
		return erro
	}
	for _, item := range pedido.dados.Itens {
		// Um produto que não existe mais na loja não tem para onde voltar.
		if guardado := prateleira.achar(item.SKU); guardado != nil {
			if erro := guardado.Devolver(pedido.reserva(), item.Quantidade, responsavel, agora); erro != nil {
				return erro
			}
		}
	}
	return nil
}

// conferirSemDevolucao não deixa despachar o que está sendo todo devolvido.
func (pedido *Pedido) conferirSemDevolucao() error {
	if pedido.Devolvendo() && pedido.vendido() && pedido.livre() == 0 {
		return ReembolsoEmAndamento{domain.NovaFalhaDominio(domain.Conflito, "REEMBOLSO_EM_ANDAMENTO", "O dinheiro deste pedido está sendo devolvido. Não envie os produtos.")}
	}
	return nil
}
