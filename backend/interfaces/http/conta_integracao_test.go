package http

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"ecraft/backend/application/component"
	"ecraft/backend/domain/carrinho"
	"ecraft/backend/domain/cliente"
)

// navegador guarda os cookies, como o de uma cliente.
type navegador struct {
	t       *testing.T
	rotas   http.Handler
	cookies map[string]*http.Cookie
}

func abrirNavegador(t *testing.T, rotas http.Handler) *navegador {
	return &navegador{t: t, rotas: rotas, cookies: map[string]*http.Cookie{}}
}

func (n *navegador) pedir(metodo, endereco string, corpo any, status int, destino any) string {
	n.t.Helper()
	var envio io.Reader
	if corpo != nil {
		envio = strings.NewReader(emJSON(n.t, corpo))
	}
	requisicao := httptest.NewRequest(metodo, endereco, envio)
	for _, guardado := range n.cookies {
		requisicao.AddCookie(guardado)
	}
	gravador := httptest.NewRecorder()
	n.rotas.ServeHTTP(gravador, requisicao)
	texto := gravador.Body.String()
	if gravador.Code != status {
		n.t.Fatalf("%s %s: %d, esperava %d: %s", metodo, endereco, gravador.Code, status, texto)
	}
	for _, novo := range gravador.Result().Cookies() {
		if !novo.HttpOnly || novo.SameSite != http.SameSiteLaxMode || novo.Path != "/" {
			n.t.Errorf("cookie sem proteção: %v", novo)
		}
		if novo.MaxAge < 0 {
			delete(n.cookies, novo.Name)
		} else {
			n.cookies[novo.Name] = novo
		}
	}
	if destino != nil {
		if erro := json.Unmarshal([]byte(texto), destino); erro != nil {
			n.t.Fatalf("%v: %s", erro, texto)
		}
	}
	return texto
}

func (n *navegador) pedirLink(email, volta string) string {
	n.t.Helper()
	var resposta struct{ LinkSimulado string }
	n.pedir("POST", "/api/conta/link", map[string]string{"email": email, "volta": volta}, 200, &resposta)
	return strings.TrimPrefix(resposta.LinkSimulado, "/entrar/")
}

func (n *navegador) entrar(email string, itens ...carrinho.Item) component.Entrada {
	n.t.Helper()
	var entrada component.Entrada
	n.pedir("POST", "/api/conta/entrar", map[string]any{"codigo": n.pedirLink(email, ""), "itens": itens}, 200, &entrada)
	return entrada
}

func (n *navegador) sessao() component.ResumoSessao {
	n.t.Helper()
	var sessao component.ResumoSessao
	n.pedir("GET", "/api/conta/sessao", nil, 200, &sessao)
	return sessao
}

