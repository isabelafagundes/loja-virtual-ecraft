package vitrine

import (
	"strings"
	"testing"
	"time"

	"ecraft/backend/domain"
	"ecraft/backend/domain/configuracao"
	"ecraft/backend/domain/produto"
)

var agora = time.Date(2026, 12, 27, 12, 0, 0, 0, time.UTC)

func item(codigo string, preco domain.Dinheiro, disponivel int, mudar func(*produto.Dados)) Item {
	dados := produto.Dados{ID: codigo, Codigo: codigo, Endereco: codigo, Nome: codigo, Marca: "eCraft", Departamentos: []string{"stencils"},
		Situacao: produto.Publicado, PublicadoEm: agora.AddDate(0, -6, 0), Variacoes: []produto.Variacao{{SKU: codigo, Preco: preco, Principal: true}}}
	if mudar != nil {
		mudar(&dados)
	}
	return NovoItem(produto.CarregarProduto(dados), disponivel, agora)
}

func catalogo() []Item {
	return []Item{
		item("a", 1000, 0, func(d *produto.Dados) { d.Subdepartamentos = []string{"stencils/baby", "stencils/centro"} }),
		item("b", 2000, 1, func(d *produto.Dados) {
			d.RotuloOpcao, d.Subdepartamentos = "Tamanho de cada peça", []string{"stencils/baby"}
			d.Variacoes = []produto.Variacao{{Opcao: "20 x 20 cm", Preco: 2000, Principal: true}, {Opcao: "30 x 30 cm", Preco: 9000}}
		}),
		item("c", 5000, 1, func(d *produto.Dados) {
			d.Departamentos, d.Marca, d.PublicadoEm = []string{"canetas"}, "Outra", agora
			d.Caracteristicas = []produto.Caracteristica{{Nome: "Cor", Valor: "Rosa"}}
		}),
		item("d", 500, 1, func(d *produto.Dados) { d.Saldao = true }),
	}
}

func enderecos(listagem Listagem) string {
	var todos []string
	for _, resumo := range listagem.Produtos {
		todos = append(todos, resumo.Endereco)
	}
	return strings.Join(todos, "")
}

func TestListarCombinaFiltrosEOrdem(t *testing.T) {
	for nome, caso := range map[string]struct {
		filtro   Filtro
		esperado string
	}{
		"tudo, sem estoque por último":     {Filtro{}, "bcda"},
		"departamento":                     {Filtro{Departamento: "stencils"}, "bda"},
		"subdepartamento":                  {Filtro{Departamento: "stencils", Subdepartamento: "baby"}, "ba"},
		"saldão":                           {Filtro{SoSaldao: true}, "d"},
		"novidades":                        {Filtro{SoNovidades: true}, "c"},
		"20 reais não entra em até 20":     {Filtro{Preco: "0-20"}, "da"},
		"20 reais entra em de 20 a 50":     {Filtro{Preco: "20-50"}, "b"},
		"50 ou mais":                       {Filtro{Preco: "50-"}, "c"},
		"marca sem diferenciar maiúsculas": {Filtro{Marca: "ECRAFT", Preco: "0-20"}, "da"},
		"cor":                              {Filtro{Cor: "rosa"}, "c"},
		"tamanho":                          {Filtro{Tamanho: "30 X 30 cm"}, "b"},
		"tamanho e cor juntos":             {Filtro{Tamanho: "30 x 30 cm", Cor: "Rosa"}, ""},
		"menor preço":                      {Filtro{Ordem: MenorPreco}, "dabc"},
		"maior preço":                      {Filtro{Ordem: MaiorPreco}, "cbad"},
		"mais novos":                       {Filtro{Ordem: MaisNovos}, "cabd"},
		"busca prefere o nome":             {Filtro{Busca: "D"}, "dbca"},
	} {
		filtro, erro := caso.filtro.Validar()
		if erro != nil {
			t.Fatalf("%s: %v", nome, erro)
		}
		if obtido := enderecos(Listar(catalogo(), filtro, configuracao.Padrao())); obtido != caso.esperado {
			t.Errorf("%s: %q, esperava %q", nome, obtido, caso.esperado)
		}
	}
}

func TestOpcoesDoFiltro(t *testing.T) {
	filtro, _ := Filtro{Departamento: "stencils", Subdepartamento: "centro", Marca: "nenhuma"}.Validar()
	opcoes := Listar(catalogo(), filtro, configuracao.Padrao()).Opcoes
	// Os tipos ignoram o escolhido, e as marcas ignoram o próprio filtro, para dar para trocar.
	if len(opcoes.Tipos) != 2 || opcoes.Tipos[0] != (Opcao{Valor: "baby", Quantidade: 2}) || opcoes.Tipos[1].Quantidade != 1 {
		t.Errorf("tipos %+v", opcoes.Tipos)
	}
	if len(opcoes.Marcas) != 1 || opcoes.Marcas[0].Quantidade != 1 {
		t.Errorf("marcas %+v", opcoes.Marcas)
	}
}

func TestResumo(t *testing.T) {
	regras := configuracao.Padrao()
	esgotado := catalogo()[0].Resumir(regras)
	if !esgotado.SemEstoque || esgotado.Novo || esgotado.Parcelamento.Vezes != 1 {
		t.Errorf("%+v", esgotado)
	}
	if novo := catalogo()[2].Resumir(regras); !novo.Novo || novo.SemEstoque {
		t.Errorf("%+v", novo)
	}
}

func TestDetalheRelacionaSoOQueDaParaComprar(t *testing.T) {
	todos := catalogo()
	detalhe := Detalhar(todos[1], map[string]int{"": -1}, todos, configuracao.Padrao())
	var relacionados []string
	for _, resumo := range detalhe.Relacionados {
		relacionados = append(relacionados, resumo.Endereco)
	}
	if strings.Join(relacionados, "") != "cd" {
		t.Errorf("relacionados %v", relacionados)
	}
	if detalhe.Opcoes[0].Disponivel != 0 {
		t.Error("estoque negativo não pode aparecer")
	}
}

func TestValidarRecusa(t *testing.T) {
	for _, filtro := range []Filtro{
		{Ordem: "x"}, {Paginas: 51}, {Busca: strings.Repeat("a", 101)}, {Subdepartamento: "baby"},
		{Preco: "20"}, {Preco: "-20"}, {Preco: "20-20"}, {Preco: "a-b"}, {Preco: "0-99999999999999"},
	} {
		if _, erro := filtro.Validar(); erro == nil {
			t.Errorf("aceitou %+v", filtro)
		}
	}
}
