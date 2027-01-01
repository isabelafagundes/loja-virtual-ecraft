package frete

import (
	"testing"

	"ecraft/backend/domain"
	"ecraft/backend/domain/configuracao"
	"ecraft/backend/domain/produto"
)

func TestCriarCEP(t *testing.T) {
	for texto, estado := range map[string]string{
		"01001-000": "SP", " 20040 020 ": "RJ", "69900000": "AC", "69.300-000": "RR", "69400000": "AM", "72800-000": "GO", "73000000": "DF",
		"73700000": "GO", "76800000": "RO", "77000000": "TO", "99999-999": "RS", "19999999": "SP", "29000000": "ES",
	} {
		cep, erro := CriarCEP(texto)
		if erro != nil || cep.Estado() != estado || len(cep.Numeros()) != 8 {
			t.Errorf("%q: %q %v, esperava %s", texto, cep.Estado(), erro, estado)
		}
	}
	for _, texto := range []string{"", "123", "0100100", "010010000", "00000000", "00999-999", "abcdefgh", "-1001000", "+1001000", "0100 10o0"} {
		if _, erro := CriarCEP(texto); erro == nil {
			t.Errorf("%q deveria ser recusado", texto)
		}
	}
}

func TestMontar(t *testing.T) {
	servicos := []Servico{
		{ID: "sedex", Valor: 2990, DiasMinimos: 1, DiasMaximos: 2},
		{ID: "lento", Valor: 1890, DiasMinimos: 6, DiasMaximos: 9},
		{ID: "economica", Valor: 1890, DiasMinimos: 4, DiasMaximos: 6},
	}
	regional := configuracao.Padrao().Dados()
	regional.FreteGratisEstados = []string{"SP"}
	for nome, caso := range map[string]struct {
		produtos domain.Dinheiro
		estado   string
		regras   *configuracao.Configuracao
		valores  [3]domain.Dinheiro
	}{
		"um centavo abaixo do mínimo":              {99_99, "SP", configuracao.Padrao(), [3]domain.Dinheiro{1890, 1890, 2990}},
		"no mínimo: só a primeira fica de graça":   {100_00, "SP", configuracao.Padrao(), [3]domain.Dinheiro{0, 1890, 2990}},
		"estado que não participa":                 {500_00, "BA", configuracao.CarregarConfiguracao(regional), [3]domain.Dinheiro{1890, 1890, 2990}},
		"estado que participa: SEDEX pago inteiro": {500_00, "SP", configuracao.CarregarConfiguracao(regional), [3]domain.Dinheiro{0, 1890, 2990}},
	} {
		opcoes := Montar(servicos, caso.produtos, caso.estado, caso.regras)
		if len(opcoes) != 3 || opcoes[0].ID != "economica" || opcoes[2].ID != "sedex" {
			t.Fatalf("%s: ordem errada: %+v", nome, opcoes)
		}
		for posicao, valor := range caso.valores {
			if opcoes[posicao].Valor != valor {
				t.Errorf("%s: %s custa %s, esperava %s", nome, opcoes[posicao].ID, opcoes[posicao].Valor, valor)
			}
		}
		if opcoes[0].DiasMinimos != 6 || opcoes[0].DiasMaximos != 8 {
			t.Errorf("%s: o prazo precisa somar os 2 dias de postagem: %+v", nome, opcoes[0])
		}
	}
	if servicos[0].ID != "sedex" {
		t.Error("mudou a lista recebida")
	}
	if opcoes := Montar(nil, 100_00, "SP", configuracao.Padrao()); opcoes == nil || len(opcoes) != 0 {
		t.Error("sem serviços, a lista vem vazia")
	}
}

func TestPacoteEmpilhaAsPecas(t *testing.T) {
	pacote := Pacote{}.Com(produto.Variacao{PesoGramas: 40, LarguraMM: 300, AlturaMM: 2, ComprimentoMM: 200}, 3).
		Com(produto.Variacao{PesoGramas: 15, LarguraMM: 20, AlturaMM: 20, ComprimentoMM: 250}, 2)
	if pacote != (Pacote{PesoGramas: 150, LarguraMM: 300, AlturaMM: 46, ComprimentoMM: 250}) {
		t.Errorf("%+v", pacote)
	}
}

func TestFreteGratisNoServicoEscolhido(t *testing.T) {
	servicos := []Servico{{ID: "economica", Valor: 1890}, {ID: "sedex", Valor: 2990}}
	for servico, esperado := range map[string]string{"sedex": "sedex", "que-nao-atende-aqui": "economica", "": "economica"} {
		dados := configuracao.Padrao().Dados()
		dados.FreteGratisServico = servico
		opcoes := Montar(servicos, 100_00, "SP", configuracao.CarregarConfiguracao(dados))
		if opcoes[0].ID != esperado || opcoes[0].Valor != 0 || opcoes[1].Valor == 0 {
			t.Errorf("%q: %+v", servico, opcoes)
		}
	}
}
