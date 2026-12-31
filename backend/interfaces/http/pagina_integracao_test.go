package http

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"ecraft/backend/domain/produto"
	"ecraft/backend/infrastructure/repo"
)

func TestPaginasParaOGoogle(t *testing.T) {
	contexto := context.Background()
	banco, _ := lojaMySQL(t)
	produtos, departamentos, estoques := repo.NovoProdutoMySQLRepo(banco), repo.NovoDepartamentoMySQLRepo(banco), repo.NovoEstoqueMySQLRepo(banco)
	if erro := repo.CarregarExemplo(contexto, time.Now(), departamentos, produtos, estoques); erro != nil {
		t.Fatal(erro)
	}
	opcoes := opcoesMySQL(banco)
	opcoes.EnderecoDaLoja = "https://loja.teste/"
	opcoes.Site = fstest.MapFS{
		"index.html":                    {Data: []byte("<head><title>eCraft</title></head><div id=raiz></div>")},
		"fotos/stencil-cisnes.webp":     {Data: []byte("grande")},
		"fotos/previa/a b.jpg":          {Data: []byte("jpeg")},
		"fotos/pequenas/com-copia.webp": {Data: []byte("pequena")},
	}
	rotas := novasRotas(opcoes)
	abrir := func(t *testing.T, caminho string, status int, trechos ...string) string {
		t.Helper()
		gravador := httptest.NewRecorder()
		rotas.ServeHTTP(gravador, httptest.NewRequest("GET", caminho, nil))
		corpo := gravador.Body.String()
		if gravador.Code != status {
			t.Fatalf("%s: status %d, esperava %d", caminho, gravador.Code, status)
		}
		for _, trecho := range trechos {
			if !strings.Contains(corpo, trecho) {
				t.Errorf("%s: faltou %q em\n%s", caminho, trecho, corpo)
			}
		}
		return corpo
	}

	t.Run("produto", func(t *testing.T) {
		corpo := abrir(t, "/produto/cisnes?origem=zap", 200, "<title>Stencil Cisnes — eCraft</title>", `<div id=raiz>`,
			`<link rel="canonical" href="https://loja.teste/produto/cisnes" />`, `property="og:image" content="https://loja.teste/fotos/stencil-cisnes.webp"`,
			`property="og:type" content="product"`, `R$ 15,90`)
		if strings.Count(corpo, "<title>") != 1 || strings.Contains(corpo, "noindex") {
			t.Error(corpo)
		}
		dados := lerDadosEstruturados(t, corpo)
		ofertas := dados["offers"].([]any)
		oferta := ofertas[0].(map[string]any)
		if dados["@type"] != "Product" || dados["name"] != "Stencil Cisnes" || oferta["price"] != "15.90" || oferta["priceCurrency"] != "BRL" || oferta["availability"] != "https://schema.org/InStock" {
			t.Errorf("%+v", dados)
		}
	})
	t.Run("departamentos e páginas fixas", func(t *testing.T) {
		abrir(t, "/", 200, "<title>eCraft — Stencils e Pintura</title>", `href="https://loja.teste/"`)
		abrir(t, "/departamento/stencils", 200, "<title>Stencils — eCraft</title>", `href="https://loja.teste/departamento/stencils"`)
		abrir(t, "/departamento/stencils/baby/", 200, "<title>Baby — eCraft</title>")
		abrir(t, "/saldao?ordem=menor", 200, "<title>Saldão — eCraft</title>", `href="https://loja.teste/saldao"`)
	})
	t.Run("o que não existe responde 404 e fica fora do Google", func(t *testing.T) {
		for _, caminho := range []string{"/produto/nada", "/produto", "/departamento/nada", "/departamento/stencils/nada", "/xyz", "/produto/cisnes/outro"} {
			abrir(t, caminho, 404, "<title>Página não encontrada — eCraft</title>", `content="noindex"`, `<div id=raiz>`)
		}
	})
	t.Run("páginas de cada cliente ficam fora do Google", func(t *testing.T) {
		for _, caminho := range []string{"/carrinho", "/busca?q=flores", "/compra/entrega", "/pedido/segredo"} {
			if corpo := abrir(t, caminho, 200, `content="noindex"`); strings.Contains(corpo, "segredo") || strings.Contains(corpo, "canonical") {
				t.Error(corpo)
			}
		}
	})
	t.Run("texto malicioso não vira código", func(t *testing.T) {
		item, erro := produtos.ObterPorEndereco(contexto, "orquideas")
		if erro != nil {
			t.Fatal(erro)
		}
		dados := item.Dados()
		dados.Nome, dados.Descricao, dados.Marca = `"><script>alert(1)</script>`, `</script><img src=x onerror=alert(2)>`, `</script>`
		dados.Fotos[0].Arquivo = "a b.webp"
		if erro := produtos.Salvar(contexto, produto.CarregarProduto(dados)); erro != nil {
			t.Fatal(erro)
		}
		corpo := abrir(t, "/produto/orquideas", 200, "https://loja.teste/fotos/previa/a%20b.jpg")
		if strings.Contains(corpo, "<script>") || strings.Contains(corpo, "<img") || strings.Count(corpo, "</script>") != 1 {
			t.Error(corpo)
		}
		if lido := lerDadosEstruturados(t, corpo); lido["name"] != dados.Nome {
			t.Errorf("%+v", lido)
		}
	})
	t.Run("mapa e robôs", func(t *testing.T) {
		abrir(t, "/robots.txt", 200, "Sitemap: https://loja.teste/sitemap.xml")
		item, erro := produtos.ObterPorEndereco(contexto, "flores-do-campo")
		if erro != nil {
			t.Fatal(erro)
		}
		item.Arquivar()
		if erro := produtos.Salvar(contexto, item); erro != nil {
			t.Fatal(erro)
		}
		corpo := abrir(t, "/sitemap.xml", 200, "<loc>https://loja.teste/produto/cisnes</loc>", "<loc>https://loja.teste/departamento/stencils/baby</loc>")
		if strings.Contains(corpo, "flores-do-campo") || strings.Contains(corpo, "carrinho") {
			t.Error(corpo)
		}
		abrir(t, "/produto/flores-do-campo", 404)
	})
	t.Run("foto pequena, com a grande no lugar se faltar", func(t *testing.T) {
		abrir(t, "/fotos/pequenas/com-copia.webp", 200, "pequena")
		abrir(t, "/fotos/pequenas/stencil-cisnes.webp", 200, "grande")
		abrir(t, "/fotos/pequenas/nada.webp", 404)
	})
	t.Run("sem banco, a tela abre e pede para o Google voltar", func(t *testing.T) {
		banco.Close()
		abrir(t, "/produto/cisnes", http.StatusServiceUnavailable, `content="noindex"`, `<div id=raiz>`)
	})
}

func lerDadosEstruturados(t *testing.T, corpo string) map[string]any {
	t.Helper()
	_, resto, _ := strings.Cut(corpo, `<script type="application/ld+json">`)
	texto, _, _ := strings.Cut(resto, "</script>")
	dados := map[string]any{}
	if erro := json.Unmarshal([]byte(texto), &dados); erro != nil {
		t.Fatalf("%v em %s", erro, texto)
	}
	return dados
}