func TestEntrarPorLink(t *testing.T) {
	c, contexto := abrirCaixa(t), context.Background()
	entrada := &caixaDeEntrada{}
	c.opcoes.Conta.Email, c.opcoes.Conta.Agora = entrada, func() time.Time { return c.agora }
	c.rotas = novasRotas(c.opcoes)
	maria := abrirNavegador(t, c.rotas)
	if maria.sessao().Entrou {
		t.Fatal("a visitante não entrou")
	}

	codigo := maria.pedirLink("Maria@exemplo.com", "/produto/cisnes")
	var feito component.Entrada
	corpo := map[string]any{"codigo": codigo, "itens": []carrinho.Item{{SKU: c.sku, Quantidade: 2}}}
	maria.pedir("POST", "/api/conta/entrar", corpo, 200, &feito)
	if feito.Volta != "/produto/cisnes" || !feito.Sessao.Entrou || feito.Sessao.Email != "maria@exemplo.com" || len(feito.Sessao.Carrinho) != 1 || !maria.sessao().Entrou {
		t.Errorf("%+v", feito)
	}
	if len(entrada.chaves) != 1 || strings.Contains(entrada.chaves[0], codigo) {
		t.Errorf("e-mails: %v", entrada.chaves)
	}

	t.Run("reutilizado, vencido e adulterado são recusados igual", func(t *testing.T) {
		outra := abrirNavegador(t, c.rotas)
		repetido := outra.pedir("POST", "/api/conta/entrar", corpo, 422, nil)
		vencido := outra.pedirLink("maria@exemplo.com", "")
		c.agora = c.agora.Add(time.Hour)
		recusas := []string{
			outra.pedir("POST", "/api/conta/entrar", map[string]string{"codigo": vencido}, 422, nil),
			outra.pedir("POST", "/api/conta/entrar", map[string]string{"codigo": vencido[:25] + "A"}, 422, nil),
			outra.pedir("POST", "/api/conta/entrar", map[string]string{"codigo": ""}, 422, nil),
			outra.pedir("POST", "/api/conta/entrar", map[string]string{"codigo": cliente.Embaralhar(codigo)}, 422, nil),
		}
		for _, recusa := range recusas {
			if recusa != repetido {
				t.Errorf("%s diferente de %s", recusa, repetido)
			}
		}
		if outra.sessao().Entrou {
			t.Error("entrou com link recusado")
		}
	})
	t.Run("o mesmo link em dois lugares ao mesmo tempo entra uma vez", func(t *testing.T) {
		codigo := maria.pedirLink("maria@exemplo.com", "")
		var espera sync.WaitGroup
		status := make([]int, 8)
		for posicao := range status {
			espera.Go(func() {
				gravador := httptest.NewRecorder()
				c.rotas.ServeHTTP(gravador, httptest.NewRequest("POST", "/api/conta/entrar", strings.NewReader(`{"codigo":"`+codigo+`"}`)))
				status[posicao] = gravador.Code
			})
		}
		espera.Wait()
		entraram := 0
		for _, um := range status {
			if um == 200 {
				entraram++
			}
		}
		if entraram != 1 {
			t.Errorf("%v", status)
		}
	})
	t.Run("a resposta não diz se a conta existe", func(t *testing.T) {
		c.opcoes.Conta.Simulado = false
		defer func() { c.opcoes.Conta.Simulado = true }()
		visitante := abrirNavegador(t, c.rotas)
		tem := visitante.pedir("POST", "/api/conta/link", map[string]string{"email": "maria@exemplo.com"}, 200, nil)
		naoTem := visitante.pedir("POST", "/api/conta/link", map[string]string{"email": "ninguem@exemplo.com"}, 200, nil)
		if tem != naoTem || tem != "{}" {
			t.Errorf("%s e %s", tem, naoTem)
		}
	})
	t.Run("e-mail errado diz o campo, e fora do ar é avisado", func(t *testing.T) {
		if texto := maria.pedir("POST", "/api/conta/link", map[string]string{"email": "maria"}, 422, nil); !strings.Contains(texto, `"campo":"email"`) {
			t.Error(texto)
		}
		entrada.quebrados = "Seu link"
		maria.pedir("POST", "/api/conta/link", map[string]string{"email": "outra@exemplo.com"}, 503, nil)
		entrada.quebrados = ""
	})
	t.Run("sair encerra a sessão de verdade", func(t *testing.T) {
		copia := abrirNavegador(t, c.rotas)
		for nome, guardado := range maria.cookies {
			copia.cookies[nome] = guardado
		}
		maria.pedir("POST", "/api/conta/sair", nil, 204, nil)
		if len(maria.cookies) != 0 || copia.sessao().Entrou {
			t.Error("a sessão continuou valendo")
		}
		copia.pedir("PUT", "/api/conta/carrinho", carrinho.Dados{}, 401, nil)
	})
	t.Run("a sessão vence e a limpeza apaga o que venceu", func(t *testing.T) {
		maria.entrar("maria@exemplo.com")
		c.agora = c.agora.Add(cliente.DuracaoDaSessao)
		if maria.sessao().Entrou {
			t.Error("a sessão vencida ainda vale")
		}
		if erro := c.opcoes.Conta.Limpar(contexto); erro != nil {
			t.Fatal(erro)
		}
		var sobraram int
		if erro := c.banco.QueryRow("SELECT (SELECT COUNT(*) FROM sessao) + (SELECT COUNT(*) FROM acesso)").Scan(&sobraram); erro != nil || sobraram != 0 {
			t.Errorf("%d %v", sobraram, erro)
		}
	})
}

func TestCarrinhoSeJuntaAoEntrar(t *testing.T) {
	_, rotas := lojaMySQL(t)
	emCasa, naRua, outra := abrirNavegador(t, rotas), abrirNavegador(t, rotas), abrirNavegador(t, rotas)
	emCasa.entrar("maria@exemplo.com", carrinho.Item{SKU: "A", Quantidade: 2})
	juntos := naRua.entrar("maria@exemplo.com", carrinho.Item{SKU: "a", Quantidade: 3}, carrinho.Item{SKU: "B", Quantidade: 1}).Sessao.Carrinho
	if len(juntos) != 2 || juntos[0].Quantidade != 3 || juntos[1].SKU != "B" {
		t.Errorf("%+v", juntos)
	}
	naRua.pedir("PUT", "/api/conta/carrinho", carrinho.Dados{Itens: []carrinho.Item{{SKU: "C", Quantidade: 1}}}, 204, nil)
	if visto := emCasa.sessao().Carrinho; len(visto) != 1 || visto[0].SKU != "C" {
		t.Errorf("%+v", visto)
	}
	// O de uma cliente nunca aparece para outra, e um carrinho estragado não impede de entrar.
	if visto := outra.entrar("joana@exemplo.com", carrinho.Item{SKU: "X", Quantidade: -1}).Sessao.Carrinho; len(visto) != 0 {
		t.Errorf("%+v", visto)
	}
	naRua.pedir("PUT", "/api/conta/carrinho", carrinho.Dados{Itens: []carrinho.Item{{SKU: "C", Quantidade: 0}}}, 422, nil)
}

