package http

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"ecraft/backend/domain"
)

type produtoDeTesteNaoEncontrado struct{ domain.FalhaDominio }

func TestResponderErro(t *testing.T) {
	falha := func(categoria domain.CategoriaErro) error {
		return produtoDeTesteNaoEncontrado{domain.NovaFalhaDominio(categoria, "CODIGO", "Mensagem amigável.")}
	}
	casos := []struct {
		nome     string
		erro     error
		status   int
		contem   string
		naoVazar string
	}{
		{"dado inválido", falha(domain.DadoInvalido), 422, "Mensagem amigável.", ""},
		{"não encontrado", falha(domain.NaoEncontrado), 404, "CODIGO", ""},
		{"conflito", falha(domain.Conflito), 409, "CODIGO", ""},
		{"sem permissão", falha(domain.SemPermissao), 403, "CODIGO", ""},
		{"erro de domínio embrulhado mostra só a mensagem dele", fmt.Errorf("tabela produto: %w", falha(domain.NaoEncontrado)), 404, "Mensagem amigável.", "tabela"},
		{"falha técnica não vaza", errors.New("senha do banco recusada"), 500, "FALHA_INTERNA", "senha"},
		{"categoria desconhecida vira falha interna", falha(99), 500, "FALHA_INTERNA", "amigável"},
	}
	for _, caso := range casos {
		t.Run(caso.nome, func(t *testing.T) {
			gravador := httptest.NewRecorder()
			responderErro(gravador, caso.erro)
			corpo := gravador.Body.String()
			if gravador.Code != caso.status || !strings.Contains(corpo, caso.contem) {
				t.Errorf("status %d, corpo %s", gravador.Code, corpo)
			}
			if caso.naoVazar != "" && strings.Contains(corpo, caso.naoVazar) {
				t.Errorf("vazou detalhe interno: %s", corpo)
			}
		})
	}
}

func TestResponderJSONInvalidoViraFalhaInterna(t *testing.T) {
	gravador := httptest.NewRecorder()
	responderJSON(gravador, http.StatusOK, make(chan int))
	if gravador.Code != 500 {
		t.Errorf("status %d", gravador.Code)
	}
}
