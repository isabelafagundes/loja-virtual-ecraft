package http

import (
	"net/http"

	"ecraft/backend/domain/administrador"
)

func registrarEstoqueDoPainel(painel *painel) {
	painel.atender("GET", "/estoque", func(resposta http.ResponseWriter, requisicao *http.Request, _ *administrador.Administrador) {
		busca := requisicao.URL.Query()
		responder(resposta)(painel.ObterEstoque(requisicao.Context(), busca.Get("q"), busca.Get("baixo") == "1"))
	})
	painel.atender("GET", "/estoque/{sku}", func(resposta http.ResponseWriter, requisicao *http.Request, _ *administrador.Administrador) {
		responder(resposta)(painel.ObterEstoqueDoSKU(requisicao.Context(), requisicao.PathValue("sku")))
	})
	painel.atender("PUT", "/estoque/{sku}", func(resposta http.ResponseWriter, requisicao *http.Request, quem *administrador.Administrador) {
		var corpo struct {
			SaldoVisto, Saldo int
			Motivo            string
		}
		if lerCorpo(resposta, requisicao, &corpo) {
			responder(resposta)(painel.AjustarEstoque(requisicao.Context(), quem, requisicao.PathValue("sku"), corpo.SaldoVisto, corpo.Saldo, corpo.Motivo))
		}
	})
}
