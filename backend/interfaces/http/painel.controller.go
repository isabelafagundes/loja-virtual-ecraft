package http

import (
	"net/http"

	"ecraft/backend/application/component"
	"ecraft/backend/domain/administrador"
)

type atendimentoDoPainel func(resposta http.ResponseWriter, requisicao *http.Request, quem *administrador.Administrador)

// painel é o único jeito de criar uma rota do painel: a conferência de quem entrou já vem junto.
type painel struct {
	*component.PainelComponent
	rotas     *http.ServeMux
	biscoitos biscoitos
	// padroes lista todas as rotas, para o teste percorrer uma por uma.
	padroes []string
}

func (painel *painel) atender(metodo, caminho string, atender atendimentoDoPainel) {
	padrao := metodo + " /api/painel" + caminho
	painel.padroes = append(painel.padroes, padrao)
	painel.rotas.HandleFunc(padrao, func(resposta http.ResponseWriter, requisicao *http.Request) {
		quem, erro := painel.QuemAdministra(requisicao.Context(), painel.biscoitos.ler(requisicao, cookieDaSessao))
		if erro != nil {
			responderErro(resposta, erro)
			return
		}
		atender(resposta, requisicao, quem)
	})
}

func registrarPainel(rotas *http.ServeMux, componente *component.PainelComponent, biscoitos biscoitos) []string {
	painel := &painel{PainelComponent: componente, rotas: rotas, biscoitos: biscoitos}
	painel.atender("GET", "/inicio", func(resposta http.ResponseWriter, requisicao *http.Request, _ *administrador.Administrador) {
		responder(resposta)(painel.ObterInicio(requisicao.Context()))
	})
	painel.atender("GET", "/administradores", func(resposta http.ResponseWriter, requisicao *http.Request, _ *administrador.Administrador) {
		responder(resposta)(painel.ObterAdministradores(requisicao.Context()))
	})
	painel.atender("POST", "/administradores", func(resposta http.ResponseWriter, requisicao *http.Request, _ *administrador.Administrador) {
		var dados struct{ Email, Nome string }
		if lerCorpo(resposta, requisicao, &dados) {
			feito(resposta, painel.CadastrarAdministrador(requisicao.Context(), dados.Email, dados.Nome))
		}
	})
	painel.atender("DELETE", "/administradores/{email}", func(resposta http.ResponseWriter, requisicao *http.Request, quem *administrador.Administrador) {
		feito(resposta, painel.RemoverAdministrador(requisicao.Context(), quem, requisicao.PathValue("email")))
	})
	registrarCatalogoDoPainel(painel)
	registrarEstoqueDoPainel(painel)
	registrarImportacaoDoPainel(painel)
	registrarPedidosDoPainel(painel)
	registrarConteudoDoPainel(painel)
	return painel.padroes
}
