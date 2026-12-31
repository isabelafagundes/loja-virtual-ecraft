package vitrine

import (
	"strings"
	"testing"

	"ecraft/backend/domain/banner"
	"ecraft/backend/domain/configuracao"
	"ecraft/backend/domain/home"
	"ecraft/backend/domain/produto"
)

func TestMontarHome(t *testing.T) {
	novidade := func(dias int) func(*produto.Dados) {
		return func(d *produto.Dados) { d.PublicadoEm = agora.AddDate(0, 0, -dias) }
	}
	itens := []Item{
		item("antigo", 1000, 1, nil), item("n5", 1000, 1, novidade(5)), item("n1", 1000, 1, novidade(1)), item("n9", 1000, 1, novidade(9)),
		item("n2", 1000, 0, novidade(2)), item("n29", 1000, 1, novidade(29)), item("n31", 1000, 1, novidade(31)),
	}
	nomes := func(resumos []ResumoProduto) string {
		var todos []string
		for _, resumo := range resumos {
			todos = append(todos, resumo.Endereco)
		}
		return strings.Join(todos, " ")
	}
	for nome, caso := range map[string]struct {
		escolhas            home.Dados
		novidades, vendidos string
	}{
		"automático: só até 30 dias e com estoque": {home.Dados{}, "n1 n5 n9 n29", ""},
		"fixados primeiro, sem repetir":            {home.Dados{Novidades: []string{"antigo", "n9"}}, "antigo n9 n1 n5", ""},
		"fixado que saiu da loja é ignorado":       {home.Dados{Novidades: []string{"arquivado"}, MaisVendidos: []string{"arquivado", "n5"}}, "n1 n5 n9 n29", "n5"},
		"nunca passa de 4":                         {home.Dados{MaisVendidos: []string{"n1", "n2", "n5", "n9", "n29"}}, "n1 n5 n9 n29", "n1 n2 n5 n9"},
	} {
		montada := MontarHome(nil, itens, home.CarregarHome(caso.escolhas), configuracao.Padrao(), agora)
		if nomes(montada.Novidades) != caso.novidades || nomes(montada.MaisVendidos) != caso.vendidos {
			t.Errorf("%s: novidades %q, mais vendidos %q", nome, nomes(montada.Novidades), nomes(montada.MaisVendidos))
		}
	}
}

func TestMontarHomeSoMostraBannerNoAr(t *testing.T) {
	banners := []*banner.Banner{
		banner.CarregarBanner(banner.Dados{Titulo: "vencido", Ativo: true, Fim: agora}),
		banner.CarregarBanner(banner.Dados{Titulo: "no ar", Ativo: true}),
		banner.CarregarBanner(banner.Dados{Titulo: "desligado"}),
	}
	montada := MontarHome(banners, nil, home.Padrao(), configuracao.Padrao(), agora)
	if len(montada.Banners) != 1 || montada.Banners[0].Titulo != "no ar" || !montada.ComoComprar {
		t.Errorf("%+v", montada)
	}
}

func TestMaisVendidosERelevancia(t *testing.T) {
	itens := []Item{item("a", 1000, 1, nil).ComVendas(2), item("b", 1000, 1, nil), item("c", 1000, 1, nil).ComVendas(9), item("d", 1000, 0, nil).ComVendas(99), item("e", 1000, 1, nil).ComVendas(5)}
	montada := MontarHome(nil, itens, home.CarregarHome(home.Dados{MaisVendidos: []string{"b", "e"}}), configuracao.Padrao(), agora)
	var nomes []string
	for _, resumo := range montada.MaisVendidos {
		nomes = append(nomes, resumo.Endereco)
	}
	if strings.Join(nomes, " ") != "b e c a" {
		t.Errorf("fixados, depois os que mais saem, sem os esgotados: %v", nomes)
	}
	nomes = nil
	for _, resumo := range Listar(itens, Filtro{Paginas: 1}, configuracao.Padrao()).Produtos {
		nomes = append(nomes, resumo.Endereco)
	}
	if strings.Join(nomes, " ") != "c e a b d" {
		t.Errorf("relevância: %v", nomes)
	}
}
