package http

import (
	"net/http"
	"net/url"
	"strconv"

	"ecraft/backend/application/component"
	"ecraft/backend/domain/vitrine"
)

func registrarVitrine(rotas *http.ServeMux, loja *component.VitrineComponent) {
	rotas.HandleFunc("GET /api/departamentos", func(resposta http.ResponseWriter, requisicao *http.Request) {
		responder(resposta)(loja.ObterMenu(requisicao.Context()))
	})
	rotas.HandleFunc("GET /api/home", func(resposta http.ResponseWriter, requisicao *http.Request) {
		responder(resposta)(loja.ObterHome(requisicao.Context()))
	})
	rotas.HandleFunc("GET /api/vantagens", func(resposta http.ResponseWriter, requisicao *http.Request) {
		responder(resposta)(loja.ObterVantagens(requisicao.Context()))
	})
	rotas.HandleFunc("GET /api/contato", func(resposta http.ResponseWriter, requisicao *http.Request) {
		responder(resposta)(loja.ObterContato(requisicao.Context()))
	})
	rotas.HandleFunc("GET /api/ajuda", func(resposta http.ResponseWriter, requisicao *http.Request) {
		responder(resposta)(loja.ObterAjuda(requisicao.Context()))
	})
	rotas.HandleFunc("GET /api/produtos", func(resposta http.ResponseWriter, requisicao *http.Request) {
		filtro, erro := lerFiltro(requisicao.URL.Query())
		if erro != nil {
			responderJSON(resposta, http.StatusUnprocessableEntity, corpoErro{Codigo: "FILTRO_INVALIDO", Mensagem: "A quantidade de páginas precisa ser um número."})
			return
		}
		responder(resposta)(loja.Listar(requisicao.Context(), filtro))
	})
	rotas.HandleFunc("GET /api/produtos/{endereco}", func(resposta http.ResponseWriter, requisicao *http.Request) {
		responder(resposta)(loja.Detalhar(requisicao.Context(), requisicao.PathValue("endereco")))
	})
	rotas.HandleFunc("GET /api/sugestoes", func(resposta http.ResponseWriter, requisicao *http.Request) {
		responder(resposta)(loja.Sugerir(requisicao.Context(), requisicao.URL.Query().Get("q")))
	})
	rotas.HandleFunc("GET /api/buscas", func(resposta http.ResponseWriter, requisicao *http.Request) {
		responder(resposta)(loja.ObterMaisBuscados(requisicao.Context()))
	})
	// Separado da listagem, para filtrar ou recarregar a página não contar de novo.
	rotas.HandleFunc("POST /api/buscas", func(resposta http.ResponseWriter, requisicao *http.Request) {
		var corpo struct {
			Texto string `json:"texto"`
		}
		if !lerCorpo(resposta, requisicao, &corpo) {
			return
		}
		if erro := loja.RegistrarBusca(requisicao.Context(), corpo.Texto); erro != nil {
			responderErro(resposta, erro)
			return
		}
		resposta.WriteHeader(http.StatusNoContent)
	})
}

func lerFiltro(parametros url.Values) (vitrine.Filtro, error) {
	filtro := vitrine.Filtro{
		Departamento: parametros.Get("departamento"), Subdepartamento: parametros.Get("sub"),
		SoSaldao: parametros.Get("saldao") == "1", SoNovidades: parametros.Get("novidades") == "1",
		Busca: parametros.Get("q"), Preco: parametros.Get("preco"), Marca: parametros.Get("marca"),
		Cor: parametros.Get("cor"), Tamanho: parametros.Get("tamanho"), Ordem: vitrine.Ordem(parametros.Get("ordem")),
	}
	var erro error
	if paginas := parametros.Get("paginas"); paginas != "" {
		filtro.Paginas, erro = strconv.Atoi(paginas)
	}
	return filtro, erro
}

// responder recebe direto o que o component devolve: o dado ou o erro.
func responder(resposta http.ResponseWriter) func(dado any, erro error) {
	return func(dado any, erro error) {
		if erro != nil {
			responderErro(resposta, erro)
			return
		}
		responderJSON(resposta, http.StatusOK, dado)
	}
}
