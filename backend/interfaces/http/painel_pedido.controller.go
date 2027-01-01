package http

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"

	"ecraft/backend/domain"
	"ecraft/backend/domain/administrador"
	"ecraft/backend/domain/pedido"
)

const tamanhoDaNota = 5 << 20

type atendimentoDoPedido func(resposta http.ResponseWriter, requisicao *http.Request, quem *administrador.Administrador, numero int)

func registrarPedidosDoPainel(painel *painel) {
	painel.atender("GET", "/pedidos", func(resposta http.ResponseWriter, requisicao *http.Request, _ *administrador.Administrador) {
		busca := requisicao.URL.Query()
		antesDe, _ := strconv.Atoi(busca.Get("antes"))
		responder(resposta)(painel.ObterPedidos(requisicao.Context(), busca.Get("situacao"), busca.Get("q"), antesDe))
	})
	atender := func(metodo, caminho string, atender atendimentoDoPedido) {
		painel.atender(metodo, "/pedidos/{numero}"+caminho, func(resposta http.ResponseWriter, requisicao *http.Request, quem *administrador.Administrador) {
			numero, erro := strconv.Atoi(requisicao.PathValue("numero"))
			if erro != nil {
				responderErro(resposta, pedido.NovoPedidoNaoEncontrado())
				return
			}
			atender(resposta, requisicao, quem, numero)
		})
	}
	atender("GET", "", func(resposta http.ResponseWriter, requisicao *http.Request, _ *administrador.Administrador, numero int) {
		responder(resposta)(painel.ObterPedido(requisicao.Context(), numero))
	})
	atender("POST", "/separar", func(resposta http.ResponseWriter, requisicao *http.Request, quem *administrador.Administrador, numero int) {
		responder(resposta)(painel.SepararPedido(requisicao.Context(), quem, numero))
	})
	atender("POST", "/enviar", func(resposta http.ResponseWriter, requisicao *http.Request, quem *administrador.Administrador, numero int) {
		var corpo struct{ Rastreio string }
		if lerCorpo(resposta, requisicao, &corpo) {
			responder(resposta)(painel.EnviarPedido(requisicao.Context(), quem, numero, corpo.Rastreio))
		}
	})
	atender("POST", "/entregar", func(resposta http.ResponseWriter, requisicao *http.Request, quem *administrador.Administrador, numero int) {
		responder(resposta)(painel.EntregarPedido(requisicao.Context(), quem, numero))
	})
	atender("PUT", "/rastreio", func(resposta http.ResponseWriter, requisicao *http.Request, _ *administrador.Administrador, numero int) {
		var corpo struct{ Rastreio string }
		if lerCorpo(resposta, requisicao, &corpo) {
			responder(resposta)(painel.CorrigirRastreio(requisicao.Context(), numero, corpo.Rastreio))
		}
	})
	atender("POST", "/etiqueta", func(resposta http.ResponseWriter, requisicao *http.Request, _ *administrador.Administrador, numero int) {
		responder(resposta)(painel.GerarEtiqueta(requisicao.Context(), numero))
	})
	atender("GET", "/etiqueta", func(resposta http.ResponseWriter, requisicao *http.Request, _ *administrador.Administrador, numero int) {
		arquivo, erro := painel.ImprimirEtiqueta(requisicao.Context(), numero)
		responderPDF(resposta, arquivo, erro, fmt.Sprintf(`inline; filename="etiqueta-%d.pdf"`, numero))
	})
	atender("PUT", "/nota", func(resposta http.ResponseWriter, requisicao *http.Request, _ *administrador.Administrador, numero int) {
		var corpo struct{ Nota string }
		if lerCorpo(resposta, requisicao, &corpo) {
			responder(resposta)(painel.AnotarNota(requisicao.Context(), numero, corpo.Nota))
		}
	})
	atender("PUT", "/nota/arquivo", func(resposta http.ResponseWriter, requisicao *http.Request, _ *administrador.Administrador, numero int) {
		conteudo, erro := io.ReadAll(http.MaxBytesReader(resposta, requisicao.Body, tamanhoDaNota))
		if errors.As(erro, new(*http.MaxBytesError)) {
			responderJSON(resposta, http.StatusRequestEntityTooLarge, corpoErro{Codigo: "NOTA_GRANDE_DEMAIS", Mensagem: "Este PDF passa de 5 MB."})
			return
		}
		if erro != nil {
			responderJSON(resposta, http.StatusBadRequest, corpoErro{Codigo: "PEDIDO_INVALIDO", Mensagem: "O arquivo não chegou inteiro. Envie de novo."})
			return
		}
		responder(resposta)(painel.GuardarArquivoDaNota(requisicao.Context(), numero, conteudo))
	})
	atender("GET", "/nota/arquivo", func(resposta http.ResponseWriter, requisicao *http.Request, _ *administrador.Administrador, numero int) {
		arquivo, erro := painel.AbrirNota(requisicao.Context(), numero)
		// O arquivo veio de fora: baixa em vez de abrir dentro do site.
		responderPDF(resposta, arquivo, erro, fmt.Sprintf(`attachment; filename="nota-do-pedido-%d.pdf"`, numero))
	})
	atender("POST", "/reembolsos", func(resposta http.ResponseWriter, requisicao *http.Request, quem *administrador.Administrador, numero int) {
		var corpo struct {
			Chave, Pagamento, Motivo string
			ValorCentavos            domain.Dinheiro
			RestanteVistoCentavos    domain.Dinheiro
			VoltamPecas              bool
		}
		if lerCorpo(resposta, requisicao, &corpo) {
			novo := pedido.Reembolso{ID: corpo.Chave, Pagamento: corpo.Pagamento, Valor: corpo.ValorCentavos, Motivo: corpo.Motivo, VoltamPecas: corpo.VoltamPecas}
			responder(resposta)(painel.Reembolsar(requisicao.Context(), quem, numero, novo, corpo.RestanteVistoCentavos))
		}
	})
}

func responderPDF(resposta http.ResponseWriter, arquivo []byte, erro error, disposicao string) {
	if erro != nil {
		responderErro(resposta, erro)
		return
	}
	resposta.Header().Set("Content-Type", "application/pdf")
	resposta.Header().Set("Content-Disposition", disposicao)
	resposta.Header().Set("Cache-Control", "no-store")
	_, _ = resposta.Write(arquivo)
}
