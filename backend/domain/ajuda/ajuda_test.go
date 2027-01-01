package ajuda

import (
	"errors"
	"strings"
	"testing"
	"time"

	"ecraft/backend/domain"
	"ecraft/backend/domain/configuracao"
	"ecraft/backend/domain/contato"
)

var agora = time.Date(2026, 12, 31, 12, 0, 0, 0, time.UTC)

func TestTextosPadraoSaoValidosENaoDeixamChaves(t *testing.T) {
	valores := Valores(configuracao.Padrao(), contato.CarregarContato(contato.Dados{}))
	for _, assunto := range Assuntos {
		if _, erro := CriarTexto(assunto.ID, assunto.Padrao, "Ana", agora); erro != nil {
			t.Errorf("%s: %v", assunto.ID, erro)
		}
		if cheio := Preencher(assunto.Padrao, valores); strings.ContainsAny(cheio, "{}") {
			t.Errorf("%s: sobrou uma chave", assunto.ID)
		}
	}
}

func TestPreencherComAsConfiguracoes(t *testing.T) {
	dados := configuracao.Padrao().Dados()
	dados.FreteGratisMinimo, dados.FreteGratisEstados, dados.Formas = 150_00, []string{"MG", "SP"}, []string{"pix", "cartao"}
	dados.ReservaPix, dados.DiasParaPostar = 2*time.Hour, 1
	valores := Valores(configuracao.CarregarConfiguracao(dados), contato.CarregarContato(contato.Dados{Email: "loja@exemplo.com"}))
	obtido := Preencher("{frete-gratis} | {regioes-do-frete-gratis} | {formas-de-pagamento} | {prazo-do-pix} | {prazo-do-boleto} | {dias-para-postar} | {email} | {cnpj}", valores)
	if obtido != "R$ 150,00 | estes estados: MG, SP | Pix ou cartão de crédito | 2 horas | 3 dias | 1 dia útil | loja@exemplo.com | (a definir)" {
		t.Error(obtido)
	}
}

func TestCriarTextoInvalido(t *testing.T) {
	for nome, corpo := range map[string]string{"vazio": " \n ", "longo": strings.Repeat("a", 12_001), "nome desconhecido": "Custa {preco}", "letra invisível": "a\x00b"} {
		_, erro := CriarTexto("trocas", corpo, "Ana", agora)
		var errado domain.DadoErrado
		if !errors.As(erro, &errado) || errado.Campo() != "corpo" {
			t.Errorf("%s: %v", nome, erro)
		}
	}
	if _, erro := CriarTexto("outra", "a", "Ana", agora); !errors.As(erro, new(TextoNaoEncontrado)) {
		t.Error(erro)
	}
}

func TestJuntar(t *testing.T) {
	escrito, erro := CriarTexto("privacidade", "Nosso texto\r\n<b>oi</b>", "Ana", agora)
	if erro != nil {
		t.Fatal(erro)
	}
	for _, parte := range Juntar([]*Texto{escrito}) {
		switch parte.ID {
		case "privacidade":
			if parte.Provisorio || parte.Corpo != "Nosso texto\n<b>oi</b>" || parte.Titulo != "Privacidade" {
				t.Errorf("%+v", parte)
			}
		case "termos", "quem-somos":
			if !parte.Provisorio {
				t.Error(parte.ID, "ainda não foi revisado")
			}
		default:
			if parte.Provisorio {
				t.Error(parte.ID, "foi aprovado no protótipo")
			}
		}
	}
}
