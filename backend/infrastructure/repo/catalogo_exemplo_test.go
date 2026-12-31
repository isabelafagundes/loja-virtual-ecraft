package repo

import (
	"context"
	"testing"
	"time"
)

func TestCarregarExemplo(t *testing.T) {
	contexto, agora := context.Background(), time.Date(2026, 12, 26, 12, 0, 0, 0, time.UTC)
	departamentos, estoques := NovoDepartamentoMockRepo(), NovoEstoqueMockRepo()
	produtos := NovoProdutoMockRepo(departamentos)
	// Duas vezes: recarregar o exemplo não pode falhar nem duplicar.
	for range 2 {
		if erro := CarregarExemplo(contexto, agora, departamentos, produtos, estoques); erro != nil {
			t.Fatal(erro)
		}
	}
	menu, _ := departamentos.ObterTodos(contexto)
	todos, _ := produtos.ObterTodos(contexto)
	if len(menu) != 4 || len(todos) != 12 {
		t.Fatalf("%d departamentos e %d produtos", len(menu), len(todos))
	}
	novidades := 0
	for _, item := range todos {
		if !item.NaLoja() {
			t.Errorf("%s não foi publicado", item.Dados().Codigo)
		}
		if item.Novidade(agora) {
			novidades++
		}
		for _, variacao := range item.Dados().Variacoes {
			if _, erro := estoques.ObterPorSKU(contexto, variacao.SKU); erro != nil {
				t.Errorf("%s sem estoque: %v", variacao.SKU, erro)
			}
		}
	}
	if novidades != 4 {
		t.Errorf("%d novidades", novidades)
	}
	flores, erro := produtos.ObterPorID(contexto, "exemplo-01")
	if erro != nil || flores.Titulo() != "Stencil Flores do Campo, 20 x 20 cm" || flores.Principal().Preco != 2490 {
		t.Errorf("flores: %v, %v", flores, erro)
	}
}
