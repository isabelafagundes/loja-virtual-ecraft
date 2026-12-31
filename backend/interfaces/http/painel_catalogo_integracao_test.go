package http

import (
	"bytes"
	"encoding/json"
	"image"
	"image/png"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"ecraft/backend/application/component"
	"ecraft/backend/domain/departamento"
	"ecraft/backend/domain/produto"
	"ecraft/backend/infrastructure/service"
)

// abrirCadastro entra no painel com as fotos numa pasta do teste.
func abrirCadastro(t *testing.T) (*caixa, *navegador) {
	t.Helper()
	c := abrirCaixa(t)
	pasta := t.TempDir()
	c.opcoes.Painel.Fotos.(*service.FotoLocalService).Pasta = pasta
	c.opcoes.Site = service.SiteComFotos{Site: siteDeTeste, Pasta: pasta}
	c.rotas = novasRotas(c.opcoes)
	return c, abrirPainel(t, c)
}

func (n *navegador) enviarFoto(conteudo []byte, status int, destino any) string {
	n.t.Helper()
	requisicao := httptest.NewRequest("POST", "/api/painel/fotos", bytes.NewReader(conteudo))
	for _, guardado := range n.cookies {
		requisicao.AddCookie(guardado)
	}
	// O nome do arquivo não é lido em lugar nenhum.
	requisicao.Header.Set("Content-Disposition", `attachment; filename="../../index.html"`)
	gravador := httptest.NewRecorder()
	n.rotas.ServeHTTP(gravador, requisicao)
	if gravador.Code != status {
		n.t.Fatalf("%d, esperava %d: %s", gravador.Code, status, gravador.Body)
	}
	if destino != nil {
		if erro := json.Unmarshal(gravador.Body.Bytes(), destino); erro != nil {
			n.t.Fatal(erro)
		}
	}
	return gravador.Body.String()
}

func novoCadastro(codigo string) map[string]any {
	return map[string]any{
		"produto": map[string]any{
			"codigo": codigo, "nome": "Stencil Coração", "descricao": "Lindo", "departamentos": []string{"stencils"}, "rotuloOpcao": "Tamanho",
			"variacoes": []map[string]any{
				{"sku": codigo + "-1", "opcao": "Pequeno", "precoCentavos": 1990, "pesoGramas": 50, "larguraMm": 200, "alturaMm": 5, "comprimentoMm": 200},
				{"sku": codigo + "-2", "opcao": "Grande", "precoCentavos": 2990},
			},
		},
		"quantidades": map[string]int{codigo + "-1": 7},
	}
}

