package pedido

import (
	"fmt"
	"testing"
	"time"
)

var prazos = Prazos{Pix: 30 * time.Minute, Boleto: 72 * time.Hour}

func tentativa(id string, forma Forma, situacao SituacaoPagamento) Pagamento {
	return Pagamento{ID: id, Forma: forma, Situacao: situacao, Valor: 79_60, CriadoEm: agora}
}

func reservado(t *testing.T, saldos map[string]int) (*Pedido, Prateleira) {
	t.Helper()
	novo, estoques := novoPedido(t), prateleira(t, saldos)
	if erro := novo.Reservar(estoques); erro != nil {
		t.Fatal(erro)
	}
	return novo, estoques
}

func receber(t *testing.T, atual *Pedido, estoques Prateleira, pagamentos ...Pagamento) {
	t.Helper()
	for _, pagamento := range pagamentos {
		if erro := atual.ReceberPagamento(pagamento, estoques, prazos, agora); erro != nil {
			t.Fatal(erro)
		}
	}
}

func TestPrazoPorFormaDePagar(t *testing.T) {
	for _, caso := range []struct {
		forma    Forma
		situacao SituacaoPagamento
		criado   time.Duration
		vence    time.Duration
	}{
		{Pix, Pendente, 0, 30 * time.Minute},
		{Pix, Pendente, 20 * time.Minute, 50 * time.Minute},
		{Boleto, Pendente, 0, 72 * time.Hour},
		{Cartao, Pendente, 0, 72 * time.Hour},
		{Cartao, Recusado, 20 * time.Minute, 30 * time.Minute},
	} {
		atual, estoques := reservado(t, map[string]int{"A": 1, "B": 2})
		pagamento := tentativa("1", caso.forma, caso.situacao)
		pagamento.CriadoEm = agora.Add(caso.criado)
		receber(t, atual, estoques, pagamento)
		prazo := agora.Add(caso.vence)
		if !atual.Dados().VenceEm.Equal(prazo) || atual.Vencido(prazo.Add(-time.Nanosecond)) || !atual.Vencido(prazo) {
			t.Errorf("%+v: vence em %s", caso, atual.Dados().VenceEm)
		}
		if !estoques[0].Dados().Reservas[0].VenceEm.Equal(prazo) {
			t.Error("a reserva da peça não acompanhou o prazo")
		}
	}
}

func TestPagamentoSoAvanca(t *testing.T) {
	atual, estoques := reservado(t, map[string]int{"A": 5, "B": 5})
	receber(t, atual, estoques, tentativa("1", Pix, Aprovado), tentativa("1", Pix, Pendente), tentativa("1", Pix, Recusado), tentativa("1", Pix, Aprovado))
	dados := atual.Dados()
	if dados.Situacao != Pago || len(dados.Pagamentos) != 1 || dados.Pagamentos[0].Situacao != Aprovado || len(dados.Historico) != 2 {
		t.Errorf("%+v", dados)
	}
	for _, item := range estoques {
		if len(item.Dados().Movimentacoes) != 1 || len(item.Dados().Reservas) != 0 {
			t.Errorf("%+v", item.Dados())
		}
	}
}

func TestDinheiroADevolver(t *testing.T) {
	menor := tentativa("1", Pix, Aprovado)
	menor.Valor--
	atual, estoques := reservado(t, map[string]int{"A": 1, "B": 2})
	receber(t, atual, estoques, menor)
	if atual.Dados().Situacao != AguardandoPagamento || atual.ADevolver() != 79_59 {
		t.Errorf("valor menor: %s, devolver %s", atual.Dados().Situacao, atual.ADevolver())
	}

	atual, estoques = reservado(t, map[string]int{"A": 1, "B": 2})
	receber(t, atual, estoques, tentativa("1", Pix, Aprovado))
	if atual.ADevolver() != 0 {
		t.Error("um pagamento só não sobra")
	}
	receber(t, atual, estoques, tentativa("2", Cartao, Aprovado))
	if atual.Dados().Situacao != Pago || atual.ADevolver() != 79_60 {
		t.Errorf("em dobro: %s", atual.ADevolver())
	}
	// Devolver o que veio em dobro não mexe no pedido. Devolver o outro, sim.
	receber(t, atual, estoques, tentativa("2", Cartao, PagamentoDevolvido))
	if atual.Dados().Situacao != Pago || atual.ADevolver() != 0 {
		t.Errorf("%s, devolver %s", atual.Dados().Situacao, atual.ADevolver())
	}
	receber(t, atual, estoques, tentativa("1", Pix, PagamentoDevolvido))
	if atual.Dados().Situacao != Reembolsado || atual.ADevolver() != 0 {
		t.Errorf("%s", atual.Dados().Situacao)
	}
}

func TestPagamentoDepoisDoCancelamento(t *testing.T) {
	atual, estoques := reservado(t, map[string]int{"A": 1, "B": 2})
	if erro := atual.Cancelar(estoques, "prazo", Loja, agora); erro != nil {
		t.Fatal(erro)
	}
	receber(t, atual, estoques, tentativa("1", Pix, Aprovado))
	if atual.Dados().Situacao != Pago || atual.ADevolver() != 0 {
		t.Errorf("ainda havia peça: %s", atual.Dados().Situacao)
	}

	// Outra cliente levou uma das peças nesse meio tempo.
	atual, estoques = reservado(t, map[string]int{"A": 1, "B": 2})
	if erro := atual.Cancelar(estoques, "prazo", Loja, agora); erro != nil {
		t.Fatal(erro)
	}
	if erro := estoques.achar("A").Reservar("outro", 1, agora); erro != nil {
		t.Fatal(erro)
	}
	receber(t, atual, estoques, tentativa("1", Pix, Aprovado))
	if atual.Dados().Situacao != Cancelado || atual.ADevolver() != 79_60 || estoques.achar("B").Disponivel() != 2 {
		t.Errorf("%s, devolver %s, sobra %d", atual.Dados().Situacao, atual.ADevolver(), estoques.achar("B").Disponivel())
	}
}

func TestPodePagar(t *testing.T) {
	atual, estoques := reservado(t, map[string]int{"A": 1, "B": 2})
	if !atual.PodePagar(agora) || atual.PodePagar(agora.Add(30*time.Minute)) {
		t.Error("só até o prazo")
	}
	for numero := range pagamentosPorPedido {
		if !atual.PodePagar(agora) || atual.ConferirSePodePagar(agora) != nil {
			t.Fatalf("a tentativa %d deveria valer", numero+1)
		}
		receber(t, atual, estoques, tentativa(fmt.Sprint(numero), Cartao, Recusado))
	}
	if atual.PodePagar(agora) || atual.ConferirSePodePagar(agora) == nil {
		t.Error("passou do limite de tentativas")
	}
}

func TestPagamentoInvalido(t *testing.T) {
	atual, estoques := reservado(t, map[string]int{"A": 1, "B": 2})
	semValor := tentativa("1", Pix, Aprovado)
	semValor.Valor = 0
	for _, errado := range []Pagamento{semValor, tentativa("", Pix, Aprovado), tentativa("1", "cheque", Aprovado), tentativa("1", Pix, "talvez")} {
		if atual.ReceberPagamento(errado, estoques, prazos, agora) == nil {
			t.Errorf("aceitou %+v", errado)
		}
	}
}
