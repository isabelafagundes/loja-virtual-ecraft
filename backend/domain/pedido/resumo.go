package pedido

import (
	"strings"
	"time"

	"ecraft/backend/domain"
	"ecraft/backend/domain/configuracao"
	"ecraft/backend/domain/produto"
)

// ResumoPedido é a página de acompanhamento. Ela abre com o link, sem senha:
// CPF, telefone e quem mexeu no pedido nunca podem entrar aqui.
type ResumoPedido struct {
	domain.ObjetoDeValor `json:"-"`
	Numero               int             `json:"numero"`
	Codigo               string          `json:"codigo"`
	Situacao             Situacao        `json:"situacao"`
	CriadoEm             time.Time       `json:"criadoEm"`
	VenceEm              time.Time       `json:"venceEm"`
	PrimeiroNome         string          `json:"primeiroNome"`
	Email                string          `json:"email"`
	Destino              Endereco        `json:"destino"`
	Entrega              ResumoEntrega   `json:"entrega"`
	Itens                []ResumoItem    `json:"itens"`
	Produtos             domain.Dinheiro `json:"produtosCentavos"`
	Total                domain.Dinheiro `json:"totalCentavos"`
	// Pagamento é a última tentativa, ou a que deu certo. Não vem se ela ainda não tentou.
	Pagamento *ResumoPagamento          `json:"pagamento"`
	Parcelas  configuracao.Parcelamento `json:"parcelamento"`
	PodePagar bool                      `json:"podePagar"`
	Vencido   bool                      `json:"vencido"`
	ADevolver domain.Dinheiro           `json:"aDevolverCentavos"`
	// Devolvido é tudo o que já voltou para ela.
	Devolvido      domain.Dinheiro `json:"devolvidoCentavos"`
	DiasParaPostar int             `json:"diasParaPostar"`
	// Formas de pagamento que valem agora.
	Formas []Forma `json:"formas"`
	// Simulado liga os botões da demonstração.
	Simulado bool `json:"simulado"`
}

type ResumoPagamento struct {
	domain.ObjetoDeValor `json:"-"`
	Forma                Forma             `json:"forma"`
	Situacao             SituacaoPagamento `json:"situacao"`
}

type ResumoEntrega struct {
	domain.ObjetoDeValor `json:"-"`
	ID                   string          `json:"id"`
	Nome                 string          `json:"nome"`
	Valor                domain.Dinheiro `json:"valorCentavos"`
	DiasMinimos          int             `json:"diasMinimos"`
	DiasMaximos          int             `json:"diasMaximos"`
	Rastreio             string          `json:"rastreio"`
}

type ResumoItem struct {
	domain.ObjetoDeValor `json:"-"`
	SKU                  string          `json:"sku"`
	Nome                 string          `json:"nome"`
	RotuloOpcao          string          `json:"rotuloOpcao"`
	Opcao                string          `json:"opcao"`
	Foto                 produto.Foto    `json:"foto"`
	Quantidade           int             `json:"quantidade"`
	Total                domain.Dinheiro `json:"totalCentavos"`
}

// ResumoNaConta é uma linha da lista de pedidos.
type ResumoNaConta struct {
	domain.ObjetoDeValor `json:"-"`
	Numero               int              `json:"numero"`
	Codigo               string           `json:"codigo"`
	Situacao             Situacao         `json:"situacao"`
	CriadoEm             time.Time        `json:"criadoEm"`
	Total                domain.Dinheiro  `json:"totalCentavos"`
	Pecas                int              `json:"pecas"`
	Foto                 produto.Foto     `json:"foto"`
	Pagamento            *ResumoPagamento `json:"pagamento"`
}

func (pedido *Pedido) ResumirNaConta() ResumoNaConta {
	dados := pedido.dados
	resumo := ResumoNaConta{Numero: dados.Numero, Codigo: dados.Codigo, Situacao: dados.Situacao, CriadoEm: dados.CriadoEm, Total: pedido.Total(), Pagamento: pedido.resumirPagamento()}
	for posicao, item := range dados.Itens {
		if resumo.Pecas += item.Quantidade; posicao == 0 {
			resumo.Foto = item.Foto
		}
	}
	return resumo
}

func (pedido *Pedido) resumirPagamento() *ResumoPagamento {
	ultimo := pedido.UltimoPagamento()
	if ultimo.ID == "" {
		return nil
	}
	return &ResumoPagamento{Forma: ultimo.Forma, Situacao: ultimo.Situacao}
}

func (pedido *Pedido) Resumir(agora time.Time) ResumoPedido {
	dados := pedido.dados
	resumo := ResumoPedido{
		Numero: dados.Numero, Codigo: dados.Codigo, Situacao: dados.Situacao, CriadoEm: dados.CriadoEm, VenceEm: dados.VenceEm,
		PrimeiroNome: pedido.primeiroNome(), Email: dados.Comprador.Email, Destino: dados.Destino, Itens: []ResumoItem{}, Produtos: pedido.Produtos(), Total: pedido.Total(),
		Parcelas: configuracao.Dividir(pedido.Total(), dados.ParcelasMaximas), PodePagar: pedido.PodePagar(agora), Vencido: pedido.Vencido(agora), ADevolver: pedido.ADevolver(), Pagamento: pedido.resumirPagamento(),
		Entrega:        ResumoEntrega{ID: dados.Entrega.Servico, Nome: dados.Entrega.Nome, Valor: dados.Entrega.Valor, DiasMinimos: dados.Entrega.DiasMinimos, DiasMaximos: dados.Entrega.DiasMaximos, Rastreio: dados.Entrega.Rastreio},
		DiasParaPostar: dados.DiasParaPostar,
	}
	for _, pagamento := range dados.Pagamentos {
		resumo.Devolvido += pagamento.Devolvido
	}
	for _, item := range dados.Itens {
		resumo.Itens = append(resumo.Itens, ResumoItem{SKU: item.SKU, Nome: item.Nome, RotuloOpcao: item.RotuloOpcao, Opcao: item.Opcao, Foto: item.Foto, Quantidade: item.Quantidade, Total: item.Total()})
	}
	return resumo
}

func (pedido *Pedido) primeiroNome() string {
	nome, _, _ := strings.Cut(pedido.dados.Comprador.Nome, " ")
	return nome
}
