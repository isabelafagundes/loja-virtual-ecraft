package pedido

import (
	"fmt"
	"strconv"
	"time"

	"ecraft/backend/domain"
)

type TipoEmail string

const (
	EmailRecebido    TipoEmail = "recebido"
	EmailPendente    TipoEmail = "pendente"
	EmailPago        TipoEmail = "pago"
	EmailEnviado     TipoEmail = "enviado"
	EmailEntregue    TipoEmail = "entregue"
	EmailCancelado   TipoEmail = "cancelado"
	EmailReembolsado TipoEmail = "reembolsado"
	// EmailDevolucao avisa que o dinheiro entrou, mas não há pedido para entregar.
	EmailDevolucao TipoEmail = "devolucao"
	// EmailReembolso conta uma devolução que não encerra o pedido. A referência é o ID dela.
	EmailReembolso TipoEmail = "reembolso"
	// EmailRastreio corrige o código. A referência é o código novo.
	EmailRastreio TipoEmail = "rastreio"
)

// A separação não manda e-mail: é um passo de dentro da loja.
var emailDaSituacao = map[Situacao]TipoEmail{
	AguardandoPagamento: EmailRecebido, Pago: EmailPago, Enviado: EmailEnviado, Entregue: EmailEntregue, Cancelado: EmailCancelado, Reembolsado: EmailReembolsado,
}

// AvisoDeEmail pede um e-mail. A mesma referência nunca manda dois.
type AvisoDeEmail struct {
	domain.ObjetoDeValor `json:"-"`
	Tipo                 TipoEmail
	Referencia           string
}

// EmailsDesde diz o que a cliente precisa saber do que mudou no pedido.
func (pedido *Pedido) EmailsDesde(antes *Pedido) []AvisoDeEmail {
	var avisos []AvisoDeEmail
	for posicao := len(antes.dados.Historico); posicao < len(pedido.dados.Historico); posicao++ {
		if tipo, tem := emailDaSituacao[pedido.dados.Historico[posicao].Situacao]; tem {
			avisos = append(avisos, AvisoDeEmail{Tipo: tipo, Referencia: strconv.Itoa(posicao)})
		}
	}
	situacoes := map[string]SituacaoPagamento{}
	for _, pagamento := range antes.dados.Pagamentos {
		situacoes[pagamento.ID] = pagamento.Situacao
	}
	for _, pagamento := range pedido.dados.Pagamentos {
		if situacoes[pagamento.ID] == pagamento.Situacao {
			continue
		}
		switch {
		case pagamento.Situacao == Pendente && (pagamento.Forma == Pix || pagamento.Forma == Boleto):
			avisos = append(avisos, AvisoDeEmail{Tipo: EmailPendente, Referencia: pagamento.ID})
		case pagamento.Situacao == Aprovado && pedido.ADevolver() > antes.ADevolver():
			avisos = append(avisos, AvisoDeEmail{Tipo: EmailDevolucao, Referencia: pagamento.ID})
		}
	}
	if pedido.dados.Situacao == Enviado && antes.dados.Situacao == Enviado && pedido.dados.Entrega.Rastreio != antes.dados.Entrega.Rastreio {
		avisos = append(avisos, AvisoDeEmail{Tipo: EmailRastreio, Referencia: pedido.dados.Entrega.Rastreio})
	}
	for _, reembolso := range pedido.dados.Reembolsos {
		anterior := antes.acharReembolso(reembolso.ID)
		if reembolso.Situacao == ReembolsoFeito && (anterior == nil || anterior.Situacao != ReembolsoFeito) && !pedido.jaContou(antes, reembolso) {
			avisos = append(avisos, AvisoDeEmail{Tipo: EmailReembolso, Referencia: reembolso.ID})
		}
	}
	return avisos
}

// jaContou quer dizer que o e-mail de pedido reembolsado já fala desta devolução.
func (pedido *Pedido) jaContou(antes *Pedido, reembolso Reembolso) bool {
	if pedido.dados.Situacao != Reembolsado {
		return false
	}
	devolvido := func(dono *Pedido) domain.Dinheiro {
		for _, pagamento := range dono.dados.Pagamentos {
			if pagamento.ID == reembolso.Pagamento {
				return pagamento.Devolvido
			}
		}
		return 0
	}
	return antes.dados.Situacao != Reembolsado || devolvido(antes) == devolvido(pedido)
}

type Botao struct {
	domain.ObjetoDeValor `json:"-"`
	Nome                 string
	Endereco             string
}

// Mensagem é o e-mail sem a aparência. Não leva CPF nem telefone.
type Mensagem struct {
	domain.ObjetoDeValor `json:"-"`
	// Chave deixa o serviço de e-mail descartar um envio repetido.
	Chave      string
	Para       string
	Assunto    string
	Titulo     string
	Paragrafos []string
	Itens      []string
	Botao      Botao
}

// O Brasil não tem mais horário de verão.
var brasilia = time.FixedZone("Brasília", -3*60*60)