func TestCadastrarPublicarEVerNaLoja(t *testing.T) {
	_, ana := abrirCadastro(t)
	var foto produto.Foto
	var saida bytes.Buffer
	if erro := png.Encode(&saida, image.NewGray(image.Rect(0, 0, 900, 900))); erro != nil {
		t.Fatal(erro)
	}
	ana.enviarFoto(saida.Bytes(), 200, &foto)

	var salvo component.ProdutoDoPainel
	ana.pedir("POST", "/api/painel/produtos", novoCadastro("NV-1"), 200, &salvo)
	if salvo.Produto.Situacao != produto.Rascunho || salvo.Produto.Endereco != "stencil-coracao" || salvo.Produto.Versao != 1 || salvo.Disponiveis["NV-1-1"] != 7 || len(salvo.Pendencias) != 2 {
		t.Fatalf("%+v", salvo)
	}
	caminho := "/api/painel/produtos/" + salvo.Produto.ID
	situacao := func(nova string) map[string]any {
		return map[string]any{"situacao": nova, "versao": salvo.Produto.Versao}
	}
	corpo := ana.pedir("PUT", caminho+"/situacao", situacao("publicado"), 422, nil)
	if !strings.Contains(corpo, "pelo menos uma foto; peso e medidas de NV-1-2") {
		t.Error(corpo)
	}
	ana.pedir("GET", "/api/produtos/stencil-coracao", nil, 404, nil)

	completo := salvo.Produto
	completo.Fotos = []produto.Foto{{Arquivo: foto.Arquivo, Descricao: "Coração"}}
	completo.Variacoes[1].PesoGramas, completo.Variacoes[1].LarguraMM, completo.Variacoes[1].AlturaMM, completo.Variacoes[1].ComprimentoMM = 80, 300, 5, 300
	// Quem já tem estoque não muda por aqui.
	ana.pedir("PUT", caminho, map[string]any{"produto": completo, "quantidades": map[string]int{"NV-1-1": 99}}, 200, &salvo)
	if salvo.Disponiveis["NV-1-1"] != 7 {
		t.Errorf("%+v", salvo.Disponiveis)
	}
	ana.pedir("PUT", caminho+"/situacao", situacao("publicado"), 200, &salvo)
	if na := ana.pedir("GET", "/api/produtos/stencil-coracao", nil, 200, nil); !strings.Contains(na, foto.Arquivo) {
		t.Error(na)
	}
	for _, pasta := range []string{"", "pequenas/", "previa/"} {
		gravador := httptest.NewRecorder()
		ana.rotas.ServeHTTP(gravador, httptest.NewRequest("GET", "/fotos/"+pasta+foto.Arquivo, nil))
		if gravador.Code != 200 || gravador.Header().Get("Content-Type") != "image/jpeg" || !strings.Contains(gravador.Header().Get("Cache-Control"), "immutable") {
			t.Errorf("%s: %d %v", pasta, gravador.Code, gravador.Header())
		}
	}

	// Um segundo com o mesmo nome ganha outro endereço, e o mesmo código é recusado.
	var segundo component.ProdutoDoPainel
	ana.pedir("POST", "/api/painel/produtos", novoCadastro("NV-2"), 200, &segundo)
	if segundo.Produto.Endereco != "stencil-coracao-nv-2" {
		t.Error(segundo.Produto.Endereco)
	}
	ana.pedir("POST", "/api/painel/produtos", novoCadastro("NV-1"), 409, nil)

	var copia component.ProdutoDoPainel
	ana.pedir("GET", caminho+"/copia", nil, 200, &copia)
	if copia.Produto.Codigo != "NV-1-3" && copia.Produto.Codigo != "NV-1-2" || copia.Produto.ID != "" {
		t.Errorf("%+v", copia.Produto)
	}
	ana.pedir("POST", "/api/painel/produtos", map[string]any{"produto": copia.Produto}, 200, nil)

	var lista []component.ProdutoNaLista
	ana.pedir("GET", "/api/painel/produtos?q=coracao+nv-1&situacao=publicado", nil, 200, &lista)
	if len(lista) != 1 || lista[0].ID != salvo.Produto.ID {
		t.Errorf("%+v", lista)
	}
	ana.pedir("PUT", caminho+"/situacao", situacao("arquivado"), 200, &salvo)
	ana.pedir("GET", "/api/produtos/stencil-coracao", nil, 404, nil)
}

func TestDuasPessoasEditandoOMesmoProduto(t *testing.T) {
	_, ana := abrirCadastro(t)
	var salvo component.ProdutoDoPainel
	ana.pedir("POST", "/api/painel/produtos", novoCadastro("NV-1"), 200, &salvo)
	caminho := "/api/painel/produtos/" + salvo.Produto.ID
	corpo := emJSON(t, map[string]any{"produto": salvo.Produto})
	var espera sync.WaitGroup
	respostas := make(chan int, 6)
	for range 6 {
		espera.Go(func() {
			requisicao := httptest.NewRequest("PUT", caminho, strings.NewReader(corpo))
			for _, guardado := range ana.cookies {
				requisicao.AddCookie(guardado)
			}
			gravador := httptest.NewRecorder()
			ana.rotas.ServeHTTP(gravador, requisicao)
			respostas <- gravador.Code
		})
	}
	espera.Wait()
	close(respostas)
	contagem := map[int]int{}
	for status := range respostas {
		contagem[status]++
	}
	if contagem[200] != 1 || contagem[409] != 5 {
		t.Errorf("%v", contagem)
	}
	if texto := ana.pedir("PUT", caminho+"/situacao", map[string]any{"situacao": "arquivado", "versao": 1}, 409, nil); !strings.Contains(texto, "PRODUTO_MUDOU") {
		t.Error(texto)
	}
}

