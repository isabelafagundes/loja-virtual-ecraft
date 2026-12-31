package component

import (
	"context"
	"fmt"

	"ecraft/backend/application/service"
	"ecraft/backend/domain"
	"ecraft/backend/domain/pedido"
)

// SimulacaoComponent só existe enquanto os serviços são simulados. Nunca em produção.
type SimulacaoComponent struct {
	Pagamento *PagamentoComponent
	Simulador service.SimuladorService
	Google    service.SimuladorGoogleService
}

// Pagar faz o que a cliente faria na página do provedor.
func (component *SimulacaoComponent) Pagar(contexto context.Context, codigo string, forma pedido.Forma, recusar bool) error {
	achado, erro := component.Pagamento.Pedidos.ObterPorCodigo(contexto, codigo)
	if erro != nil {
		return erro
	}
	if erro := achado.ConferirSePodePagar(component.Pagamento.Agora()); erro != nil {
		return erro
	}
	corpo, assinatura, erro := component.Simulador.Pagar(contexto, codigo, forma, recusar)
	if erro != nil {
		return erro
	}
	return component.Pagamento.ReceberAviso(contexto, corpo, assinatura)
}

// Avancar leva o pedido ao próximo passo, como a família fará no painel.
func (component *SimulacaoComponent) Avancar(contexto context.Context, codigo string) error {
	achado, erro := component.Pagamento.Pedidos.ObterPorCodigo(contexto, codigo)
	if erro != nil {
		return erro
	}
	if achado.Dados().Situacao == pedido.AguardandoPagamento {
		corpo, assinatura, erro := component.Simulador.ConfirmarPendente(contexto, codigo)
		if erro != nil {
			return erro
		}
		return component.Pagamento.ReceberAviso(contexto, corpo, assinatura)
	}
	agora := component.Pagamento.Agora()
	_, erro = component.Pagamento.Fechamento.Alterar(contexto, codigo, func(atual *pedido.Pedido, _ pedido.Prateleira) error {
		switch atual.Dados().Situacao {
		case pedido.Pago:
			return atual.Separar("demonstração", agora)
		case pedido.EmSeparacao:
			return atual.Enviar(fmt.Sprintf("EXEMPLO%dBR", atual.Dados().Numero), "demonstração", agora)
		case pedido.Enviado:
			return atual.Entregar("demonstração", agora)
		}
		return pedido.MudancaProibida{FalhaDominio: domain.NovaFalhaDominio(domain.Conflito, "MUDANCA_PROIBIDA", "Este pedido não tem próximo passo.")}
	})
	return erro
}
