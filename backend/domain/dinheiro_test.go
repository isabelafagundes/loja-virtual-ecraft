package domain

import (
	"slices"
	"testing"
)

func TestDividirNaoPerdeCentavos(t *testing.T) {
	casos := []struct {
		valor    Dinheiro
		partes   int
		esperado []Dinheiro
	}{
		{12990, 3, []Dinheiro{4330, 4330, 4330}},
		{10000, 3, []Dinheiro{3334, 3333, 3333}},
		{10001, 3, []Dinheiro{3334, 3334, 3333}},
		{1, 2, []Dinheiro{1, 0}},
		{100, 0, nil},
	}
	for _, caso := range casos {
		if obtido := caso.valor.Dividir(caso.partes); !slices.Equal(obtido, caso.esperado) {
			t.Errorf("%v em %d: %v", caso.valor, caso.partes, obtido)
		}
	}
}

func TestDinheiroPorExtenso(t *testing.T) {
	for valor, esperado := range map[Dinheiro]string{0: "R$ 0,00", 5: "R$ 0,05", 2490: "R$ 24,90", 100000: "R$ 1.000,00", 123456789: "R$ 1.234.567,89", -150: "-R$ 1,50"} {
		if obtido := valor.String(); obtido != esperado {
			t.Errorf("obtido %q, esperado %q", obtido, esperado)
		}
	}
}

func TestDecimal(t *testing.T) {
	for valor, esperado := range map[Dinheiro]string{0: "0.00", 5: "0.05", 1234_90: "1234.90", -7_50: "-7.50"} {
		if valor.Decimal() != esperado {
			t.Errorf("%d: %s", valor, valor.Decimal())
		}
	}
}