func TestFotoRecusada(t *testing.T) {
	_, ana := abrirCadastro(t)
	if corpo := ana.enviarFoto([]byte("<html><script>alert(1)</script>"), 422, nil); !strings.Contains(corpo, "FOTO_INVALIDA") {
		t.Error(corpo)
	}
	if corpo := ana.enviarFoto(make([]byte, tamanhoDaFoto+1), 413, nil); !strings.Contains(corpo, "10 MB") {
		t.Error(corpo)
	}
	for _, arquivo := range []string{"../index.html", "nao-existe.jpg", `..\index.html`} {
		cadastro := novoCadastro("NV-1")
		cadastro["produto"].(map[string]any)["fotos"] = []map[string]string{{"arquivo": arquivo}}
		ana.pedir("POST", "/api/painel/produtos", cadastro, 422, nil)
	}
	cadastro := novoCadastro("NV-1")
	cadastro["produto"].(map[string]any)["departamentos"] = []string{"sumiu"}
	if corpo := ana.pedir("POST", "/api/painel/produtos", cadastro, 422, nil); !strings.Contains(corpo, `"campo":"departamentos"`) {
		t.Error(corpo)
	}
}

func TestDepartamentosNoPainel(t *testing.T) {
	c, ana := abrirCadastro(t)
	var foto produto.Foto
	var saida bytes.Buffer
	_ = png.Encode(&saida, image.NewGray(image.Rect(0, 0, 50, 50)))
	ana.enviarFoto(saida.Bytes(), 200, &foto)
	novo := map[string]any{"nome": "Tecidos & Linhas", "ordem": 9, "subdepartamentos": []map[string]string{{"nome": "Algodão Cru"}}}
	if corpo := ana.pedir("POST", "/api/painel/departamentos", novo, 422, nil); !strings.Contains(corpo, `"campo":"foto"`) {
		t.Error(corpo)
	}
	novo["foto"] = foto.Arquivo
	ana.pedir("POST", "/api/painel/departamentos", novo, 204, nil)
	ana.pedir("POST", "/api/painel/departamentos", novo, 422, nil)
	var todos []departamento.Dados
	ana.pedir("GET", "/api/painel/departamentos", nil, 200, &todos)
	ultimo := todos[len(todos)-1]
	if ultimo.ID != "tecidos-linhas" || ultimo.Subdepartamentos[0].ID != "algodao-cru" {
		t.Fatalf("%+v", ultimo)
	}
	if moldura := pedir(t, c.rotas, "GET", "/api/departamentos", "", 200, nil); !strings.Contains(moldura, "tecidos-linhas") {
		t.Error(moldura)
	}
	ana.pedir("PUT", "/api/painel/departamentos/nao-existe", novo, 404, nil)
	ana.pedir("DELETE", "/api/painel/departamentos/tecidos-linhas", nil, 204, nil)
	if corpo := ana.pedir("DELETE", "/api/painel/departamentos/stencils", nil, 409, nil); !strings.Contains(corpo, "produtos estão em Stencils") {
		t.Error(corpo)
	}
	for _, dados := range todos {
		if dados.ID == "stencils" {
			dados.Subdepartamentos = nil
			if corpo := ana.pedir("PUT", "/api/painel/departamentos/stencils", dados, 409, nil); !strings.Contains(corpo, "DEPARTAMENTO_EM_USO") {
				t.Error(corpo)
			}
		}
	}
}
