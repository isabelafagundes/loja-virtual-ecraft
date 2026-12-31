package http

import (
	"net/http"

	"ecraft/backend/application/component"
	"ecraft/backend/domain/cliente"
)

func registrarMinhaConta(rotas *http.ServeMux, conta *component.ContaComponent, biscoitos biscoitos) {
	sessao := func(requisicao *http.Request) string { return biscoitos.ler(requisicao, cookieDaSessao) }
	rotas.HandleFunc("GET /api/conta", func(resposta http.ResponseWriter, requisicao *http.Request) {
		responder(resposta)(conta.ObterConta(requisicao.Context(), sessao(requisicao)))
	})
	rotas.HandleFunc("DELETE /api/conta", func(resposta http.ResponseWriter, requisicao *http.Request) {
		erro := conta.Excluir(requisicao.Context(), sessao(requisicao))
		if erro == nil {
			biscoitos.gravar(resposta, cookieDaSessao, "", 0)
		}
		feito(resposta, erro)
	})
	rotas.HandleFunc("PUT /api/conta/dados", func(resposta http.ResponseWriter, requisicao *http.Request) {
		var dados struct{ Nome, Telefone string }
		if lerCorpo(resposta, requisicao, &dados) {
			feito(resposta, conta.MudarDados(requisicao.Context(), sessao(requisicao), dados.Nome, dados.Telefone))
		}
	})
	rotas.HandleFunc("POST /api/conta/enderecos", func(resposta http.ResponseWriter, requisicao *http.Request) {
		var novo cliente.Endereco
		if lerCorpo(resposta, requisicao, &novo) {
			feito(resposta, conta.AdicionarEndereco(requisicao.Context(), sessao(requisicao), novo))
		}
	})
	rotas.HandleFunc("PUT /api/conta/enderecos/{id}", func(resposta http.ResponseWriter, requisicao *http.Request) {
		var mudado cliente.Endereco
		if lerCorpo(resposta, requisicao, &mudado) {
			mudado.ID = requisicao.PathValue("id")
			feito(resposta, conta.MudarEndereco(requisicao.Context(), sessao(requisicao), mudado))
		}
	})
	rotas.HandleFunc("DELETE /api/conta/enderecos/{id}", func(resposta http.ResponseWriter, requisicao *http.Request) {
		feito(resposta, conta.ExcluirEndereco(requisicao.Context(), sessao(requisicao), requisicao.PathValue("id")))
	})
	rotas.HandleFunc("GET /api/conta/favoritos", func(resposta http.ResponseWriter, requisicao *http.Request) {
		responder(resposta)(conta.ObterFavoritos(requisicao.Context(), sessao(requisicao)))
	})
	rotas.HandleFunc("PUT /api/conta/favoritos/{endereco}", func(resposta http.ResponseWriter, requisicao *http.Request) {
		feito(resposta, conta.Favoritar(requisicao.Context(), sessao(requisicao), requisicao.PathValue("endereco")))
	})
	rotas.HandleFunc("DELETE /api/conta/favoritos/{endereco}", func(resposta http.ResponseWriter, requisicao *http.Request) {
		feito(resposta, conta.Desfavoritar(requisicao.Context(), sessao(requisicao), requisicao.PathValue("endereco")))
	})
}
