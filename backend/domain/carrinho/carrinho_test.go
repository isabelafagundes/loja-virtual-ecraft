package carrinho

import (
	"reflect"
	"strconv"
	"testing"
	"time"

	"ecraft/backend/domain"
	"ecraft/backend/domain/configuracao"
	"ecraft/backend/domain/frete"
	"ecraft/backend/domain/produto"
)

func criar(t *testing.T, itens ...Item) *Carrinho {
	t.Helper()
	novo, erro := CriarCarrinho(Dados{Itens: itens})
	if erro != nil {
		t.Fatal(erro)
	}
	return novo
}

func TestCriarCarrinho(t *testing.T) {
	repetido := criar(t, Item{SKU: "A", Quantidade: 2}, Item{SKU: "b", Quantidade: 1}, Item{SKU: "a", Quantidade: 3})
	if !reflect.DeepEqual(repetido.Dados().Itens, []Item{{SKU: "A", Quantidade: 5}, {SKU: "b", Quantidade: 1}}) {
		t.Errorf("%+v", repetido.Dados())
	}
	var demais []Item
	for numero := range 51 {
		demais = append(demais, Item{SKU: strconv.Itoa(numero), Quantidade: 1})
	}
	for nome, itens := range map[string][]Item{
		"zero": {{SKU: "A"}}, "negativa": {{SKU: "A", Quantidade: -1}}, "absurda": {{SKU: "A", Quantidade: 1000}}, "sem SKU": {{Quantidade: 1}}, "itens demais": demais,
	} {
		if _, erro := CriarCarrinho(Dados{Itens: itens}); erro == nil {
			t.Errorf("%s deveria ser recusado", nome)
		}
	}
	criar(t, demais[:50]...)
}

func TestJuntar(t *testing.T) {
	daConta, daVisitante := criar(t, Item{SKU: "A", Quantidade: 2}, Item{SKU: "B", Quantidade: 5}), criar(t, Item{SKU: "C", Quantidade: 1}, Item{SKU: "a", Quantidade: 4}, Item{SKU: "B", Quantidade: 1})
	esperado := []Item{{SKU: "A", Quantidade: 4}, {SKU: "B", Quantidade: 5}, {SKU: "C", Quantidade: 1}}
	for range 2 { // entrar de novo não dobra
		if erro := daConta.Juntar(daVisitante); erro != nil || !reflect.DeepEqual(daConta.Dados().Itens, esperado) {
			t.Fatalf("%+v %v", daConta.Dados(), erro)
		}
	}
}

func oferta(sku string, preco domain.Dinheiro, disponivel int) Oferta {
	variacao := produto.Variacao{SKU: sku, Opcao: "Única", Preco: preco, PesoGramas: 100, LarguraMM: 10, AlturaMM: 10, ComprimentoMM: 10, Principal: true}
	return Oferta{Produto: produto.CarregarProduto(produto.Dados{Nome: "Produto " + sku, Endereco: sku, Situacao: produto.Publicado,
		PublicadoEm: time.Now(), Variacoes: []produto.Variacao{variacao}}), Variacao: variacao, Disponivel: disponivel}
}

func TestCalcular(t *testing.T) {
	arquivado := oferta("D", 1000, 9)
	dados := arquivado.Produto.Dados()
	dados.Situacao = produto.Arquivado
	arquivado.Produto = produto.CarregarProduto(dados)
	ofertas := map[string]Oferta{"a": oferta("A", 2490, 10), "b": oferta("B", 3000, 2), "c": oferta("C", 5000, 0), "d": arquivado}

	resumo := criar(t, Item{SKU: "a", Quantidade: 2}, Item{SKU: "B", Quantidade: 5}, Item{SKU: "C", Quantidade: 1}, Item{SKU: "D", Quantidade: 1}, Item{SKU: "X", Quantidade: 1}).
		Calcular(ofertas, configuracao.Padrao())
	for posicao, esperado := range []struct {
		situacao   Situacao
		quantidade int
		total      domain.Dinheiro
		nome       string
	}{{Normal, 2, 4980, "Produto A"}, {Reduzido, 2, 6000, "Produto B"}, {Esgotado, 0, 0, "Produto C"}, {ForaDaLoja, 0, 0, "Produto D"}, {ForaDaLoja, 0, 0, ""}} {
		item := resumo.Itens[posicao]
		if item.Situacao != esperado.situacao || item.Quantidade != esperado.quantidade || item.Total != esperado.total || item.Nome != esperado.nome {
			t.Errorf("item %d: %+v", posicao, item)
		}
	}
	if resumo.Quantidade != 4 || resumo.Produtos != 109_80 || resumo.Total != 109_80 || resumo.FreteGratis.Falta != 0 || resumo.Parcelamento.Vezes != 3 {
		t.Errorf("%+v", resumo)
	}
	if resumo.Pacote().PesoGramas != 400 {
		t.Errorf("o pacote só pode ter o que vai ser cobrado: %+v", resumo.Pacote())
	}
}

func TestParcelamentoContaSoOsProdutos(t *testing.T) {
	servicos := []frete.Servico{{ID: "economica", Valor: 1500}, {ID: "sedex", Valor: 3000}}
	ofertas := map[string]Oferta{"a": oferta("A", 90_00, 9), "b": oferta("B", 100_00, 9)}
	regras := configuracao.Padrao()

	abaixo := criar(t, Item{SKU: "A", Quantidade: 1}).Calcular(ofertas, regras).ComEntrega(servicos, "SP", "sedex", regras)
	if abaixo.Total != 120_00 || abaixo.Parcelamento.Vezes != 1 || abaixo.FreteGratis.Falta != 10_00 {
		t.Errorf("o frete não pode ajudar a chegar no mínimo: %+v", abaixo)
	}
	sedex := criar(t, Item{SKU: "B", Quantidade: 1}).Calcular(ofertas, regras).ComEntrega(servicos, "SP", "sedex", regras)
	if sedex.Total != 130_00 || sedex.Parcelamento != (configuracao.Parcelamento{Vezes: 3, Valor: 43_34}) {
		t.Errorf("a parcela inclui o frete: %+v", sedex)
	}
	for _, pedido := range []string{"", "nao-existe", "economica"} {
		barata := criar(t, Item{SKU: "B", Quantidade: 1}).Calcular(ofertas, regras).ComEntrega(servicos, "SP", pedido, regras)
		if barata.Entrega.Escolhida != "economica" || barata.Total != 100_00 {
			t.Errorf("%q: %+v", pedido, barata)
		}
	}
}

func TestFreteGratisForaDoEstado(t *testing.T) {
	dados := configuracao.Padrao().Dados()
	dados.FreteGratisEstados = []string{"SP"}
	regras := configuracao.CarregarConfiguracao(dados)
	resumo := criar(t, Item{SKU: "A", Quantidade: 2}).Calcular(map[string]Oferta{"a": oferta("A", 90_00, 9)}, regras)
	if resumo.FreteGratis.ValeNoEstado {
		t.Error("sem CEP ainda não dá para prometer")
	}
	resumo = resumo.ComEntrega([]frete.Servico{{ID: "economica", Valor: 1500}}, "BA", "", regras)
	if resumo.FreteGratis.ValeNoEstado || resumo.Total != 195_00 {
		t.Errorf("%+v", resumo)
	}
}
