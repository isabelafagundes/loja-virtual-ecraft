package http

import (
	"net/http"

	"ecraft/backend/application/component"
)

func registrarCompra(rotas *http.ServeMux, compra *component.CompraComponent) {
	rotas.HandleFunc("GET /api/cep/{cep}", func(resposta http.ResponseWriter, requisicao *http.Request) {
		responder(resposta)(compra.BuscarCEP(requisicao.Context(), requisicao.PathValue("cep")))
	})
	rotas.HandleFunc("POST /api/pedidos", func(resposta http.ResponseWriter, requisicao *http.Request) {
		var nova component.NovaCompra
		if lerCorpo(resposta, requisicao, &nova) {
			responder(resposta)(compra.Comprar(requisicao.Context(), visitante(requisicao), nova))
		}
	})
	rotas.HandleFunc("GET /api/pedidos/{codigo}", func(resposta http.ResponseWriter, requisicao *http.Request) {
		responder(resposta)(compra.ObterPedido(requisicao.Context(), requisicao.PathValue("codigo")))
	})
}
