// Package cliente cuida da conta: quem é, como entra e por quanto tempo fica.
package cliente

import (
	"slices"
	"strings"
	"time"

	"ecraft/backend/domain"
	"ecraft/backend/domain/pedido"
)

type Dados struct {
	ID string
	// Email fica sempre em minúsculas e já confirmado: ela recebeu o link ou entrou pelo Google.
	Email     string
	Nome      string
	Telefone  string
	Enderecos []Endereco
	// Favoritos são IDs de produto, do mais antigo para o mais novo.
	Favoritos []string
	CriadoEm  time.Time
}

type Cliente struct {
	domain.Agregado
	dados Dados
}

// CriarCliente aceita ficar sem nome: pelo link do e-mail, só o endereço é conhecido.
func CriarCliente(dados Dados) (*Cliente, error) {
	email, erro := CriarEmail(dados.Email)
	if erro != nil {
		return nil, erro
	}
	dados.Email = email
	if nome, erro := pedido.CriarNome(dados.Nome); erro == nil {
		dados.Nome = nome
	} else {
		dados.Nome = ""
	}
	return CarregarCliente(dados), nil
}

func CarregarCliente(dados Dados) *Cliente { return &Cliente{dados: copiar(dados)} }

func (cliente *Cliente) Dados() Dados { return copiar(cliente.dados) }

func copiar(dados Dados) Dados {
	dados.Enderecos, dados.Favoritos = slices.Clone(dados.Enderecos), slices.Clone(dados.Favoritos)
	return dados
}

// CriarEmail deixa o e-mail do jeito que identifica a conta.
func CriarEmail(texto string) (string, error) {
	email, erro := pedido.CriarEmail(texto)
	return strings.ToLower(email), erro
}

// PrecisaEntrar é a resposta para quem pede algo da conta sem ter entrado.
type PrecisaEntrar struct{ domain.FalhaDominio }

func NovoPrecisaEntrar() error {
	return PrecisaEntrar{domain.NovaFalhaDominio(domain.NaoEntrou, "PRECISA_ENTRAR", "Entre na sua conta para continuar.")}
}

type MuitasTentativas struct{ domain.FalhaDominio }

func NovoMuitasTentativas(mensagem string) error {
	return MuitasTentativas{domain.NovaFalhaDominio(domain.MuitasTentativas, "MUITAS_TENTATIVAS", mensagem)}
}
