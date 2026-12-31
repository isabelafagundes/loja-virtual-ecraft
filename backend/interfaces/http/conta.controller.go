package http

import (
	"net"
	"net/http"
	"time"

	"ecraft/backend/application/component"
	"ecraft/backend/domain/carrinho"
	"ecraft/backend/domain/cliente"
)

const (
	cookieDaSessao = "ecraft_sessao"
	cookieDoGoogle = "ecraft_google"
)

// biscoitos grava os cookies da conta. O JavaScript da página não consegue ler nenhum deles.
type biscoitos struct{ somenteHTTPS bool }

// nome ganha o prefixo que faz o navegador recusar o cookie gravado por outro endereço.
func (biscoitos biscoitos) nome(nome string) string {
	if biscoitos.somenteHTTPS {
		return "__Host-" + nome
	}
	return nome
}

func (biscoitos biscoitos) ler(requisicao *http.Request, nome string) string {
	guardado, erro := requisicao.Cookie(biscoitos.nome(nome))
	if erro != nil {
		return ""
	}
	return guardado.Value
}

// gravar com duração zero apaga.
func (biscoitos biscoitos) gravar(resposta http.ResponseWriter, nome, valor string, duracao time.Duration) {
	segundos := int(duracao.Seconds())
	if segundos == 0 {
		segundos = -1
	}
	http.SetCookie(resposta, &http.Cookie{Name: biscoitos.nome(nome), Value: valor, Path: "/", MaxAge: segundos, HttpOnly: true, Secure: biscoitos.somenteHTTPS, SameSite: http.SameSiteLaxMode})
}

// visitante é o endereço de internet, para o limite de tentativas.
func visitante(requisicao *http.Request) string {
	endereco, _, erro := net.SplitHostPort(requisicao.RemoteAddr)
	if erro != nil {
		return requisicao.RemoteAddr
	}
	return endereco
}

func registrarConta(rotas *http.ServeMux, conta *component.ContaComponent, biscoitos biscoitos) {
	rotas.HandleFunc("GET /api/conta/sessao", func(resposta http.ResponseWriter, requisicao *http.Request) {
		responder(resposta)(conta.ObterSessao(requisicao.Context(), biscoitos.ler(requisicao, cookieDaSessao)))
	})
	rotas.HandleFunc("POST /api/conta/link", func(resposta http.ResponseWriter, requisicao *http.Request) {
		var pedido struct {
			cliente.Destino
			Email string
		}
		if lerCorpo(resposta, requisicao, &pedido) {
			responder(resposta)(conta.PedirLink(requisicao.Context(), visitante(requisicao), pedido.Email, pedido.Destino))
		}
	})
	entrar := func(resposta http.ResponseWriter, entrada component.Entrada, erro error) {
		if erro == nil {
			biscoitos.gravar(resposta, cookieDaSessao, entrada.Codigo, cliente.DuracaoDaSessao)
		}
		responder(resposta)(entrada, erro)
	}
	visita := func(requisicao *http.Request, dados carrinho.Dados) component.Visita {
		return component.Visita{Endereco: visitante(requisicao), Sessao: biscoitos.ler(requisicao, cookieDaSessao), Carrinho: dados}
	}
	rotas.HandleFunc("POST /api/conta/entrar", func(resposta http.ResponseWriter, requisicao *http.Request) {
		var pedido struct {
			carrinho.Dados
			Codigo string
		}
		if lerCorpo(resposta, requisicao, &pedido) {
			entrada, erro := conta.EntrarPorLink(requisicao.Context(), pedido.Codigo, visita(requisicao, pedido.Dados))
			entrar(resposta, entrada, erro)
		}
	})
	rotas.HandleFunc("POST /api/conta/google", func(resposta http.ResponseWriter, requisicao *http.Request) {
		var pedido cliente.Destino
		if !lerCorpo(resposta, requisicao, &pedido) {
			return
		}
		endereco, estado, erro := conta.IrParaGoogle(requisicao.Context(), visitante(requisicao), pedido)
		if erro == nil {
			biscoitos.gravar(resposta, cookieDoGoogle, estado, 15*time.Minute)
		}
		responder(resposta)(map[string]string{"endereco": endereco}, erro)
	})
	rotas.HandleFunc("POST /api/conta/google/entrar", func(resposta http.ResponseWriter, requisicao *http.Request) {
		var pedido struct {
			carrinho.Dados
			Codigo, Estado string
		}
		if !lerCorpo(resposta, requisicao, &pedido) {
			return
		}
		// Quem volta precisa ser o mesmo navegador que foi. Senão, um link pronto poria a cliente na conta de outra pessoa.
		if esperado := biscoitos.ler(requisicao, cookieDoGoogle); esperado == "" || esperado != pedido.Estado {
			responderErro(resposta, cliente.NovoAcessoRecusado())
			return
		}
		biscoitos.gravar(resposta, cookieDoGoogle, "", 0)
		entrada, erro := conta.EntrarPorGoogle(requisicao.Context(), pedido.Codigo, pedido.Estado, visita(requisicao, pedido.Dados))
		entrar(resposta, entrada, erro)
	})
	rotas.HandleFunc("POST /api/conta/sair", func(resposta http.ResponseWriter, requisicao *http.Request) {
		erro := conta.Sair(requisicao.Context(), biscoitos.ler(requisicao, cookieDaSessao))
		if erro == nil {
			biscoitos.gravar(resposta, cookieDaSessao, "", 0)
		}
		feito(resposta, erro)
	})
	registrarMinhaConta(rotas, conta, biscoitos)
	rotas.HandleFunc("PUT /api/conta/carrinho", func(resposta http.ResponseWriter, requisicao *http.Request) {
		var dados carrinho.Dados
		if lerCorpo(resposta, requisicao, &dados) {
			feito(resposta, conta.GuardarCarrinho(requisicao.Context(), biscoitos.ler(requisicao, cookieDaSessao), dados))
		}
	})
}
