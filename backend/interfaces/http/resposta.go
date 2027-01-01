// Package http expõe a aplicação pela web.
package http

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"ecraft/backend/domain"
)

type corpoErro struct {
	Codigo   string `json:"codigo"`
	Mensagem string `json:"mensagem"`
	// Campo é o do formulário que precisa de correção.
	Campo string `json:"campo,omitempty"`
}

var statusPorCategoria = map[domain.CategoriaErro]int{
	domain.DadoInvalido:     http.StatusUnprocessableEntity,
	domain.NaoEncontrado:    http.StatusNotFound,
	domain.Conflito:         http.StatusConflict,
	domain.SemPermissao:     http.StatusForbidden,
	domain.Indisponivel:     http.StatusServiceUnavailable,
	domain.NaoEntrou:        http.StatusUnauthorized,
	domain.MuitasTentativas: http.StatusTooManyRequests,
}

func responderJSON(resposta http.ResponseWriter, status int, corpo any) {
	conteudo, erro := json.Marshal(corpo)
	if erro != nil {
		slog.Error("resposta não pôde ser convertida em JSON", "erro", erro)
		status, conteudo = http.StatusInternalServerError, []byte(`{"codigo":"FALHA_INTERNA","mensagem":"Algo deu errado do nosso lado. Tente de novo em instantes."}`)
	}
	resposta.Header().Set("Content-Type", "application/json; charset=utf-8")
	resposta.Header().Set("Cache-Control", "no-store")
	resposta.WriteHeader(status)
	_, _ = resposta.Write(conteudo)
}

// responderErro mostra a mensagem só de ErroDominio. O resto vai para o registro.
func responderErro(resposta http.ResponseWriter, erro error) {
	var erroDominio domain.ErroDominio
	if errors.As(erro, &erroDominio) {
		if status, conhecido := statusPorCategoria[erroDominio.Categoria()]; conhecido {
			corpo := corpoErro{Codigo: erroDominio.Codigo(), Mensagem: erroDominio.Error()}
			if comCampo, tem := erroDominio.(interface{ Campo() string }); tem {
				corpo.Campo = comCampo.Campo()
			}
			responderJSON(resposta, status, corpo)
			return
		}
	}
	// Quem fecha a página no meio cancela a consulta. Não é defeito, e encheria o registro.
	if errors.Is(erro, context.Canceled) {
		slog.Info("a visitante saiu antes da resposta")
	} else {
		slog.Error("falha interna", "erro", erro)
	}
	responderJSON(resposta, http.StatusInternalServerError, corpoErro{Codigo: "FALHA_INTERNA", Mensagem: "Algo deu errado do nosso lado. Tente de novo em instantes."})
}

const tamanhoCorpo = 64 << 10

// lerCorpo já responde o erro. Se devolver falso, não há mais nada a fazer.
func lerCorpo(resposta http.ResponseWriter, requisicao *http.Request, destino any) bool {
	if json.NewDecoder(http.MaxBytesReader(resposta, requisicao.Body, tamanhoCorpo)).Decode(destino) != nil {
		responderJSON(resposta, http.StatusBadRequest, corpoErro{Codigo: "PEDIDO_INVALIDO", Mensagem: "Não entendemos os dados enviados."})
		return false
	}
	return true
}