func TestEntrarPeloGoogle(t *testing.T) {
	_, rotas := lojaMySQL(t)
	maria := abrirNavegador(t, rotas)
	ir := func(n *navegador) string {
		var resposta struct{ Endereco string }
		n.pedir("POST", "/api/conta/google", map[string]string{"volta": "/carrinho"}, 200, &resposta)
		return strings.TrimPrefix(resposta.Endereco, "/google-simulado?state=")
	}
	escolher := func() string {
		var resposta struct{ Codigo string }
		maria.pedir("POST", "/api/simulacao/google", map[string]string{"nome": "Maria Exemplo", "email": "Maria@exemplo.com"}, 200, &resposta)
		return resposta.Codigo
	}
	estado, codigo := ir(maria), escolher()

	// Quem não começou neste navegador não entra, nem com tudo certo.
	abrirNavegador(t, rotas).pedir("POST", "/api/conta/google/entrar", map[string]string{"codigo": codigo, "estado": estado}, 422, nil)
	maria.pedir("POST", "/api/conta/google/entrar", map[string]string{"codigo": codigo, "estado": "outro"}, 422, nil)

	var entrada component.Entrada
	maria.pedir("POST", "/api/conta/google/entrar", map[string]string{"codigo": codigo, "estado": estado}, 200, &entrada)
	if entrada.Volta != "/carrinho" || entrada.Sessao.Nome != "Maria Exemplo" || entrada.Sessao.Email != "maria@exemplo.com" {
		t.Errorf("%+v", entrada)
	}
	// O código do Google serve uma vez.
	outroEstado := ir(maria)
	maria.pedir("POST", "/api/conta/google/entrar", map[string]string{"codigo": codigo, "estado": outroEstado}, 422, nil)
	// Pelo link, ela cai na mesma conta.
	if pelaOutra := abrirNavegador(t, rotas).entrar("maria@exemplo.com"); pelaOutra.Sessao.Nome != "Maria Exemplo" {
		t.Errorf("%+v", pelaOutra)
	}
}

func TestLimiteDeTentativasParaEntrar(t *testing.T) {
	banco, _ := lojaMySQL(t)
	opcoes := opcoesMySQL(banco)
	visitante := abrirNavegador(t, novasRotas(opcoes))
	for range 5 {
		visitante.pedirLink("maria@exemplo.com", "")
	}
	visitante.pedir("POST", "/api/conta/link", map[string]string{"email": "MARIA@exemplo.com"}, 429, nil)
	visitante.pedirLink("joana@exemplo.com", "")
	opcoes.Conta.TentativasPorVisitante = 8
	visitante.pedir("POST", "/api/conta/entrar", map[string]string{"codigo": "chute"}, 422, nil)
	visitante.pedir("POST", "/api/conta/entrar", map[string]string{"codigo": "chute"}, 429, nil)
}

func TestOutroSiteNaoMexeNaConta(t *testing.T) {
	_, rotas := lojaMySQL(t)
	loja := proteger(rotas, Opcoes{SomenteHTTPS: true})
	for origem, status := range map[string]int{"cross-site": 403, "same-site": 403, "same-origin": 204} {
		requisicao := httptest.NewRequest("POST", "/api/conta/sair", nil)
		requisicao.Header.Set("Sec-Fetch-Site", origem)
		gravador := httptest.NewRecorder()
		loja.ServeHTTP(gravador, requisicao)
		if gravador.Code != status {
			t.Errorf("%s: %d %s", origem, gravador.Code, gravador.Body)
		}
	}
}

func TestCookieSoPorHTTPS(t *testing.T) {
	gravador := httptest.NewRecorder()
	biscoitos{somenteHTTPS: true}.gravar(gravador, cookieDaSessao, "x", time.Hour)
	if texto := gravador.Header().Get("Set-Cookie"); !strings.HasPrefix(texto, "__Host-ecraft_sessao=x") || !strings.Contains(texto, "Secure") || !strings.Contains(texto, "HttpOnly") {
		t.Error(texto)
	}
}