// Escrever monta o e-mail com a situação de agora. Devolve falso se ele já não faz
// sentido, por exemplo o aviso para pagar um pedido que já foi pago.
func (pedido *Pedido) Escrever(aviso AvisoDeEmail, enderecoDaLoja string) (Mensagem, bool) {
	dados := pedido.dados
	if pedido.Apagado() {
		return Mensagem{}, false
	}
	nome, numero := pedido.primeiroNome(), dados.Numero
	mensagem := Mensagem{Para: dados.Comprador.Email, Botao: Botao{Nome: "Ver meu pedido", Endereco: enderecoDaLoja + "/pedido/" + dados.Codigo}}
	prazo := dados.VenceEm.In(brasilia).Format("02/01/2006 às 15:04")
	escrever := func(assunto, titulo string, paragrafos ...string) {
		mensagem.Assunto, mensagem.Titulo, mensagem.Paragrafos = fmt.Sprintf("Pedido %d: %s", numero, assunto), titulo, paragrafos
	}
	switch aviso.Tipo {
	case EmailRecebido:
		escrever("recebemos a sua compra", fmt.Sprintf("Recebemos o seu pedido, %s!", nome),
			"Assim que o pagamento for confirmado, começamos a separar.", "Guarde este e-mail: pelo botão abaixo você acompanha o pedido quando quiser.")
		for _, item := range dados.Itens {
			linha := fmt.Sprintf("%d x %s", item.Quantidade, item.Nome)
			if item.Opcao != "" {
				linha += ", " + item.Opcao
			}
			mensagem.Itens = append(mensagem.Itens, linha+": "+item.Total().String())
		}
		mensagem.Itens = append(mensagem.Itens, dados.Entrega.Nome+": "+dados.Entrega.Valor.String(), "Total: "+pedido.Total().String())
	case EmailPendente:
		if dados.Situacao != AguardandoPagamento || len(pedido.Pendentes()) == 0 {
			return Mensagem{}, false
		}
		if pedido.UltimoPagamento().Forma == Boleto {
			escrever("falta só pagar o boleto", "Falta só pagar o boleto",
				fmt.Sprintf("O valor é %s. Pague até %s para garantir seus produtos.", pedido.Total(), prazo),
				"Pague no aplicativo do banco ou na lotérica. O banco leva até 2 dias úteis para confirmar.", "Se já pagou, não precisa fazer nada. Avisamos quando o pagamento cair.")
		} else {
			escrever("falta só pagar o Pix", "Falta só pagar o Pix",
				fmt.Sprintf("O valor é %s. Pague até %s para garantir seus produtos.", pedido.Total(), prazo),
				"Abra o aplicativo do seu banco, escolha pagar com Pix e confira o valor antes de confirmar.", "Se já pagou, não precisa fazer nada.")
		}
	case EmailPago:
		escrever("pagamento confirmado", fmt.Sprintf("Pagamento confirmado. Obrigada, %s!", nome), fmt.Sprintf("Recebemos %s e vamos começar a separar o seu pedido.", pedido.Total()))
	case EmailEnviado:
		escrever("está a caminho", "Seu pedido está a caminho", fmt.Sprintf("Foi por %s.", dados.Entrega.Nome), "Código de rastreio: "+dados.Entrega.Rastreio)
	case EmailRastreio:
		if aviso.Referencia != dados.Entrega.Rastreio {
			return Mensagem{}, false
		}
		escrever("o código de rastreio mudou", "Corrigimos o código de rastreio", "O código certo é: "+dados.Entrega.Rastreio, "Use este no lugar do que mandamos antes.")
	case EmailEntregue:
		escrever("foi entregue", "Seu pedido foi entregue", fmt.Sprintf("Esperamos que você goste, %s.", nome), "Se algo não estiver certo, fale com a gente em até 7 dias.")
	case EmailCancelado:
		if dados.Situacao != Cancelado {
			return Mensagem{}, false
		}
		escrever("foi cancelado", "Seu pedido foi cancelado", "O prazo para pagar acabou. Se ainda quiser os produtos, é só comprar de novo.",
			"Se você pagou e recebeu este aviso, não se preocupe: quando o pagamento chegar, a gente avisa por aqui.")
	case EmailReembolsado:
		escrever("devolvemos o seu dinheiro", "Devolvemos o seu dinheiro", "O valor volta pela mesma forma de pagamento. No cartão, pode aparecer só na próxima fatura.")
	case EmailReembolso:
		reembolso := pedido.acharReembolso(aviso.Referencia)
		if reembolso == nil {
			return Mensagem{}, false
		}
		escrever("devolvemos "+reembolso.Valor.String(), "Devolvemos "+reembolso.Valor.String(), "O valor volta pela mesma forma de pagamento. No cartão, pode aparecer só na próxima fatura.")
	case EmailDevolucao:
		if pedido.ADevolver() == 0 {
			return Mensagem{}, false
		}
		escrever("vamos devolver um pagamento", "Vamos devolver um pagamento",
			fmt.Sprintf("Recebemos %s que não entraram em nenhum pedido: o pagamento chegou depois do prazo, com outro valor ou em dobro.", pedido.ADevolver()),
			"Você não precisa fazer nada. A devolução é pela mesma forma de pagamento.")
	default:
		return Mensagem{}, false
	}
	return mensagem, true
}
