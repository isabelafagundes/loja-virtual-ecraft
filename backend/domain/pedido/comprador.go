package pedido

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"ecraft/backend/domain"
	"ecraft/backend/domain/frete"
)

// Comprador guarda CPF e telefone só com os números.
type Comprador struct {
	domain.ObjetoDeValor `json:"-"`
	Nome                 string `json:"nome"`
	Email                string `json:"email"`
	CPF                  string `json:"cpf"`
	Telefone             string `json:"telefone"`
}

type Endereco struct {
	domain.ObjetoDeValor `json:"-"`
	CEP                  string `json:"cep"`
	Rua                  string `json:"rua"`
	Numero               string `json:"numero"`
	Complemento          string `json:"complemento"`
	Bairro               string `json:"bairro"`
	Cidade               string `json:"cidade"`
	Estado               string `json:"estado"`
}

var (
	// Simples de propósito: só pega erro de digitação. Quem confirma é a mensagem que chega.
	formatoEmail = regexp.MustCompile(`^[^\s@<>"',;:\\()\[\]]+@[^\s@<>"',;:\\()\[\]]+\.[^\s@<>"',;:\\()\[\]]{2,}$`)
	naoNumeros   = regexp.MustCompile(`\D`)
	siglas       = strings.Fields("AC AL AP AM BA CE DF ES GO MA MT MS MG PA PB PR PE PI RJ RN RS RO RR SC SP SE TO")
)

// CriarNome pede nome e sobrenome.
func CriarNome(texto string) (string, error) {
	nome := juntarEspacos(texto)
	if !strings.Contains(nome, " ") {
		return nome, domain.NovoDadoErrado("nome", "Escreva seu nome e sobrenome.")
	}
	if utf8.RuneCountInString(nome) > 120 {
		return nome, domain.NovoDadoErrado("nome", "O nome pode ter até 120 letras.")
	}
	return nome, nil
}

func CriarEmail(texto string) (string, error) {
	email := strings.TrimSpace(texto)
	if len(email) > 254 || !formatoEmail.MatchString(email) {
		return email, domain.NovoDadoErrado("email", "Confira o e-mail. Exemplo: nome@email.com")
	}
	return email, nil
}

// CriarTelefone devolve só os números.
func CriarTelefone(texto string) (string, error) {
	telefone := naoNumeros.ReplaceAllString(texto, "")
	if !telefoneVale(telefone) {
		return telefone, domain.NovoDadoErrado("telefone", "Escreva o celular com o DDD.")
	}
	return telefone, nil
}

// CriarComprador arruma espaços e pontuação antes de conferir.
func CriarComprador(dados Comprador) (Comprador, error) {
	var erro error
	if dados.Nome, erro = CriarNome(dados.Nome); erro != nil {
		return dados, erro
	}
	if dados.Email, erro = CriarEmail(dados.Email); erro != nil {
		return dados, erro
	}
	if dados.Telefone, erro = CriarTelefone(dados.Telefone); erro != nil {
		return dados, erro
	}
	if dados.CPF = naoNumeros.ReplaceAllString(dados.CPF, ""); !cpfVale(dados.CPF) {
		return dados, domain.NovoDadoErrado("cpf", "Confira o CPF: algum número parece errado.")
	}
	return dados, nil
}

func CriarEndereco(dados Endereco) (Endereco, error) {
	cep, erro := frete.CriarCEP(dados.CEP)
	if erro != nil {
		return dados, domain.NovoDadoErrado("cep", erro.Error())
	}
	dados.CEP, dados.Estado = cep.Numeros(), strings.ToUpper(strings.TrimSpace(dados.Estado))
	for _, campo := range []struct {
		nome, vazio string
		valor       *string
		limite      int
	}{
		{"rua", "Escreva o nome da rua.", &dados.Rua, 120},
		{"numero", "Escreva o número. Se não tiver, escreva SN.", &dados.Numero, 10},
		{"complemento", "", &dados.Complemento, 80},
		{"bairro", "Escreva o bairro.", &dados.Bairro, 80},
		{"cidade", "Escreva a cidade.", &dados.Cidade, 80},
	} {
		*campo.valor = juntarEspacos(*campo.valor)
		if *campo.valor == "" && campo.vazio != "" {
			return dados, domain.NovoDadoErrado(campo.nome, campo.vazio)
		}
		if utf8.RuneCountInString(*campo.valor) > campo.limite {
			return dados, domain.NovoDadoErrado(campo.nome, fmt.Sprintf("Este campo pode ter até %d letras.", campo.limite))
		}
	}
	if !slices.Contains(siglas, dados.Estado) {
		return dados, domain.NovoDadoErrado("estado", "Use a sigla. Exemplo: SP")
	}
	return dados, nil
}

func juntarEspacos(texto string) string { return strings.Join(strings.Fields(texto), " ") }

// telefoneVale aceita fixo (10 números) e celular (11, começando com 9 depois do DDD).
func telefoneVale(numeros string) bool {
	if len(numeros) != 10 && len(numeros) != 11 || numeros[0] == '0' || numeros[1] == '0' {
		return false
	}
	return len(numeros) == 10 || numeros[2] == '9'
}

// cpfVale confere os dois números finais, que são calculados a partir dos outros.
func cpfVale(numeros string) bool {
	if len(numeros) != 11 || strings.Count(numeros, numeros[:1]) == 11 {
		return false
	}
	for _, posicao := range []int{9, 10} {
		soma := 0
		for indice := range posicao {
			soma += int(numeros[indice]-'0') * (posicao + 1 - indice)
		}
		if soma*10%11%10 != int(numeros[posicao]-'0') {
			return false
		}
	}
	return true
}
