// Package departamento organiza o menu da loja.
package departamento

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"ecraft/backend/domain"
)

type (
	DepartamentoInvalido      struct{ domain.FalhaDominio }
	DepartamentoNaoEncontrado struct{ domain.FalhaDominio }
	DepartamentoEmUso         struct{ domain.FalhaDominio }
)

func NovoDepartamentoNaoEncontrado() DepartamentoNaoEncontrado {
	return DepartamentoNaoEncontrado{domain.NovaFalhaDominio(domain.NaoEncontrado, "DEPARTAMENTO_NAO_ENCONTRADO", "Não achamos esse departamento.")}
}

func NovoDepartamentoEmUso(nome string, produtos int) error {
	texto := fmt.Sprintf("%d produtos estão em %s. Mude o departamento deles antes.", produtos, nome)
	if produtos == 1 {
		texto = fmt.Sprintf("1 produto está em %s. Mude o departamento dele antes.", nome)
	}
	return DepartamentoEmUso{domain.NovaFalhaDominio(domain.Conflito, "DEPARTAMENTO_EM_USO", texto)}
}

func invalido(mensagem string) error {
	return DepartamentoInvalido{domain.NovaFalhaDominio(domain.DadoInvalido, "DEPARTAMENTO_INVALIDO", mensagem)}
}

type Dados struct {
	ID               string            `json:"id"`
	Nome             string            `json:"nome"`
	Frase            string            `json:"frase"`
	Foto             string            `json:"foto"`
	Ordem            int               `json:"ordem"`
	Subdepartamentos []Subdepartamento `json:"subdepartamentos"`
}

type Subdepartamento struct {
	domain.Entidade `json:"-"`
	ID              string `json:"id"`
	Nome            string `json:"nome"`
}

type Departamento struct {
	domain.Agregado
	dados Dados
}

// O ID aparece no endereço da página. "saldao" é uma seção, não um departamento.
var formatoID = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

const idReservado = "saldao"

func CriarDepartamento(dados Dados) (*Departamento, error) {
	dados.Nome = strings.TrimSpace(dados.Nome)
	if !formatoID.MatchString(dados.ID) || dados.ID == idReservado {
		return nil, invalido("Este endereço de departamento não pode ser usado.")
	}
	if dados.Nome == "" {
		return nil, invalido("Informe o nome do departamento.")
	}
	if longo(dados.ID, 60) || longo(dados.Nome, 60) || longo(dados.Frase, 200) || longo(dados.Foto, 255) ||
		slices.ContainsFunc(dados.Subdepartamentos, func(sub Subdepartamento) bool { return longo(sub.ID, 60) || longo(sub.Nome, 60) }) {
		return nil, invalido("Há um texto longo demais. Os nomes podem ter até 60 letras, e a frase, até 200.")
	}
	vistos := map[string]bool{}
	for _, sub := range dados.Subdepartamentos {
		if !formatoID.MatchString(sub.ID) || strings.TrimSpace(sub.Nome) == "" {
			return nil, invalido("Todo subdepartamento precisa de nome e endereço.")
		}
		if vistos[sub.ID] {
			return nil, invalido("O subdepartamento " + sub.Nome + " está repetido.")
		}
		vistos[sub.ID] = true
	}
	return CarregarDepartamento(dados), nil
}

func longo(texto string, limite int) bool { return utf8.RuneCountInString(texto) > limite }

func CarregarDepartamento(dados Dados) *Departamento {
	dados.Subdepartamentos = slices.Clone(dados.Subdepartamentos)
	return &Departamento{dados: dados}
}

func (departamento *Departamento) Dados() Dados {
	dados := departamento.dados
	dados.Subdepartamentos = slices.Clone(dados.Subdepartamentos)
	return dados
}
