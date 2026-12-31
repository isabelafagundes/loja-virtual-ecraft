package http

import (
	"errors"
	"io"
	"net/http"

	"ecraft/backend/domain/administrador"
	"ecraft/backend/domain/importacao"
)

const tamanhoDaPlanilha = 5 << 20

func registrarImportacaoDoPainel(painel *painel) {
	painel.atender("GET", "/importacao/modelo", func(resposta http.ResponseWriter, _ *http.Request, _ *administrador.Administrador) {
		resposta.Header().Set("Content-Type", "text/csv; charset=utf-8")
		resposta.Header().Set("Content-Disposition", `attachment; filename="modelo-de-produtos.csv"`)
		_, _ = io.WriteString(resposta, importacao.Modelo())
	})
	painel.atender("POST", "/importacao/previa", func(resposta http.ResponseWriter, requisicao *http.Request, _ *administrador.Administrador) {
		if planilha, certo := lerPlanilha(resposta, requisicao); certo {
			responder(resposta)(painel.PreverImportacao(requisicao.Context(), planilha, criarDepartamentos(requisicao)))
		}
	})
	painel.atender("POST", "/importacao", func(resposta http.ResponseWriter, requisicao *http.Request, quem *administrador.Administrador) {
		if planilha, certo := lerPlanilha(resposta, requisicao); certo {
			responder(resposta)(painel.Importar(requisicao.Context(), quem, planilha, criarDepartamentos(requisicao), requisicao.URL.Query().Get("assinatura")))
		}
	})
	painel.atender("POST", "/fotos/donos", func(resposta http.ResponseWriter, requisicao *http.Request, _ *administrador.Administrador) {
		var corpo struct{ Nomes []string }
		if lerCorpo(resposta, requisicao, &corpo) {
			responder(resposta)(painel.AcharDonosDasFotos(requisicao.Context(), corpo.Nomes))
		}
	})
	painel.atender("POST", "/produtos/{id}/fotos", func(resposta http.ResponseWriter, requisicao *http.Request, _ *administrador.Administrador) {
		var corpo struct{ Arquivos []string }
		if lerCorpo(resposta, requisicao, &corpo) {
			responder(resposta)(painel.JuntarFotosAoProduto(requisicao.Context(), requisicao.PathValue("id"), corpo.Arquivos))
		}
	})
}

func criarDepartamentos(requisicao *http.Request) bool {
	return requisicao.URL.Query().Get("departamentos") == "criar"
}

func lerPlanilha(resposta http.ResponseWriter, requisicao *http.Request) ([]byte, bool) {
	conteudo, erro := io.ReadAll(http.MaxBytesReader(resposta, requisicao.Body, tamanhoDaPlanilha))
	if errors.As(erro, new(*http.MaxBytesError)) {
		responderJSON(resposta, http.StatusRequestEntityTooLarge, corpoErro{Codigo: "PLANILHA_GRANDE_DEMAIS", Mensagem: "Esta planilha passa de 5 MB. Divida em arquivos menores."})
		return nil, false
	}
	if erro != nil {
		responderJSON(resposta, http.StatusBadRequest, corpoErro{Codigo: "PEDIDO_INVALIDO", Mensagem: "A planilha não chegou inteira. Envie de novo."})
		return nil, false
	}
	return conteudo, true
}
