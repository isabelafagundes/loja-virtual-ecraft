package service

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"slices"
	"sync"
	"time"

	"ecraft/backend/application/service"
	"ecraft/backend/domain/pedido"
)

type pagamentoSimulado struct {
	codigo string
	pedido.Pagamento
}

// PagamentoMockService imita o Mercado Pago na memória. Ao reiniciar a loja, ele esquece tudo.
type PagamentoMockService struct {
	Agora func() time.Time
	// ForaDoAr imita o provedor sem responder. Só para testes.
	ForaDoAr bool
	// Recusar imita um pagamento que o provedor não aceita devolver. SemResposta devolve, mas a resposta se perde.
	Recusar, SemResposta bool

	trava      sync.Mutex
	segredo    []byte
	cobrancas  map[string]service.Cobranca
	pagamentos []*pagamentoSimulado
	devolucoes map[string]bool
}

func NovoPagamentoMockService(agora func() time.Time) *PagamentoMockService {
	return &PagamentoMockService{Agora: agora, segredo: []byte(rand.Text()), cobrancas: map[string]service.Cobranca{}, devolucoes: map[string]bool{}}
}

var errForaDoAr = errors.New("o pagamento simulado está fora do ar")

func (mock *PagamentoMockService) entrar() (func(), error) {
	mock.trava.Lock()
	if mock.ForaDoAr {
		mock.trava.Unlock()
		return nil, errForaDoAr
	}
	return mock.trava.Unlock, nil
}

func (mock *PagamentoMockService) Iniciar(_ context.Context, cobranca service.Cobranca) (string, error) {
	sair, erro := mock.entrar()
	if erro != nil {
		return "", erro
	}
	defer sair()
	mock.cobrancas[cobranca.Codigo] = cobranca
	return "/pagamento-simulado/" + cobranca.Codigo, nil
}

func (mock *PagamentoMockService) Obter(_ context.Context, id string) (string, pedido.Pagamento, error) {
	sair, erro := mock.entrar()
	if erro != nil {
		return "", pedido.Pagamento{}, erro
	}
	defer sair()
	for _, guardado := range mock.pagamentos {
		if guardado.ID == id {
			return guardado.codigo, guardado.Pagamento, nil
		}
	}
	return "", pedido.Pagamento{}, service.NovoPagamentoNaoEncontrado()
}

func (mock *PagamentoMockService) BuscarDoPedido(_ context.Context, codigo string) ([]pedido.Pagamento, error) {
	sair, erro := mock.entrar()
	if erro != nil {
		return nil, erro
	}
	defer sair()
	var achados []pedido.Pagamento
	for _, guardado := range mock.pagamentos {
		if guardado.codigo == codigo {
			achados = append(achados, guardado.Pagamento)
		}
	}
	return achados, nil
}

func (mock *PagamentoMockService) Cancelar(_ context.Context, id string) error {
	sair, erro := mock.entrar()
	if erro != nil {
		return erro
	}
	defer sair()
	for _, guardado := range mock.pagamentos {
		if guardado.ID == id && guardado.Situacao == pedido.Pendente {
			guardado.Situacao = pedido.PagamentoCancelado
		}
	}
	return nil
}

func (mock *PagamentoMockService) Devolver(_ context.Context, devolucao service.Devolucao) (pedido.Pagamento, error) {
	sair, erro := mock.entrar()
	if erro != nil {
		return pedido.Pagamento{}, erro
	}
	defer sair()
	var achado *pagamentoSimulado
	for _, guardado := range mock.pagamentos {
		if guardado.ID == devolucao.Pagamento.ID {
			achado = guardado
		}
	}
	if achado == nil {
		// A loja foi reiniciada depois do pagamento.
		achado = &pagamentoSimulado{devolucao.Codigo, devolucao.Pagamento}
		mock.pagamentos = append(mock.pagamentos, achado)
	}
	if !mock.devolucoes[devolucao.Chave] {
		if mock.Recusar || achado.Situacao != pedido.Aprovado || achado.Devolvido+devolucao.Valor > achado.Valor {
			return pedido.Pagamento{}, service.NovaDevolucaoRecusada("O pagamento simulado recusou esta devolução.")
		}
		mock.devolucoes[devolucao.Chave] = true
		if achado.Devolvido += devolucao.Valor; achado.Devolvido == achado.Valor {
			achado.Situacao = pedido.PagamentoDevolvido
		}
	}
	if mock.SemResposta {
		return pedido.Pagamento{}, errors.New("a resposta do pagamento simulado se perdeu")
	}
	return achado.Pagamento, nil
}

func (mock *PagamentoMockService) Pagar(_ context.Context, codigo string, forma pedido.Forma, recusar bool) ([]byte, string, error) {
	sair, erro := mock.entrar()
	if erro != nil {
		return nil, "", erro
	}
	defer sair()
	cobranca, existe := mock.cobrancas[codigo]
	if !existe {
		return nil, "", service.NovoPagamentoNaoEncontrado()
	}
	if !slices.Contains(cobranca.Formas, forma) {
		return nil, "", service.NovaFormaDesligada()
	}
	situacao := pedido.Aprovado
	switch {
	case recusar:
		situacao = pedido.Recusado
	case forma == pedido.Pix || forma == pedido.Boleto:
		situacao = pedido.Pendente
	}
	novo := &pagamentoSimulado{codigo, pedido.Pagamento{ID: "simulado-" + rand.Text(), Forma: forma, Situacao: situacao, Valor: cobranca.Total, CriadoEm: mock.Agora()}}
	mock.pagamentos = append(mock.pagamentos, novo)
	return mock.avisar(novo.ID)
}

func (mock *PagamentoMockService) ConfirmarPendente(_ context.Context, codigo string) ([]byte, string, error) {
	sair, erro := mock.entrar()
	if erro != nil {
		return nil, "", erro
	}
	defer sair()
	for _, guardado := range mock.pagamentos {
		if guardado.codigo == codigo && guardado.Situacao == pedido.Pendente {
			guardado.Situacao = pedido.Aprovado
			return mock.avisar(guardado.ID)
		}
	}
	return nil, "", service.NovoPagamentoNaoEncontrado()
}

func (mock *PagamentoMockService) avisar(pagamento string) ([]byte, string, error) {
	corpo, erro := json.Marshal(service.Aviso{ID: rand.Text(), Pagamento: pagamento})
	return corpo, hex.EncodeToString(mock.assinar(corpo)), erro
}

func (mock *PagamentoMockService) assinar(corpo []byte) []byte {
	conta := hmac.New(sha256.New, mock.segredo)
	conta.Write(corpo)
	return conta.Sum(nil)
}

func (mock *PagamentoMockService) LerAviso(corpo []byte, assinatura string) (service.Aviso, error) {
	recebida, erro := hex.DecodeString(assinatura)
	var aviso service.Aviso
	if erro != nil || !hmac.Equal(recebida, mock.assinar(corpo)) || json.Unmarshal(corpo, &aviso) != nil || aviso.ID == "" {
		return service.Aviso{}, service.NovoAvisoFalso()
	}
	return aviso, nil
}
