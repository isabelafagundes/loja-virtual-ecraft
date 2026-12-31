package http

import (
	"errors"
	"io"
	"net/http"

	"ecraft/backend/domain/administrador"
	"ecraft/backend/domain/departamento"
	"ecraft/backend/domain/produto"
)

const tamanhoDaFoto = 10 << 20

func registrarCatalogoDoPainel(painel *painel) {
	painel.atender("GET", "/produtos", func(resposta http.ResponseWriter, requisicao *http.Request, _ *administrador.Administrador) {
		busca := requisicao.URL.Query()
		responder(resposta)(painel.ObterProdutos(requisicao.Context(), busca.Get("q"), produto.Situacao(busca.Get("situacao"))))
	})
	painel.atender("GET", "/produtos/{id}", func(resposta http.ResponseWriter, requisicao *http.Request, _ *administrador.Administrador) {
		responder(resposta)(painel.ObterProduto(requisicao.Context(), requisicao.PathValue("id")))
	})
	painel.atender("GET", "/produtos/{id}/copia", func(resposta http.ResponseWriter, requisicao *http.Request, _ *administrador.Administrador) {
		responder(resposta)(painel.CopiarProduto(requisicao.Context(), requisicao.PathValue("id")))
	})
	salvar := func(resposta http.ResponseWriter, requisicao *http.Request, quem *administrador.Administrador) {
		var corpo struct {
			Produto     produto.Dados
			Quantidades map[string]int
		}
		if lerCorpo(resposta, requisicao, &corpo) {
			// Vale o endereço chamado: vazio ao criar.
			corpo.Produto.ID = requisicao.PathValue("id")
			responder(resposta)(painel.SalvarProduto(requisicao.Context(), quem, corpo.Produto, corpo.Quantidades))
		}
	}
	painel.atender("POST", "/produtos", salvar)
	painel.atender("PUT", "/produtos/{id}", salvar)
	painel.atender("PUT", "/produtos/{id}/situacao", func(resposta http.ResponseWriter, requisicao *http.Request, _ *administrador.Administrador) {
		var corpo struct {
			Situacao produto.Situacao
			Versao   int
		}
		if lerCorpo(resposta, requisicao, &corpo) {
			responder(resposta)(painel.MudarSituacaoDoProduto(requisicao.Context(), requisicao.PathValue("id"), corpo.Versao, corpo.Situacao))
		}
	})
	painel.atender("POST", "/fotos", func(resposta http.ResponseWriter, requisicao *http.Request, _ *administrador.Administrador) {
		conteudo, erro := io.ReadAll(http.MaxBytesReader(resposta, requisicao.Body, tamanhoDaFoto))
		if errors.As(erro, new(*http.MaxBytesError)) {
			responderJSON(resposta, http.StatusRequestEntityTooLarge, corpoErro{Codigo: "FOTO_GRANDE_DEMAIS", Mensagem: "Esta foto passa de 10 MB. Diminua o tamanho e envie de novo."})
			return
		}
		if erro != nil {
			responderJSON(resposta, http.StatusBadRequest, corpoErro{Codigo: "PEDIDO_INVALIDO", Mensagem: "A foto não chegou inteira. Envie de novo."})
			return
		}
		responder(resposta)(painel.GuardarFoto(requisicao.Context(), conteudo))
	})
	painel.atender("GET", "/departamentos", func(resposta http.ResponseWriter, requisicao *http.Request, _ *administrador.Administrador) {
		responder(resposta)(painel.ObterDepartamentos(requisicao.Context()))
	})
	salvarDepartamento := func(resposta http.ResponseWriter, requisicao *http.Request, _ *administrador.Administrador) {
		var corpo departamento.Dados
		if lerCorpo(resposta, requisicao, &corpo) {
			corpo.ID = requisicao.PathValue("id")
			feito(resposta, painel.SalvarDepartamento(requisicao.Context(), corpo))
		}
	}
	painel.atender("POST", "/departamentos", salvarDepartamento)
	painel.atender("PUT", "/departamentos/{id}", salvarDepartamento)
	painel.atender("DELETE", "/departamentos/{id}", func(resposta http.ResponseWriter, requisicao *http.Request, _ *administrador.Administrador) {
		feito(resposta, painel.ExcluirDepartamento(requisicao.Context(), requisicao.PathValue("id")))
	})
}
