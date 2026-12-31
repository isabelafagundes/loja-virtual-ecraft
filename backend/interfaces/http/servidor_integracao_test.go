package http

import (
	"bytes"
	"context"
	"ecraft/backend/infrastructure/service"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func iniciar(t *testing.T, rotas *http.ServeMux, opcoes Opcoes) string {
	t.Helper()
	servidor := httptest.NewServer(proteger(rotas, opcoes))
	t.Cleanup(servidor.Close)
	return servidor.URL
}

func chamar(t *testing.T, metodo, endereco string) (*http.Response, map[string]string) {
	t.Helper()
	requisicao, erro := http.NewRequest(metodo, endereco, nil)
	if erro != nil {
		t.Fatal(erro)
	}
	resposta, erro := http.DefaultClient.Do(requisicao)
	if erro != nil {
		t.Fatal(erro)
	}
	defer resposta.Body.Close()
	conteudo, _ := io.ReadAll(resposta.Body)
	corpo := map[string]string{}
	if erro := json.Unmarshal(conteudo, &corpo); erro != nil {
		t.Fatalf("resposta não é JSON: %s", conteudo)
	}
	return resposta, corpo
}

func TestRotasDaAPI(t *testing.T) {
	base := iniciar(t, novasRotas(opcoesDeTeste(siteDeTeste)), Opcoes{})
	casos := []struct {
		metodo, caminho string
		status          int
		campo, valor    string
	}{
		{"GET", "/api/saude", 200, "situacao", "ok"},
		{"GET", "/api/nao-existe", 404, "codigo", "ROTA_NAO_ENCONTRADA"},
		{"POST", "/api/nao-existe", 404, "codigo", "ROTA_NAO_ENCONTRADA"},
		{"DELETE", "/api/saude", 405, "codigo", "METODO_NAO_PERMITIDO"},
	}
	for _, caso := range casos {
		t.Run(caso.metodo+" "+caso.caminho, func(t *testing.T) {
			resposta, corpo := chamar(t, caso.metodo, base+caso.caminho)
			if resposta.StatusCode != caso.status || corpo[caso.campo] != caso.valor {
				t.Errorf("status %d, corpo %v", resposta.StatusCode, corpo)
			}
			if caso.status == 405 && resposta.Header.Get("Allow") != "GET" {
				t.Errorf("Allow: %q", resposta.Header.Get("Allow"))
			}
			if resposta.Header.Get("Content-Security-Policy") == "" || resposta.Header.Get("X-Content-Type-Options") != "nosniff" {
				t.Error("faltam cabeçalhos de segurança")
			}
		})
	}
}

func TestHSTSSoComHTTPS(t *testing.T) {
	for _, ligado := range []bool{true, false} {
		resposta, _ := chamar(t, "GET", iniciar(t, novasRotas(opcoesDeTeste(siteDeTeste)), Opcoes{SomenteHTTPS: ligado})+"/api/saude")
		if tem := resposta.Header.Get("Strict-Transport-Security") != ""; tem != ligado {
			t.Errorf("SomenteHTTPS=%v, cabeçalho presente=%v", ligado, tem)
		}
	}
}

func TestPanicoERegistroNaoVazamDados(t *testing.T) {
	var registro bytes.Buffer
	anterior := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&registro, nil)))
	t.Cleanup(func() { slog.SetDefault(anterior) })

	rotas := novasRotas(opcoesDeTeste(siteDeTeste))
	rotas.HandleFunc("GET /api/pedido/{codigo}", func(http.ResponseWriter, *http.Request) { panic("detalhe interno") })
	servidor := httptest.NewServer(proteger(rotas, Opcoes{}))
	resposta, corpo := chamar(t, "GET", servidor.URL+"/api/pedido/codigo-secreto?email=maria@exemplo.com")
	servidor.Close() // espera o atendimento terminar antes de ler o registro

	if resposta.StatusCode != 500 || strings.Contains(corpo["mensagem"], "detalhe") {
		t.Errorf("status %d, corpo %v", resposta.StatusCode, corpo)
	}
	if texto := registro.String(); strings.Contains(texto, "codigo-secreto") || strings.Contains(texto, "maria@") {
		t.Errorf("registro com dado pessoal ou secreto: %s", texto)
	} else if !strings.Contains(texto, "status=500") {
		t.Errorf("acesso não registrado: %s", texto)
	}
}

func opcoesDeTeste(site fs.FS) Opcoes {
	vitrine := vitrineDeTeste()
	return Opcoes{Site: site, Saude: func(context.Context) error { return nil }, Vitrine: vitrine, Carrinho: carrinhoDeTeste(vitrine, &service.FreteMockService{})}
}

func TestSaudeSemBanco(t *testing.T) {
	opcoes := opcoesDeTeste(siteDeTeste)
	opcoes.Saude = func(context.Context) error { return errors.New("senha secreta") }
	gravador := httptest.NewRecorder()
	novasRotas(opcoes).ServeHTTP(gravador, httptest.NewRequest("GET", "/api/saude", nil))
	if gravador.Code != http.StatusServiceUnavailable || strings.Contains(gravador.Body.String(), "secreta") {
		t.Errorf("%d %s", gravador.Code, gravador.Body)
	}
}
