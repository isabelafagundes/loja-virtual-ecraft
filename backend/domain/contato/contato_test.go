package contato

import (
	"errors"
	"strings"
	"testing"

	"ecraft/backend/domain"
)

func TestCriarContato(t *testing.T) {
	vazio, erro := CriarContato(Dados{})
	if erro != nil || vazio.Dados() != (Dados{}) || vazio.CNPJFormatado() != "" || vazio.WhatsAppFormatado() != "" {
		t.Fatal("sem os dados, tudo fica vazio:", vazio, erro)
	}
	cheio, erro := CriarContato(Dados{WhatsApp: "+55 (11) 90000-0000", Email: " loja@exemplo.com ", CNPJ: "11.222.333/0001-81", Horario: "De segunda  a sexta"})
	if erro != nil {
		t.Fatal(erro)
	}
	if cheio.WhatsAppFormatado() != "(11) 90000-0000" || cheio.CNPJFormatado() != "11.222.333/0001-81" || cheio.Dados().Email != "loja@exemplo.com" || cheio.Dados().Horario != "De segunda a sexta" {
		t.Errorf("%+v", cheio.Dados())
	}
	// O exemplo da Receita Federal para o CNPJ com letras.
	if comLetras, erro := CriarContato(Dados{CNPJ: "12.abc.345/01de-35"}); erro != nil || comLetras.CNPJFormatado() != "12.ABC.345/01DE-35" {
		t.Error(comLetras, erro)
	}
}

func TestCriarContatoInvalido(t *testing.T) {
	for nome, caso := range map[string]struct {
		campo string
		dados Dados
	}{
		"sem DDD":            {"whatsapp", Dados{WhatsApp: "90000-0000"}},
		"DDD com zero":       {"whatsapp", Dados{WhatsApp: "011 9000-0000"}},
		"e-mail sem ponto":   {"email", Dados{Email: "loja@exemplo"}},
		"e-mail com nome":    {"email", Dados{Email: "Loja <loja@exemplo.com>"}},
		"CNPJ errado":        {"cnpj", Dados{CNPJ: "11.222.333/0001-82"}},
		"CNPJ todo igual":    {"cnpj", Dados{CNPJ: "00000000000000"}},
		"CNPJ curto":         {"cnpj", Dados{CNPJ: "123"}},
		"letra no fim":       {"cnpj", Dados{CNPJ: "12ABC34501DE3A"}},
		"horário muito long": {"horario", Dados{Horario: strings.Repeat("a", 121)}},
	} {
		_, erro := CriarContato(caso.dados)
		var errado domain.DadoErrado
		if !errors.As(erro, &errado) || errado.Campo() != caso.campo {
			t.Errorf("%s: %v", nome, erro)
		}
	}
}
