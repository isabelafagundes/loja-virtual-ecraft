// Package mensagem cuida do que chega pelo formulário de contato.
package mensagem

import (
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"ecraft/backend/domain"
	"ecraft/backend/domain/pedido"
)

const (
	letrasMaximas   = 3000
	maiorDosPedidos = 999_999_999
)

// Assuntos que a pessoa pode escolher, com o nome que a família vê.
var Assuntos = map[string]string{"duvida": "Dúvida", "pedido": "Meu pedido", "troca": "Troca, devolução ou cancelamento", "outro": "Outro assunto"}

type Dados struct {
	ID       int64  `json:"id"`
	Nome     string `json:"nome"`
	Email    string `json:"email"`
	Telefone string `json:"telefone"`
	Assunto  string `json:"assunto"`
	// Pedido é o número que a pessoa escreveu. Ninguém conferiu se é dela.
	Pedido       int       `json:"pedido"`
	Texto        string    `json:"texto"`
	CriadaEm     time.Time `json:"criadaEm"`
	RespondidaEm time.Time `json:"respondidaEm,omitzero"`
	Responsavel  string    `json:"responsavel"`
}

type Mensagem struct {
	domain.Agregado
	dados Dados
}

type MensagemNaoEncontrada struct{ domain.FalhaDominio }

func NovaMensagemNaoEncontrada() MensagemNaoEncontrada {
	return MensagemNaoEncontrada{domain.NovaFalhaDominio(domain.NaoEncontrado, "MENSAGEM_NAO_ENCONTRADA", "Não achamos essa mensagem.")}
}

func CriarMensagem(dados Dados, agora time.Time) (*Mensagem, error) {
	nova := Dados{Assunto: dados.Assunto, Pedido: dados.Pedido, CriadaEm: agora.UTC()}
	// Uma linha só: o nome não pode imitar outros campos.
	if nova.Nome = strings.Join(strings.Fields(dados.Nome), " "); nova.Nome == "" || utf8.RuneCountInString(nova.Nome) > 120 {
		return nil, domain.NovoDadoErrado("nome", "Escreva o seu nome.")
	}
	email, erro := pedido.CriarEmail(dados.Email)
	if erro != nil {
		return nil, erro
	}
	nova.Email = strings.ToLower(email)
	nova.Telefone = strings.Map(func(letra rune) rune {
		if letra >= '0' && letra <= '9' {
			return letra
		}
		return -1
	}, dados.Telefone)
	nova.Texto = strings.TrimSpace(strings.ReplaceAll(dados.Texto, "\r\n", "\n"))
	switch {
	case dados.Telefone != "" && (len(nova.Telefone) < 10 || len(nova.Telefone) > 11):
		return nil, domain.NovoDadoErrado("telefone", "Escreva o número com o DDD. Exemplo: (11) 90000-0000")
	case Assuntos[nova.Assunto] == "":
		return nil, domain.NovoDadoErrado("assunto", "Escolha o assunto.")
	case nova.Pedido < 0 || nova.Pedido > maiorDosPedidos:
		return nil, domain.NovoDadoErrado("pedido", "Confira o número do pedido.")
	case nova.Texto == "":
		return nil, domain.NovoDadoErrado("texto", "Escreva a sua mensagem.")
	case utf8.RuneCountInString(nova.Texto) > letrasMaximas:
		return nil, domain.NovoDadoErrado("texto", "A mensagem está longa demais. Ela pode ter até 3.000 letras.")
	case strings.ContainsFunc(nova.Texto, func(letra rune) bool { return unicode.IsControl(letra) && letra != '\n' && letra != '\t' }):
		return nil, domain.NovoDadoErrado("texto", "Há uma letra que não conseguimos ler. Escreva a mensagem de novo.")
	}
	return CarregarMensagem(nova), nil
}

func CarregarMensagem(dados Dados) *Mensagem { return &Mensagem{dados: dados} }

func (mensagem *Mensagem) Dados() Dados { return mensagem.dados }

// Marcar diz se a família já respondeu. Pode voltar atrás.
func (mensagem *Mensagem) Marcar(respondida bool, responsavel string, agora time.Time) {
	mensagem.dados.RespondidaEm, mensagem.dados.Responsavel = time.Time{}, ""
	if respondida {
		mensagem.dados.RespondidaEm, mensagem.dados.Responsavel = agora.UTC(), responsavel
	}
}

// EscreverAviso é o e-mail para a família. Não leva o que a pessoa escreveu: isso só aparece no painel.
func EscreverAviso(para string, quantas int, enderecoDaLoja string) pedido.Mensagem {
	titulo := "Chegou uma mensagem na loja"
	if quantas > 1 {
		titulo = "Chegaram mensagens na loja"
	}
	return pedido.Mensagem{Para: para, Assunto: titulo, Titulo: titulo, Paragrafos: []string{"Alguém escreveu em “Falar com a gente”. Leia e responda pelo painel."},
		Botao: pedido.Botao{Nome: "Ver as mensagens", Endereco: enderecoDaLoja + "/painel/mensagens"}}
}
