package domain

import (
	"fmt"
	"strings"
)

// Dinheiro é sempre em centavos, para a conta nunca perder um centavo.
type Dinheiro int64

func (valor Dinheiro) Vezes(quantidade int) Dinheiro { return valor * Dinheiro(quantidade) }

// Dividir reparte sem perder centavos. A sobra vai para as primeiras partes.
func (valor Dinheiro) Dividir(partes int) []Dinheiro {
	if partes < 1 || valor < 0 {
		return nil
	}
	base, sobra := valor/Dinheiro(partes), int(valor%Dinheiro(partes))
	resultado := make([]Dinheiro, partes)
	for posicao := range resultado {
		resultado[posicao] = base
		if posicao < sobra {
			resultado[posicao]++
		}
	}
	return resultado
}

func (valor Dinheiro) String() string {
	sinal := ""
	if valor < 0 {
		sinal, valor = "-", -valor
	}
	reais := fmt.Sprint(int64(valor / 100))
	var grupos []string
	for len(reais) > 3 {
		grupos = append([]string{reais[len(reais)-3:]}, grupos...)
		reais = reais[:len(reais)-3]
	}
	return fmt.Sprintf("%sR$ %s,%02d", sinal, strings.Join(append([]string{reais}, grupos...), "."), int64(valor%100))
}

// Decimal é o formato que os outros sistemas leem: "1234.90".
func (valor Dinheiro) Decimal() string {
	sinal := ""
	if valor < 0 {
		sinal, valor = "-", -valor
	}
	return fmt.Sprintf("%s%d.%02d", sinal, int64(valor/100), int64(valor%100))
}
