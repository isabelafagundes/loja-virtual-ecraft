package http

import (
	"context"
	"io/fs"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"ecraft/backend/application/component"
)

type Opcoes struct {
	SomenteHTTPS bool
	Site         fs.FS
	// EnderecoDaLoja é o que vai nos links para fora: Google, prévias e e-mails.
	EnderecoDaLoja string
	// Saude devolve erro quando a loja não consegue trabalhar, por exemplo sem banco.
	Saude     func(context.Context) error
	Vitrine   *component.VitrineComponent
	Carrinho  *component.CarrinhoComponent
	Compra    *component.CompraComponent
	Pagamento *component.PagamentoComponent
	Conta     *component.ContaComponent
	Painel    *component.PainelComponent
	Mensagens *component.MensagemComponent
	// Simulacao fica vazia em produção.
	Simulacao *component.SimulacaoComponent
}

func NovoServidor(endereco string, opcoes Opcoes) *http.Server {
	return &http.Server{
		Addr:              endereco,
		Handler:           proteger(novasRotas(opcoes), opcoes),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       2 * time.Minute,
	}
}

func proteger(rotas http.Handler, opcoes Opcoes) http.Handler {
	return comCabecalhosDeSeguranca(comRegistro(semOutrosSites(rotas)), opcoes.SomenteHTTPS)
}

func novasRotas(opcoes Opcoes) *http.ServeMux {
	rotas := http.NewServeMux()
	rotas.HandleFunc("GET /api/saude", func(resposta http.ResponseWriter, requisicao *http.Request) {
		if erro := opcoes.Saude(requisicao.Context()); erro != nil {
			slog.Error("a loja está fora do ar", "erro", erro)
			responderJSON(resposta, http.StatusServiceUnavailable, corpoErro{Codigo: "LOJA_FORA_DO_AR", Mensagem: "A loja está fora do ar. Tente de novo em instantes."})
			return
		}
		responderJSON(resposta, http.StatusOK, map[string]string{"situacao": "ok"})
	})
	registrarVitrine(rotas, opcoes.Vitrine)
	registrarCarrinho(rotas, opcoes.Carrinho)
	registrarCompra(rotas, opcoes.Compra)
	registrarConta(rotas, opcoes.Conta, biscoitos{opcoes.SomenteHTTPS})
	registrarMensagem(rotas, opcoes.Mensagens)
	registrarPainel(rotas, opcoes.Painel, biscoitos{opcoes.SomenteHTTPS})
	registrarPagamento(rotas, opcoes.Pagamento, opcoes.Simulacao)
	rotas.HandleFunc("/api/", rotaDesconhecida(rotas))
	registrarSite(rotas, opcoes)
	return rotas
}

// rotaDesconhecida responde em JSON, no lugar do texto padrão do Go,
// e separa "não existe" de "existe, mas com outro método".
func rotaDesconhecida(rotas *http.ServeMux) http.HandlerFunc {
	return func(resposta http.ResponseWriter, requisicao *http.Request) {
		var permitidos []string
		for _, metodo := range []string{http.MethodGet, http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete} {
			tentativa := requisicao.Clone(requisicao.Context())
			tentativa.Method = metodo
			if _, padrao := rotas.Handler(tentativa); padrao != "/api/" && padrao != "/" && padrao != "" {
				permitidos = append(permitidos, metodo)
			}
		}
		if len(permitidos) > 0 {
			resposta.Header().Set("Allow", strings.Join(permitidos, ", "))
			responderJSON(resposta, http.StatusMethodNotAllowed, corpoErro{Codigo: "METODO_NAO_PERMITIDO", Mensagem: "Esta operação não existe neste endereço."})
			return
		}
		responderJSON(resposta, http.StatusNotFound, corpoErro{Codigo: "ROTA_NAO_ENCONTRADA", Mensagem: "Este endereço não existe."})
	}
}
