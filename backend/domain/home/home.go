// Package home guarda o que a família escolhe para as vitrines da página inicial.
package home

import (
	"slices"

	"ecraft/backend/domain"
)

// A página inicial mostra 4 produtos em cada vitrine.
const fixadosMaximos = 4

type HomeInvalida struct{ domain.FalhaDominio }

func invalida(mensagem string) error {
	return HomeInvalida{domain.NovaFalhaDominio(domain.DadoInvalido, "HOME_INVALIDA", mensagem)}
}

type Dados struct {
	// IDs dos produtos fixados, na ordem em que aparecem.
	Novidades    []string `json:"novidades"`
	MaisVendidos []string `json:"maisVendidos"`
	// ComoComprar liga o bloco com os 3 passos.
	ComoComprar bool `json:"comoComprar"`
}

type Home struct {
	domain.Agregado
	dados Dados
}

// Padrao vale enquanto nada foi escolhido: tudo automático.
func Padrao() *Home { return CarregarHome(Dados{ComoComprar: true}) }

func CriarHome(dados Dados) (*Home, error) {
	for _, fixados := range [][]string{dados.Novidades, dados.MaisVendidos} {
		if len(fixados) > fixadosMaximos {
			return nil, invalida("Cada vitrine pode ter até 4 produtos escolhidos.")
		}
		vistos := map[string]bool{"": true}
		for _, id := range fixados {
			if vistos[id] {
				return nil, invalida("Há um produto vazio ou repetido na vitrine.")
			}
			vistos[id] = true
		}
	}
	return CarregarHome(dados), nil
}

func CarregarHome(dados Dados) *Home { return &Home{dados: copiar(dados)} }

func (home *Home) Dados() Dados { return copiar(home.dados) }

func copiar(dados Dados) Dados {
	dados.Novidades, dados.MaisVendidos = slices.Clone(dados.Novidades), slices.Clone(dados.MaisVendidos)
	return dados
}
