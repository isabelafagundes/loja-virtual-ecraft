package http

import (
	"fmt"
	"log/slog"
	"net/http"
	"runtime/debug"
	"time"
)

const politicaConteudo = "default-src 'self'; img-src 'self' data: blob:; object-src 'none'; base-uri 'self'; form-action 'self'; frame-ancestors 'none'"

func comCabecalhosDeSeguranca(proximo http.Handler, somenteHTTPS bool) http.Handler {
	return http.HandlerFunc(func(resposta http.ResponseWriter, requisicao *http.Request) {
		cabecalho := resposta.Header()
		cabecalho.Set("Content-Security-Policy", politicaConteudo)
		cabecalho.Set("X-Content-Type-Options", "nosniff")
		cabecalho.Set("Referrer-Policy", "strict-origin-when-cross-origin")
		if somenteHTTPS {
			cabecalho.Set("Strict-Transport-Security", "max-age=31536000")
		}
		proximo.ServeHTTP(resposta, requisicao)
	})
}

// semOutrosSites recusa um envio que outro site tente fazer com a sessão da cliente.
// Um aviso de pagamento não vem de navegador e passa.
func semOutrosSites(proximo http.Handler) http.Handler {
	protecao := http.NewCrossOriginProtection()
	protecao.SetDenyHandler(http.HandlerFunc(func(resposta http.ResponseWriter, _ *http.Request) {
		responderJSON(resposta, http.StatusForbidden, corpoErro{Codigo: "OUTRO_SITE", Mensagem: "Este pedido não veio da loja."})
	}))
	return protecao.Handler(proximo)
}

type respostaObservada struct {
	http.ResponseWriter
	status int
}

func (resposta *respostaObservada) WriteHeader(status int) {
	if resposta.status == 0 {
		resposta.status = status
	}
	resposta.ResponseWriter.WriteHeader(status)
}

func (resposta *respostaObservada) Write(conteudo []byte) (int, error) {
	if resposta.status == 0 {
		resposta.status = http.StatusOK
	}
	return resposta.ResponseWriter.Write(conteudo)
}

func (resposta *respostaObservada) Unwrap() http.ResponseWriter { return resposta.ResponseWriter }

// comRegistro grava a rota, e não o endereço completo: o link de acompanhamento
// do pedido é secreto e a busca pode conter dados pessoais.
func comRegistro(proximo http.Handler) http.Handler {
	return http.HandlerFunc(func(original http.ResponseWriter, requisicao *http.Request) {
		inicio := time.Now()
		resposta := &respostaObservada{ResponseWriter: original}
		defer func() {
			if causa := recover(); causa != nil {
				if causa == http.ErrAbortHandler {
					panic(causa)
				}
				slog.Error("pânico ao atender", "rota", requisicao.Pattern, "causa", fmt.Sprint(causa), "pilha", string(debug.Stack()))
				if resposta.status == 0 {
					responderErro(resposta, fmt.Errorf("pânico na rota %s", requisicao.Pattern))
				}
			}
			slog.Info("acesso", "metodo", requisicao.Method, "rota", requisicao.Pattern, "status", resposta.status, "ms", time.Since(inicio).Milliseconds())
		}()
		proximo.ServeHTTP(resposta, requisicao)
	})
}
