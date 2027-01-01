package http

import (
	"compress/gzip"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
)

var siteDeTeste = fstest.MapFS{
	"index.html":       {Data: []byte("<title>loja</title>")},
	"favicon.svg":      {Data: []byte("<svg/>")},
	"assets/loja-1.js": {Data: []byte("codigo()")},
}

func TestEntregarSite(t *testing.T) {
	casos := []struct {
		caminho, contem, cache string
		status                 int
	}{
		{"/", "<title>", "no-cache", 200},
		{"/index.html", "<title>", "no-cache", 200},
		{"/carrinho", "noindex", "no-cache", 200},
		{"/produto/nao-existe", "<title>Página não encontrada", "no-cache", 404},
		{"/produto/a/b", "noindex", "no-cache", 404},
		{"/assets", "<title>", "no-cache", 404},
		{"/favicon.svg", "<svg", "", 200},
		{"/assets/loja-1.js", "codigo()", "public, max-age=31536000, immutable", 200},
		{"/assets/versao-antiga.js", "404", "", 404},
	}
	for _, caso := range casos {
		t.Run(caso.caminho, func(t *testing.T) {
			gravador := httptest.NewRecorder()
			novasRotas(opcoesDeTeste(siteDeTeste)).ServeHTTP(gravador, httptest.NewRequest("GET", caso.caminho, nil))
			if gravador.Code != caso.status || !strings.Contains(gravador.Body.String(), caso.contem) {
				t.Errorf("status %d, corpo %q", gravador.Code, gravador.Body)
			}
			if obtido := gravador.Header().Get("Cache-Control"); obtido != caso.cache {
				t.Errorf("Cache-Control: %q", obtido)
			}
		})
	}
}

func TestCodigoCompactado(t *testing.T) {
	codigo := strings.Repeat("codigo()", 1000)
	rotas := novasRotas(opcoesDeTeste(fstest.MapFS{"index.html": siteDeTeste["index.html"], "assets/loja-1.js": {Data: []byte(codigo)}, "assets/foto.webp": {Data: []byte(codigo)}}))
	abrir := func(caminho, aceita string) *httptest.ResponseRecorder {
		requisicao := httptest.NewRequest("GET", caminho, nil)
		requisicao.Header.Set("Accept-Encoding", aceita)
		gravador := httptest.NewRecorder()
		rotas.ServeHTTP(gravador, requisicao)
		return gravador
	}
	for range 2 {
		resposta := abrir("/assets/loja-1.js", "br, gzip")
		cabecalho := resposta.Header()
		if cabecalho.Get("Content-Encoding") != "gzip" || !strings.HasPrefix(cabecalho.Get("Content-Type"), "text/javascript") || cabecalho.Get("Vary") != "Accept-Encoding" || resposta.Body.Len() > 1000 {
			t.Fatal(cabecalho, resposta.Body.Len())
		}
		leitor, erro := gzip.NewReader(resposta.Body)
		if erro != nil {
			t.Fatal(erro)
		}
		if lido, erro := io.ReadAll(leitor); erro != nil || string(lido) != codigo {
			t.Fatal(len(lido), erro)
		}
	}
	for _, resposta := range []*httptest.ResponseRecorder{abrir("/assets/loja-1.js", ""), abrir("/assets/foto.webp", "gzip")} {
		if resposta.Header().Get("Content-Encoding") != "" || resposta.Body.String() != codigo {
			t.Error(resposta.Header())
		}
	}
}

func TestSiteNaoEntregaArquivoDeForaDaPasta(t *testing.T) {
	raiz := t.TempDir()
	pasta := filepath.Join(raiz, "site")
	if erro := os.Mkdir(pasta, 0o700); erro != nil {
		t.Fatal(erro)
	}
	for nome, conteudo := range map[string]string{filepath.Join(raiz, "segredo.txt"): "senha", filepath.Join(pasta, "index.html"): "loja"} {
		if erro := os.WriteFile(nome, []byte(conteudo), 0o600); erro != nil {
			t.Fatal(erro)
		}
	}
	servidor := httptest.NewServer(novasRotas(opcoesDeTeste(os.DirFS(pasta))))
	defer servidor.Close()
	for _, caminho := range []string{"/../segredo.txt", "/%2e%2e/segredo.txt", "/..%5csegredo.txt", "/assets/..%2f..%2fsegredo.txt"} {
		resposta, erro := http.Get(servidor.URL + caminho)
		if erro != nil {
			t.Fatal(erro)
		}
		corpo, _ := io.ReadAll(resposta.Body)
		resposta.Body.Close()
		if strings.Contains(string(corpo), "senha") {
			t.Errorf("%s entregou arquivo de fora da pasta", caminho)
		}
	}
}

func TestSiteSoAceitaLeitura(t *testing.T) {
	gravador := httptest.NewRecorder()
	novasRotas(opcoesDeTeste(siteDeTeste)).ServeHTTP(gravador, httptest.NewRequest("POST", "/", nil))
	if gravador.Code != http.StatusMethodNotAllowed || gravador.Header().Get("Allow") != "GET, HEAD" {
		t.Errorf("status %d, Allow %q", gravador.Code, gravador.Header().Get("Allow"))
	}
}

func TestSiteNaoCompilado(t *testing.T) {
	gravador := httptest.NewRecorder()
	novasRotas(opcoesDeTeste(fstest.MapFS{})).ServeHTTP(gravador, httptest.NewRequest("GET", "/", nil))
	if gravador.Code != http.StatusServiceUnavailable {
		t.Errorf("status %d", gravador.Code)
	}
}
