package vitrine

import (
	"strings"
	"testing"
	"unicode/utf8"

	"ecraft/backend/domain"
	"ecraft/backend/domain/departamento"
	"ecraft/backend/domain/produto"
)

func TestPaginaDoProduto(t *testing.T) {
	novo := func(precos ...domain.Dinheiro) *produto.Produto {
		dados := produto.Dados{Nome: "Stencil Cisnes", Endereco: "cisnes", Descricao: "Linha 1\n\nLinha 2 " + strings.Repeat("palavra ", 40), Fotos: []produto.Foto{{Arquivo: "a.webp"}, {Arquivo: "b.webp"}}}
		for posicao, preco := range precos {
			dados.Variacoes = append(dados.Variacoes, produto.Variacao{SKU: string(rune('A' + posicao)), Preco: preco})
		}
		return produto.CarregarProduto(dados)
	}
	pagina := PaginaDoProduto(novo(32_90, 24_90), map[string]int{"B": 2})
	if pagina.Titulo != "Stencil Cisnes — eCraft" || pagina.Caminho != "/produto/cisnes" || pagina.Foto != "a.webp" {
		t.Errorf("%+v", pagina)
	}
	if !strings.HasPrefix(pagina.Descricao, "A partir de R$ 24,90. Linha 1 Linha 2 palavra") || !strings.HasSuffix(pagina.Descricao, "palavra…") || utf8.RuneCountInString(pagina.Descricao) > 161 {
		t.Errorf("descrição %q", pagina.Descricao)
	}
	if len(pagina.Ofertas) != 2 || pagina.Ofertas[0].Disponivel || !pagina.Ofertas[1].Disponivel {
		t.Errorf("ofertas %+v", pagina.Ofertas)
	}
	if um := PaginaDoProduto(novo(10_00), nil); !strings.HasPrefix(um.Descricao, "R$ 10,00. ") {
		t.Errorf("preço único: %q", um.Descricao)
	}
}

func TestPaginaDoDepartamento(t *testing.T) {
	item := departamento.CarregarDepartamento(departamento.Dados{ID: "stencils", Nome: "Stencils", Subdepartamentos: []departamento.Subdepartamento{{ID: "baby", Nome: "Baby"}}})
	if pagina, existe := PaginaDoDepartamento(item, "baby"); !existe || pagina.Caminho != "/departamento/stencils/baby" || pagina.Titulo != "Baby — eCraft" {
		t.Errorf("%+v", pagina)
	}
	if _, existe := PaginaDoDepartamento(item, "outro"); existe {
		t.Error("subdepartamento que não existe")
	}
}
