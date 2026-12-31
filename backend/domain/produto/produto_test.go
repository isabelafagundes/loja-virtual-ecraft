package produto

import (
	"errors"
	"strings"
	"testing"
	"time"
)

var agora = time.Date(2026, 12, 26, 12, 0, 0, 0, time.UTC)

func validos() Dados {
	return Dados{
		ID: "1", Codigo: "ST-001", Endereco: "flores-do-campo", Nome: "Stencil Flores", Departamentos: []string{"stencils"},
		Subdepartamentos: []string{"stencils/centro"}, RotuloOpcao: "Tamanho",
		Variacoes: []Variacao{
			{SKU: "ST-001-15", Opcao: "15 x 15 cm", Preco: 1890, PesoGramas: 30, LarguraMM: 150, AlturaMM: 2, ComprimentoMM: 150},
			{SKU: "ST-001-20", Opcao: "20 x 20 cm", Preco: 2490, PesoGramas: 40, LarguraMM: 200, AlturaMM: 2, ComprimentoMM: 200, Principal: true},
		},
		Fotos: []Foto{{Arquivo: "flores.webp", Descricao: "Flores"}},
	}
}

func criar(t *testing.T, mudar func(*Dados)) *Produto {
	t.Helper()
	dados := validos()
	if mudar != nil {
		mudar(&dados)
	}
	produto, erro := CriarProduto(dados)
	if erro != nil {
		t.Fatal(erro)
	}
	return produto
}

func TestCriarProdutoRecusaDadosInvalidos(t *testing.T) {
	casos := map[string]struct {
		mudar  func(*Dados)
		trecho string
	}{
		"sem identificação":         {func(d *Dados) { d.ID = "" }, "identificação"},
		"sem código":                {func(d *Dados) { d.Codigo = "  " }, "código"},
		"sem nome":                  {func(d *Dados) { d.Nome = " " }, "nome"},
		"nome longo":                {func(d *Dados) { d.Nome = strings.Repeat("ã", 121) }, "120"},
		"endereço com acento":       {func(d *Dados) { d.Endereco = "coração" }, "endereço"},
		"sem departamento":          {func(d *Dados) { d.Departamentos = nil }, "departamento"},
		"sub de outro departamento": {func(d *Dados) { d.Subdepartamentos = []string{"canetas/x"} }, "subdepartamento"},
		"sem variação":              {func(d *Dados) { d.Variacoes = nil }, "opção"},
		"várias opções sem rótulo":  {func(d *Dados) { d.RotuloOpcao = "" }, "Cor ou Tamanho"},
		"sem SKU":                   {func(d *Dados) { d.Variacoes[0].SKU = "" }, "SKU"},
		"SKU repetido, outra caixa": {func(d *Dados) { d.Variacoes[0].SKU = "st-001-20" }, "mais de uma opção"},
		"opção sem nome":            {func(d *Dados) { d.Variacoes[0].Opcao = "" }, "nome"},
		"opção repetida":            {func(d *Dados) { d.Variacoes[0].Opcao = "20 X 20 CM" }, "mais de uma vez"},
		"preço zero":                {func(d *Dados) { d.Variacoes[0].Preco = 0 }, "preço"},
		"peso negativo":             {func(d *Dados) { d.Variacoes[0].PesoGramas = -1 }, "negativos"},
		"duas principais":           {func(d *Dados) { d.Variacoes[0].Principal = true }, "já escolhida"},
	}
	for nome, caso := range casos {
		t.Run(nome, func(t *testing.T) {
			dados := validos()
			caso.mudar(&dados)
			_, erro := CriarProduto(dados)
			var esperado ProdutoInvalido
			if !errors.As(erro, &esperado) || !strings.Contains(erro.Error(), caso.trecho) {
				t.Errorf("erro: %v", erro)
			}
		})
	}
}

