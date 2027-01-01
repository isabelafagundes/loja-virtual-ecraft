package home

import "testing"

func TestCriarHome(t *testing.T) {
	if _, erro := CriarHome(Dados{Novidades: []string{"a", "b"}, MaisVendidos: []string{"a"}}); erro != nil {
		t.Error("o mesmo produto pode estar nas duas vitrines:", erro)
	}
	for nome, dados := range map[string]Dados{
		"repetido": {Novidades: []string{"a", "a"}},
		"vazio":    {MaisVendidos: []string{""}},
		"demais":   {Novidades: []string{"a", "b", "c", "d", "e"}},
	} {
		if _, erro := CriarHome(dados); erro == nil {
			t.Errorf("%s deveria ser recusado", nome)
		}
	}
	if !Padrao().Dados().ComoComprar {
		t.Error("o passo a passo começa ligado")
	}
}

func TestDadosDevolveCopia(t *testing.T) {
	home := CarregarHome(Dados{Novidades: []string{"a"}})
	home.Dados().Novidades[0] = "x"
	if home.Dados().Novidades[0] != "a" {
		t.Error("mudar a cópia mudou o agregado")
	}
}
