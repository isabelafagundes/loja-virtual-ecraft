package http

import (
	"io"
	"net/http"

	"ecraft/backend/application/component"
	"ecraft/backend/application/service"
	"ecraft/backend/domain/pedido"
)

func registrarPagamento(rotas *http.ServeMux, pagamento *component.PagamentoComponent, simulacao *component.SimulacaoComponent) {
	rotas.HandleFunc("POST /api/pedidos/{codigo}/pagamento", func(resposta http.ResponseWriter, requisicao *http.Request) {
		endereco, erro := pagamento.Iniciar(requisicao.Context(), requisicao.PathValue("codigo"))
		responder(resposta)(map[string]string{"endereco": endereco}, erro)
	})
	rotas.HandleFunc("POST /api/pagamentos/aviso", func(resposta http.ResponseWriter, requisicao *http.Request) {
		corpo, erro := io.ReadAll(http.MaxBytesReader(resposta, requisicao.Body, tamanhoCorpo))
		if erro != nil {
			responderJSON(resposta, http.StatusBadRequest, corpoErro{Codigo: "PEDIDO_INVALIDO", Mensagem: "Não entendemos os dados enviados."})
			return
		}
		feito(resposta, pagamento.ReceberAviso(requisicao.Context(), corpo, requisicao.Header.Get("X-Assinatura")))
	})
	// Em produção estas rotas não existem.
	if simulacao == nil {
		return
	}
	rotas.HandleFunc("POST /api/simulacao/{codigo}/pagar", func(resposta http.ResponseWriter, requisicao *http.Request) {
		var escolha struct {
			Forma   pedido.Forma `json:"forma"`
			Recusar bool         `json:"recusar"`
		}
		if lerCorpo(resposta, requisicao, &escolha) {
			feito(resposta, simulacao.Pagar(requisicao.Context(), requisicao.PathValue("codigo"), escolha.Forma, escolha.Recusar))
		}
	})
	rotas.HandleFunc("POST /api/simulacao/google", func(resposta http.ResponseWriter, requisicao *http.Request) {
		var escolhida service.Identidade
		if lerCorpo(resposta, requisicao, &escolhida) {
			codigo, erro := simulacao.Google.Escolher(requisicao.Context(), escolhida)
			responder(resposta)(map[string]string{"codigo": codigo}, erro)
		}
	})
	rotas.HandleFunc("POST /api/simulacao/{codigo}/avancar", func(resposta http.ResponseWriter, requisicao *http.Request) {
		feito(resposta, simulacao.Avancar(requisicao.Context(), requisicao.PathValue("codigo")))
	})
}

func feito(resposta http.ResponseWriter, erro error) {
	if erro != nil {
		responderErro(resposta, erro)
		return
	}
	resposta.WriteHeader(http.StatusNoContent)
}