func TestCriarSempreComecaComoRascunho(t *testing.T) {
	produto := criar(t, func(d *Dados) { d.Situacao = Publicado; d.PublicadoEm = agora })
	if produto.NaLoja() || !produto.Dados().PublicadoEm.IsZero() {
		t.Error("produto novo já nasceu publicado")
	}
}

func TestVariacaoUnicaDispensaRotuloENome(t *testing.T) {
	produto := criar(t, func(d *Dados) {
		d.RotuloOpcao, d.Variacoes = "", d.Variacoes[:1]
		d.Variacoes[0].Opcao = ""
	})
	if !produto.Principal().Principal || produto.Titulo() != "Stencil Flores" {
		t.Errorf("principal %+v, título %q", produto.Principal(), produto.Titulo())
	}
}

func TestTituloUsaAOpcaoPrincipal(t *testing.T) {
	if titulo := criar(t, nil).Titulo(); titulo != "Stencil Flores, 20 x 20 cm" {
		t.Error(titulo)
	}
}

func TestPublicarExplicaTudoOQueFalta(t *testing.T) {
	produto := criar(t, func(d *Dados) { d.Fotos = nil; d.Variacoes[0].PesoGramas = 0; d.Variacoes[1].AlturaMM = 0 })
	var incompleto ProdutoIncompleto
	if erro := produto.Publicar(agora); !errors.As(erro, &incompleto) || len(incompleto.Pendencias) != 3 {
		t.Fatalf("erro: %v", erro)
	}
	if produto.NaLoja() {
		t.Error("produto incompleto foi publicado")
	}
}

func TestNovidadeDuraTrintaDiasENaoRecomeca(t *testing.T) {
	produto := criar(t, nil)
	if erro := produto.Publicar(agora); erro != nil {
		t.Fatal(erro)
	}
	limite := agora.AddDate(0, 0, 30)
	if !produto.Novidade(limite.Add(-time.Second)) || produto.Novidade(limite) {
		t.Error("o prazo de novidade está errado")
	}
	produto.Despublicar()
	if produto.Novidade(agora) {
		t.Error("rascunho não é novidade")
	}
	if erro := produto.Publicar(limite); erro != nil || produto.Novidade(limite) {
		t.Error("publicar de novo recomeçou o prazo")
	}
	produto.Arquivar()
	if produto.NaLoja() {
		t.Error("arquivado continua na loja")
	}
}

func TestDadosDevolveCopia(t *testing.T) {
	produto := criar(t, nil)
	copia := produto.Dados()
	copia.Variacoes[0].Preco, copia.Departamentos[0] = 1, "outro"
	if produto.Dados().Variacoes[0].Preco != 1890 || produto.Dados().Departamentos[0] != "stencils" {
		t.Error("a cópia alterou o produto")
	}
}

func TestLimitesDeTamanho(t *testing.T) {
	base := func() Dados {
		return Dados{ID: "1", Codigo: "ST-1", Endereco: "a", Nome: "A", Departamentos: []string{"stencils"}, Variacoes: []Variacao{{SKU: "ST-1", Preco: 1}}}
	}
	if _, erro := CriarProduto(base()); erro != nil {
		t.Fatal(erro)
	}
	longo := strings.Repeat("ç", 10_001)
	for nome, mudar := range map[string]func(*Dados){
		"código": func(d *Dados) { d.Codigo = longo }, "descrição": func(d *Dados) { d.Descricao = longo }, "marca": func(d *Dados) { d.Marca = longo },
		"SKU": func(d *Dados) { d.Variacoes[0].SKU = longo }, "foto": func(d *Dados) { d.Fotos = []Foto{{Descricao: longo}} },
		"característica": func(d *Dados) { d.Caracteristicas = []Caracteristica{{Valor: longo}} },
	} {
		dados := base()
		mudar(&dados)
		if _, erro := CriarProduto(dados); erro == nil || !strings.Contains(erro.Error(), "letras") {
			t.Errorf("%s: %v", nome, erro)
		}
	}
}
