package http

import (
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
