package http

import (
	"net/http"

	"ecraft/backend/application/component"
)

func registrarCarrinho(rotas *http.ServeMux, carrinho *component.CarrinhoComponent) {
	// Só calcula: o carrinho da visitante fica guardado no navegador dela.
	rotas.HandleFunc("POST /api/carrinho", func(resposta http.ResponseWriter, requisicao *http.Request) {
		var pedido component.PedidoDeCalculo
		if lerCorpo(resposta, requisicao, &pedido) {
			responder(resposta)(carrinho.Calcular(requisicao.Context(), pedido))
		}
	})
}
