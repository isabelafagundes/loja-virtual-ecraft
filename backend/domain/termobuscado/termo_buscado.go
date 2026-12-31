// Package termobuscado conta o que as clientes procuram, para a lista dos mais buscados.
package termobuscado

import (
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"ecraft/backend/domain"
)

const (
	letrasMinimas = 3
	letrasMaximas = 60
)

type (
	TermoInvalido      struct{ domain.FalhaDominio }
	TermoNaoEncontrado struct{ domain.FalhaDominio }
)

func NovoTermoNaoEncontrado() TermoNaoEncontrado {
	return TermoNaoEncontrado{domain.NovaFalhaDominio(domain.NaoEncontrado, "TERMO_NAO_ENCONTRADO", "Não achamos esse termo.")}
}

type Dados struct {
	Texto string `json:"texto"`
	Vezes int    `json:"vezes"`
	// Oculto pelo painel: continua contando, mas não aparece para as clientes.
	Oculto   bool      `json:"oculto"`
	UltimaEm time.Time `json:"ultimaEm"`
}

type TermoBuscado struct {
	domain.Agregado
	dados Dados
}

// CriarTermoBuscado limpa o texto: "  Flores   do CAMPO " vira "flores do campo".
func CriarTermoBuscado(texto string, agora time.Time) (*TermoBuscado, error) {
	texto = strings.ToLower(strings.Join(strings.Fields(texto), " "))
	letras := utf8.RuneCountInString(texto)
	if letras < letrasMinimas || letras > letrasMaximas || !strings.ContainsFunc(texto, unicode.IsLetter) || strings.ContainsFunc(texto, unicode.IsControl) {
		return nil, TermoInvalido{domain.NovaFalhaDominio(domain.DadoInvalido, "TERMO_INVALIDO", "Esta busca não entra na lista dos mais buscados.")}
	}
	return CarregarTermoBuscado(Dados{Texto: texto, Vezes: 1, UltimaEm: agora.UTC()}), nil
}

func CarregarTermoBuscado(dados Dados) *TermoBuscado { return &TermoBuscado{dados: dados} }

func (termo *TermoBuscado) Dados() Dados { return termo.dados }
