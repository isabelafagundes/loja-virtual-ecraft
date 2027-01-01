// Package contato guarda como falar com a família e os dados da empresa.
package contato

import (
	"net/mail"
	"strings"
	"unicode/utf8"

	"ecraft/backend/domain"
)

// Dados começam vazios. Enquanto um deles faltar, a loja mostra "a definir" e nunca inventa.
type Dados struct {
	// WhatsApp guarda só os números, com o DDD.
	WhatsApp    string `json:"whatsapp"`
	Email       string `json:"email"`
	Horario     string `json:"horario"`
	RazaoSocial string `json:"razaoSocial"`
	// CNPJ guarda só os 14 caracteres. Desde 2026 ele também pode ter letras.
	CNPJ     string `json:"cnpj"`
	Endereco string `json:"endereco"`
}

type Contato struct {
	domain.Agregado
	dados Dados
}

func CriarContato(dados Dados) (*Contato, error) {
	for _, campo := range []struct {
		nome   string
		texto  *string
		limite int
	}{
		{"whatsapp", &dados.WhatsApp, 30}, {"email", &dados.Email, 254}, {"horario", &dados.Horario, 120},
		{"razaoSocial", &dados.RazaoSocial, 120}, {"cnpj", &dados.CNPJ, 30}, {"endereco", &dados.Endereco, 200},
	} {
		*campo.texto = strings.Join(strings.Fields(*campo.texto), " ")
		if utf8.RuneCountInString(*campo.texto) > campo.limite {
			return nil, domain.NovoDadoErrado(campo.nome, "Este texto está longo demais.")
		}
	}
	dados.WhatsApp = manter(dados.WhatsApp, "0123456789")
	if len(dados.WhatsApp) == 13 {
		dados.WhatsApp = strings.TrimPrefix(dados.WhatsApp, "55")
	}
	if dados.WhatsApp != "" && ((len(dados.WhatsApp) != 10 && len(dados.WhatsApp) != 11) || dados.WhatsApp[0] == '0') {
		return nil, domain.NovoDadoErrado("whatsapp", "Escreva o número com o DDD. Exemplo: (11) 90000-0000")
	}
	if dados.Email != "" {
		lido, erro := mail.ParseAddress(dados.Email)
		if erro != nil || lido.Address != dados.Email || !strings.Contains(dados.Email[strings.LastIndex(dados.Email, "@"):], ".") {
			return nil, domain.NovoDadoErrado("email", "Confira o e-mail. Exemplo: nome@email.com")
		}
	}
	dados.CNPJ = manter(strings.ToUpper(dados.CNPJ), "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZ")
	if dados.CNPJ != "" && !cnpjVale(dados.CNPJ) {
		return nil, domain.NovoDadoErrado("cnpj", "Confira o CNPJ: algum número não bate.")
	}
	return CarregarContato(dados), nil
}

func CarregarContato(dados Dados) *Contato { return &Contato{dados: dados} }

func (contato *Contato) Dados() Dados { return contato.dados }

func manter(texto, permitidos string) string {
	return strings.Map(func(letra rune) rune {
		if strings.ContainsRune(permitidos, letra) {
			return letra
		}
		return -1
	}, texto)
}

// cnpjVale confere os dois últimos números. Uma letra vale o código dela menos 48, como os números.
func cnpjVale(cnpj string) bool {
	if len(cnpj) != 14 || strings.Count(cnpj, cnpj[:1]) == 14 {
		return false
	}
	for _, tamanho := range []int{12, 13} {
		soma, peso := 0, 2
		for posicao := tamanho - 1; posicao >= 0; posicao-- {
			soma += int(cnpj[posicao]-'0') * peso
			if peso++; peso > 9 {
				peso = 2
			}
		}
		digito := 0
		if resto := soma % 11; resto > 1 {
			digito = 11 - resto
		}
		if cnpj[tamanho] != byte('0'+digito) {
			return false
		}
	}
	return true
}

// CNPJFormatado põe a pontuação: 11.222.333/0001-81.
func (contato *Contato) CNPJFormatado() string {
	cnpj := contato.dados.CNPJ
	if len(cnpj) != 14 {
		return ""
	}
	return cnpj[:2] + "." + cnpj[2:5] + "." + cnpj[5:8] + "/" + cnpj[8:12] + "-" + cnpj[12:]
}

// WhatsAppFormatado fica assim: (11) 90000-0000.
func (contato *Contato) WhatsAppFormatado() string {
	numero := contato.dados.WhatsApp
	if len(numero) < 10 {
		return ""
	}
	return "(" + numero[:2] + ") " + numero[2:len(numero)-4] + "-" + numero[len(numero)-4:]
}
