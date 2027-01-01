package component

import (
	"context"
	"errors"
	"fmt"
	"time"

	"ecraft/backend/application/service"
	"ecraft/backend/application/usecase"
	"ecraft/backend/domain"
	"ecraft/backend/domain/configuracao"
	"ecraft/backend/domain/pedido"
)

type PagamentoComponent struct {
	Configuracao *usecase.ConfiguracaoUseCase
	Pedidos      *usecase.PedidoUseCase
	Fechamento   service.FechamentoPedidoService
	Provedor     service.PagamentoService
	Avisos       service.AvisoService
	Notificacoes service.NotificacaoService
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
	regras, erro := component.Configuracao.Obter(contexto)
	if erro != nil {
		return "", erro
	}
	dados := achado.Dados()
	endereco, erro := component.Provedor.Iniciar(contexto, service.Cobranca{Codigo: codigo, Numero: dados.Numero, Total: achado.Total(), ParcelasMaximas: dados.ParcelasMaximas, Formas: formasDe(regras)})
	if erro != nil {
		return "", errors.Join(PagamentoIndisponivel{domain.NovaFalhaDominio(domain.Indisponivel, "PAGAMENTO_INDISPONIVEL", "A página de pagamento não abriu. Seus produtos estão guardados. Tente de novo em instantes.")}, erro)
	}
	return endereco, nil
}

// ReceberAviso é o único caminho para um pedido virar pago, junto com a conferência periódica.
// O aviso diz só qual pagamento mudou: a situação é perguntada ao provedor.
func (component *PagamentoComponent) ReceberAviso(contexto context.Context, corpo []byte, assinatura string) error {
	agora := component.Agora()
	aviso, erro := component.Provedor.LerAviso(corpo, assinatura)
	if erro != nil {
		falso := service.Notificacao{ID: "sem-assinatura-" + agora.UTC().Format("2006-01-02T15"), Resultado: service.AvisoRecusado, Detalhe: erro.Error(), Vezes: 1, PrimeiraEm: agora, UltimaEm: agora}
		return errors.Join(erro, component.Notificacoes.Registrar(contexto, falso))
	}
	notificacao := service.Notificacao{ID: aviso.ID, Pagamento: aviso.Pagamento, Resultado: service.AvisoTratado, Vezes: 1, PrimeiraEm: agora, UltimaEm: agora}
	if notificacao.Pedido, erro = component.tratar(contexto, aviso); erro != nil {
		notificacao.Resultado, notificacao.Detalhe = service.AvisoFalhou, "A loja não conseguiu tratar. Ela confere os pagamentos de novo a cada minuto."
		if conhecido, ok := errors.AsType[domain.ErroDominio](erro); ok {
			notificacao.Detalhe = conhecido.Error()
		}
	}
	return errors.Join(erro, component.Notificacoes.Registrar(contexto, notificacao))
}

// tratar devolve o número do pedido, ou zero se o aviso já tinha sido tratado.
func (component *PagamentoComponent) tratar(contexto context.Context, aviso service.Aviso) (int, error) {
	if tratado, erro := component.Avisos.JaTratado(contexto, aviso.ID); erro != nil || tratado {
		return 0, erro
	}
	codigo, pagamento, erro := component.Provedor.Obter(contexto, aviso.Pagamento)
	if erro != nil {
		return 0, erro
	}
	numero, erro := component.atualizar(contexto, codigo, []pedido.Pagamento{pagamento}, false)
	if erro != nil {
		return numero, erro
	}
	// Só no fim: se algo falhar antes, o provedor manda de novo e a loja trata.
	return numero, component.Avisos.Anotar(contexto, aviso.ID, component.Agora())
}

const notificacoesFicam = 90 * 24 * time.Hour

func (component *PagamentoComponent) Limpar(contexto context.Context) error {
	return component.Notificacoes.ApagarAntesDe(contexto, component.Agora().Add(-notificacoesFicam))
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
			_, erro = component.atualizar(contexto, codigo, pagamentos, true)
		}
		if erro != nil {
			falhas = append(falhas, fmt.Errorf("pedido %d: %w", atual.Dados().Numero, erro))
		}
	}
	devolvendo, erro := component.Pedidos.ObterDevolvendo(contexto)
	if erro != nil {
		falhas = append(falhas, erro)
	}
	for _, atual := range devolvendo {
		for _, reembolso := range atual.ReembolsosAndando() {
			if _, erro := component.devolver(contexto, atual, reembolso); erro != nil {
				falhas = append(falhas, fmt.Errorf("devolução do pedido %d: %w", atual.Dados().Numero, erro))
			}
		}
	}
	return errors.Join(falhas...)
}

// Reembolsar anota a devolução antes de pedir ao provedor. Se ele não responder, ela fica
// em andamento, e Conferir tenta de novo com a mesma chave.
func (component *PagamentoComponent) Reembolsar(contexto context.Context, codigo string, novo pedido.Reembolso, restanteVisto domain.Dinheiro) (*pedido.Pedido, error) {
	anotado, erro := component.Fechamento.Alterar(contexto, codigo, func(atual *pedido.Pedido, _ pedido.Prateleira) error {
		return atual.PedirReembolso(novo, restanteVisto, component.Agora())
	})
	if erro != nil {
		return nil, erro
	}
	for _, reembolso := range anotado.ReembolsosAndando() {
		if reembolso.ID != novo.ID {
			continue
		}
		if feito, erro := component.devolver(contexto, anotado, reembolso); erro == nil {
			return feito, nil
		}
	}
	return anotado, nil
}

func (component *PagamentoComponent) devolver(contexto context.Context, dono *pedido.Pedido, reembolso pedido.Reembolso) (*pedido.Pedido, error) {
	dados := dono.Dados()
	devolucao := service.Devolucao{Chave: fmt.Sprintf("pedido-%d-%s", dados.Numero, reembolso.ID), Codigo: dados.Codigo, Valor: reembolso.Valor}
	for _, pagamento := range dados.Pagamentos {
		if pagamento.ID == reembolso.Pagamento {
			devolucao.Pagamento = pagamento
		}
	}
	resposta, falha := component.Provedor.Devolver(contexto, devolucao)
	var recusada service.DevolucaoRecusada
	if falha != nil && !errors.As(falha, &recusada) {
		return nil, falha
	}
	return component.Fechamento.Alterar(contexto, dados.Codigo, func(atual *pedido.Pedido, prateleira pedido.Prateleira) error {
		if falha != nil {
			atual.RecusarReembolso(reembolso.ID, recusada.Error())
			return nil
		}
		return atual.ConfirmarReembolso(reembolso.ID, resposta, prateleira, component.Agora())
	})
}

func (component *PagamentoComponent) atualizar(contexto context.Context, codigo string, pagamentos []pedido.Pagamento, cancelarVencido bool) (int, error) {
	regras, erro := component.Configuracao.Obter(contexto)
	if erro != nil {
		return 0, erro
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
		return 0, erro
	}
	// Pago ou cancelado, um Pix ou boleto que sobrou não pode mais receber dinheiro.
	if alterado.Dados().Situacao != pedido.AguardandoPagamento {
		for _, id := range alterado.Pendentes() {
			if erro := component.Provedor.Cancelar(contexto, id); erro != nil {
				return alterado.Dados().Numero, erro
			}
		}
	}
	return alterado.Dados().Numero, nil
}

func formasDe(regras *configuracao.Configuracao) []pedido.Forma {
	formas := []pedido.Forma{}
	for _, forma := range regras.Dados().Formas {
		formas = append(formas, pedido.Forma(forma))
	}
	return formas
}
