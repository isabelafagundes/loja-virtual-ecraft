package pedido

import (
	"strconv"
	"strings"

	"ecraft/backend/domain"
)

// Filtro é o que a família procura na lista. Campos vazios não filtram.
type Filtro struct {
	domain.ObjetoDeValor `json:"-"`
	Situacao             Situacao
	// ComDinheiroADevolver traz só o que entrou sem um pedido para entregar.
	ComDinheiroADevolver bool
	Numero               int
	// Documento é um CPF ou telefone, só com os números.
	Documento string
	// Texto é parte do nome ou do e-mail.
	Texto string
	// AntesDe é o número do último pedido da página anterior.
	AntesDe int
	Limite  int
}

const aDevolver = "a-devolver"

// CriarFiltro entende o que a pessoa digitou: um número curto é o pedido, um longo é CPF ou telefone.
func CriarFiltro(situacao, texto string, antesDe, limite int) Filtro {
	filtro := Filtro{Situacao: Situacao(situacao), AntesDe: max(0, antesDe), Limite: limite}
	if situacao == aDevolver {
		filtro.Situacao, filtro.ComDinheiroADevolver = "", true
	}
	texto = juntarEspacos(strings.TrimPrefix(strings.TrimSpace(texto), "#"))
	numeros := naoNumeros.ReplaceAllString(texto, "")
	switch {
	case numeros != "" && strings.Trim(texto, "0123456789.-() /") == "" && len(numeros) >= 10:
		filtro.Documento = numeros
	case numeros != "" && numeros == texto:
		filtro.Numero, _ = strconv.Atoi(numeros)
	default:
		filtro.Texto = texto
	}
	return filtro
}
