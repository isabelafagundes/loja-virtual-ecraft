package http

import (
	"net/http"
	"strconv"

	"ecraft/backend/application/component"
	"ecraft/backend/domain/administrador"
	"ecraft/backend/domain/banner"
	"ecraft/backend/domain/contato"
	"ecraft/backend/domain/home"
)

func registrarConteudoDoPainel(painel *painel) {
	painel.atender("GET", "/banners", func(resposta http.ResponseWriter, requisicao *http.Request, _ *administrador.Administrador) {
		responder(resposta)(painel.ObterBanners(requisicao.Context()))
	})
	salvarBanner := func(resposta http.ResponseWriter, requisicao *http.Request, _ *administrador.Administrador) {
		var corpo banner.Dados
		if lerCorpo(resposta, requisicao, &corpo) {
			corpo.ID = requisicao.PathValue("id")
			feito(resposta, painel.SalvarBanner(requisicao.Context(), corpo))
		}
	}
	painel.atender("POST", "/banners", salvarBanner)
	painel.atender("PUT", "/banners/{id}", salvarBanner)
	painel.atender("DELETE", "/banners/{id}", func(resposta http.ResponseWriter, requisicao *http.Request, _ *administrador.Administrador) {
		feito(resposta, painel.ExcluirBanner(requisicao.Context(), requisicao.PathValue("id")))
	})
	painel.atender("PUT", "/ordem-dos-banners", func(resposta http.ResponseWriter, requisicao *http.Request, _ *administrador.Administrador) {
		var corpo struct{ IDs []string }
		if lerCorpo(resposta, requisicao, &corpo) {
			feito(resposta, painel.OrdenarBanners(requisicao.Context(), corpo.IDs))
		}
	})
	painel.atender("GET", "/vitrines", func(resposta http.ResponseWriter, requisicao *http.Request, _ *administrador.Administrador) {
		responder(resposta)(painel.ObterVitrines(requisicao.Context()))
	})
	painel.atender("PUT", "/vitrines", func(resposta http.ResponseWriter, requisicao *http.Request, _ *administrador.Administrador) {
		var corpo home.Dados
		if lerCorpo(resposta, requisicao, &corpo) {
			feito(resposta, painel.SalvarVitrines(requisicao.Context(), corpo))
		}
	})
	painel.atender("GET", "/regras", func(resposta http.ResponseWriter, requisicao *http.Request, _ *administrador.Administrador) {
		responder(resposta)(painel.ObterRegras(requisicao.Context()))
	})
	painel.atender("PUT", "/regras", func(resposta http.ResponseWriter, requisicao *http.Request, _ *administrador.Administrador) {
		var corpo component.RegrasNoPainel
		if lerCorpo(resposta, requisicao, &corpo) {
			feito(resposta, painel.SalvarRegras(requisicao.Context(), corpo))
		}
	})
	painel.atender("GET", "/contato", func(resposta http.ResponseWriter, requisicao *http.Request, _ *administrador.Administrador) {
		responder(resposta)(painel.ObterContato(requisicao.Context()))
	})
	painel.atender("PUT", "/contato", func(resposta http.ResponseWriter, requisicao *http.Request, _ *administrador.Administrador) {
		var corpo contato.Dados
		if lerCorpo(resposta, requisicao, &corpo) {
			feito(resposta, painel.SalvarContato(requisicao.Context(), corpo))
		}
	})
	painel.atender("GET", "/textos", func(resposta http.ResponseWriter, requisicao *http.Request, _ *administrador.Administrador) {
		responder(resposta)(painel.ObterTextos(requisicao.Context()))
	})
	painel.atender("PUT", "/textos/{id}", func(resposta http.ResponseWriter, requisicao *http.Request, quem *administrador.Administrador) {
		var corpo struct{ Corpo string }
		if lerCorpo(resposta, requisicao, &corpo) {
			feito(resposta, painel.SalvarTexto(requisicao.Context(), quem, requisicao.PathValue("id"), corpo.Corpo))
		}
	})
	painel.atender("GET", "/termos", func(resposta http.ResponseWriter, requisicao *http.Request, _ *administrador.Administrador) {
		responder(resposta)(painel.ObterTermos(requisicao.Context()))
	})
	painel.atender("PUT", "/termos", func(resposta http.ResponseWriter, requisicao *http.Request, _ *administrador.Administrador) {
		var corpo struct {
			Texto  string
			Oculto bool
		}
		if lerCorpo(resposta, requisicao, &corpo) {
			feito(resposta, painel.OcultarTermo(requisicao.Context(), corpo.Texto, corpo.Oculto))
		}
	})
	painel.atender("GET", "/servicos", func(resposta http.ResponseWriter, requisicao *http.Request, _ *administrador.Administrador) {
		responder(resposta)(painel.ConferirServicos(requisicao.Context()))
	})
	painel.atender("GET", "/mensagens", func(resposta http.ResponseWriter, requisicao *http.Request, _ *administrador.Administrador) {
		responder(resposta)(painel.ObterMensagens(requisicao.Context()))
	})
	// Um número que não dá para ler vira zero, que nunca existe.
	numeroDa := func(requisicao *http.Request) int64 {
		id, _ := strconv.ParseInt(requisicao.PathValue("id"), 10, 64)
		return id
	}
	painel.atender("PUT", "/mensagens/{id}", func(resposta http.ResponseWriter, requisicao *http.Request, quem *administrador.Administrador) {
		var corpo struct{ Respondida bool }
		if lerCorpo(resposta, requisicao, &corpo) {
			feito(resposta, painel.MarcarMensagem(requisicao.Context(), quem, numeroDa(requisicao), corpo.Respondida))
		}
	})
	painel.atender("DELETE", "/mensagens/{id}", func(resposta http.ResponseWriter, requisicao *http.Request, _ *administrador.Administrador) {
		feito(resposta, painel.ExcluirMensagem(requisicao.Context(), numeroDa(requisicao)))
	})
}
