package component

import (
	"context"
	"errors"
	"fmt"
	"time"

	"ecraft/backend/application/service"
	"ecraft/backend/application/usecase"
	"ecraft/backend/domain"
	"ecraft/backend/domain/pedido"
)

type PagamentoComponent struct {
	Configuracao *usecase.ConfiguracaoUseCase
	Pedidos      *usecase.PedidoUseCase
	Fechamento   service.FechamentoPedidoService
	Provedor     service.PagamentoService
	Avisos       service.AvisoService
	Agora        func() time.Time
}

type PagamentoIndisponivel struct{ domain.FalhaDominio }

// Iniciar devolve o endereço da página de pagamento. Serve também para tentar de novo.
func (component *PagamentoComponent) Iniciar(contexto context.Context, codigo string) (string, error) {
	achado, erro := component.Pedidos.ObterPorCodigo(contexto, codigo)
	if erro != nil {
		return "", erro
	}
	if erro := achado.ConferirSePodePagar(component.Agora()); erro != nil {
		return "", erro
	}
	dados := achado.Dados()
	endereco, erro := component.Provedor.Iniciar(contexto, service.Cobranca{Codigo: codigo, Numero: dados.Numero, Total: achado.Total(), ParcelasMaximas: dados.ParcelasMaximas})
	if erro != nil {
		return "", errors.Join(PagamentoIndisponivel{domain.NovaFalhaDominio(domain.Indisponivel, "PAGAMENTO_INDISPONIVEL", "A página de pagamento não abriu. Seus produtos estão guardados. Tente de novo em instantes.")}, erro)
	}
	return endereco, nil
}

// ReceberAviso é o único caminho para um pedido virar pago, junto com a conferência periódica.
// O aviso diz só qual pagamento mudou: a situação é perguntada ao provedor.
func (component *PagamentoComponent) ReceberAviso(contexto context.Context, corpo []byte, assinatura string) error {
	aviso, erro := component.Provedor.LerAviso(corpo, assinatura)
	if erro != nil {
		return erro
	}
	if tratado, erro := component.Avisos.JaTratado(contexto, aviso.ID); erro != nil || tratado {
		return erro
	}
	codigo, pagamento, erro := component.Provedor.Obter(contexto, aviso.Pagamento)
	if erro != nil {
		return erro
	}
	if erro := component.atualizar(contexto, codigo, []pedido.Pagamento{pagamento}, false); erro != nil {
		return erro
	}
	// Só no fim: se algo falhar antes, o provedor manda de novo e a loja trata.
	return component.Avisos.Anotar(contexto, aviso.ID, component.Agora())
}

// Conferir roda de tempos em tempos: acha pagamentos cujo aviso se perdeu e cancela os pedidos vencidos.
func (component *PagamentoComponent) Conferir(contexto context.Context) error {
	esperando, erro := component.Pedidos.ObterEsperando(contexto)
	if erro != nil {
		return erro
	}
	var falhas []error
	for _, atual := range esperando {
		if !atual.Vencido(component.Agora()) && len(atual.Pendentes()) == 0 {
			continue
		}
		// Sem resposta do provedor, não cancela: ela pode ter pago. Fica para a próxima vez.
		codigo := atual.Dados().Codigo
		pagamentos, erro := component.Provedor.BuscarDoPedido(contexto, codigo)
		if erro == nil {
			erro = component.atualizar(contexto, codigo, pagamentos, true)
		}
		if erro != nil {
			falhas = append(falhas, fmt.Errorf("pedido %d: %w", atual.Dados().Numero, erro))
		}
	}
	return errors.Join(falhas...)
}

func (component *PagamentoComponent) atualizar(contexto context.Context, codigo string, pagamentos []pedido.Pagamento, cancelarVencido bool) error {
	regras, erro := component.Configuracao.Obter(contexto)
	if erro != nil {
		return erro
	}
	prazos := pedido.Prazos{Pix: regras.Dados().ReservaPix, Boleto: regras.Dados().ReservaBoleto}
	alterado, erro := component.Fechamento.Alterar(contexto, codigo, func(atual *pedido.Pedido, prateleira pedido.Prateleira) error {
		agora := component.Agora()
		for _, pagamento := range pagamentos {
			if erro := atual.ReceberPagamento(pagamento, prateleira, prazos, agora); erro != nil {
				return erro
			}
		}
		if cancelarVencido && atual.Vencido(agora) {
			return atual.Cancelar(prateleira, "O prazo para pagar acabou", pedido.Loja, agora)
		}
		return nil
	})
	if erro != nil {
		return erro
	}
	// Pago ou cancelado, um Pix ou boleto que sobrou não pode mais receber dinheiro.
	if alterado.Dados().Situacao != pedido.AguardandoPagamento {
		for _, id := range alterado.Pendentes() {
			if erro := component.Provedor.Cancelar(contexto, id); erro != nil {
				return erro
			}
		}
	}
	return nil
}
