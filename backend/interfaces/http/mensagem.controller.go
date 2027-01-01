package http

import (
	"net/http"

	"ecraft/backend/application/component"
	"ecraft/backend/domain/mensagem"
)

func registrarMensagem(rotas *http.ServeMux, mensagens *component.MensagemComponent) {
	rotas.HandleFunc("POST /api/mensagens", func(resposta http.ResponseWriter, requisicao *http.Request) {
		var corpo struct {
			mensagem.Dados
			// Site é a isca: na tela ele fica escondido.
			Site string
		}
		if lerCorpo(resposta, requisicao, &corpo) {
			feito(resposta, mensagens.Enviar(requisicao.Context(), visitante(requisicao), corpo.Site, corpo.Dados))
		}
	})
}
