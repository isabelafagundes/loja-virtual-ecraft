package estoque

import (
	"errors"
	"strings"
	"testing"
	"time"
)

var agora = time.Date(2026, 12, 26, 12, 0, 0, 0, time.UTC)

func comSaldo(t *testing.T, saldo int) *Estoque {
	t.Helper()
	estoque, erro := CriarEstoque("ST-001")
	if erro != nil {
		t.Fatal(erro)
	}
	if erro := estoque.Ajustar(saldo, "Contagem", "Ana", agora); erro != nil {
		t.Fatal(erro)
	}
	return estoque
}

func reservar(t *testing.T, estoque *Estoque, pedido string, quantidade int) {
	t.Helper()
	if erro := estoque.Reservar(pedido, quantidade, agora.Add(30*time.Minute)); erro != nil {
		t.Fatal(erro)
	}
}

func TestUltimaPecaSoVaiParaUmPedido(t *testing.T) {
	estoque := comSaldo(t, 1)
	reservar(t, estoque, "A", 1)
	var falta EstoqueInsuficiente
	if erro := estoque.Reservar("B", 1, agora); !errors.As(erro, &falta) || erro.Error() != "Esta opção acabou de esgotar." {
		t.Errorf("erro: %v", erro)
	}
	reservar(t, estoque, "A", 1) // repetir o mesmo pedido não ocupa outra peça
	if estoque.Disponivel() != 0 || len(estoque.Dados().Reservas) != 1 {
		t.Errorf("dados: %+v", estoque.Dados())
	}
}

func TestReservaMaiorQueODisponivelDizQuantoTem(t *testing.T) {
	estoque := comSaldo(t, 5)
	reservar(t, estoque, "A", 3)
	if erro := estoque.Reservar("B", 3, agora); erro == nil || erro.Error() != "Só temos mais 2 em estoque." {
		t.Errorf("erro: %v", erro)
	}
}

func TestReservaInvalida(t *testing.T) {
	estoque := comSaldo(t, 5)
	for _, quantidade := range []int{0, -1} {
		if estoque.Reservar("A", quantidade, agora) == nil {
			t.Errorf("aceitou reservar %d", quantidade)
		}
	}
	if estoque.Reservar("", 1, agora) == nil {
		t.Error("aceitou reserva sem pedido")
	}
}

func TestLiberarDevolveUmaVezSo(t *testing.T) {
	estoque := comSaldo(t, 2)
	reservar(t, estoque, "A", 2)
	estoque.Liberar("A")
	estoque.Liberar("A")
	if estoque.Disponivel() != 2 {
		t.Errorf("disponível: %d", estoque.Disponivel())
	}
}

func TestVenderBaixaOSaldoUmaVezSo(t *testing.T) {
	estoque := comSaldo(t, 5)
	reservar(t, estoque, "A", 2)
	if erro := estoque.Vender("A", agora); erro != nil {
		t.Fatal(erro)
	}
	var semReserva ReservaNaoEncontrada
	if erro := estoque.Vender("A", agora); !errors.As(erro, &semReserva) {
		t.Errorf("vendeu duas vezes: %v", erro)
	}
	dados := estoque.Dados()
	if dados.Saldo != 3 || estoque.Disponivel() != 3 || len(dados.Movimentacoes) != 2 {
		t.Errorf("dados: %+v", dados)
	}
}

func TestProrrogar(t *testing.T) {
	estoque := comSaldo(t, 1)
	reservar(t, estoque, "A", 1)
	novo := agora.AddDate(0, 0, 3)
	if erro := estoque.Prorrogar("A", novo); erro != nil || !estoque.Dados().Reservas[0].VenceEm.Equal(novo) {
		t.Errorf("erro %v, reservas %+v", erro, estoque.Dados().Reservas)
	}
	if estoque.Prorrogar("B", novo) == nil {
		t.Error("prorrogou reserva que não existe")
	}
}

func TestAjustar(t *testing.T) {
	estoque := comSaldo(t, 5)
	reservar(t, estoque, "A", 2)
	for nome, erro := range map[string]error{
		"abaixo do reservado": estoque.Ajustar(1, "Contagem", "Ana", agora),
		"negativo":            estoque.Ajustar(-1, "Contagem", "Ana", agora),
		"sem motivo":          estoque.Ajustar(9, " ", "Ana", agora),
		"sem responsável":     estoque.Ajustar(9, "Contagem", "", agora),
	} {
		if erro == nil {
			t.Errorf("aceitou ajuste %s", nome)
		}
	}
	if erro := estoque.Ajustar(5, "Contagem", "Ana", agora); erro != nil || len(estoque.Dados().Movimentacoes) != 1 {
		t.Error("ajuste sem mudança criou histórico")
	}
	if erro := estoque.Ajustar(2, "Peça danificada", "Ana", agora); erro != nil {
		t.Fatal(erro)
	}
	ultima := estoque.Dados().Movimentacoes[1]
	if estoque.Disponivel() != 0 || ultima.SaldoAnterior != 5 || ultima.SaldoNovo != 2 || ultima.Responsavel != "Ana" {
		t.Errorf("movimentação: %+v", ultima)
	}
}

func TestRecontar(t *testing.T) {
	quando := time.Date(2026, 12, 31, 12, 0, 0, 0, time.UTC)
	item := CarregarEstoque(Dados{SKU: "ST-1", Saldo: 5, Reservas: []Reserva{{Pedido: "P1", Quantidade: 3}}})
	if erro := item.Recontar(6, 9, "Contagem", "Ana", quando); !errors.As(erro, new(EstoqueMudou)) || !strings.Contains(erro.Error(), "agora são 5") {
		t.Errorf("saldo antigo: %v", erro)
	}
	for _, saldo := range []int{2, 0, -1, saldoMaximo + 1} {
		if erro := item.Recontar(5, saldo, "Contagem", "Ana", quando); erro == nil {
			t.Errorf("aceitou %d com 3 reservados", saldo)
		}
	}
	if dados := item.Dados(); dados.Saldo != 5 || len(dados.Movimentacoes) != 0 {
		t.Errorf("%+v", dados)
	}
	if erro := item.Recontar(5, 3, "Contagem", "Ana", quando); erro != nil || item.Disponivel() != 0 {
		t.Errorf("%v, %d", erro, item.Disponivel())
	}
}
