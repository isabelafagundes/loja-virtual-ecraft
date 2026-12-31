package carrinho

import (
	"slices"
	"strings"

	"ecraft/backend/domain"
	"ecraft/backend/domain/configuracao"
	"ecraft/backend/domain/frete"
	"ecraft/backend/domain/produto"
)

// Oferta é a variação como está agora no catálogo.
type Oferta struct {
	domain.ObjetoDeValor
	Produto    *produto.Produto
	Variacao   produto.Variacao
	Disponivel int
}

type Situacao string

const (
	Normal Situacao = "normal"
	// Reduzido: havia menos peças do que ela pediu, e a quantidade baixou.
	Reduzido Situacao = "reduzido"
	Esgotado Situacao = "esgotado"
	// ForaDaLoja: o produto ou a opção foi arquivado ou excluído.
	ForaDaLoja Situacao = "fora-da-loja"
)

type ResumoItem struct {
	domain.ObjetoDeValor `json:"-"`
	ProdutoID            string          `json:"-"`
	SKU                  string          `json:"sku"`
	Endereco             string          `json:"endereco"`
	Nome                 string          `json:"nome"`
	RotuloOpcao          string          `json:"rotuloOpcao"`
	Opcao                string          `json:"opcao"`
	Foto                 produto.Foto    `json:"foto"`
	Preco                domain.Dinheiro `json:"precoCentavos"`
	// Quantidade é a que vai ser cobrada: zero se esgotou ou saiu da loja.
	Quantidade int             `json:"quantidade"`
	Disponivel int             `json:"disponivel"`
	Total      domain.Dinheiro `json:"totalCentavos"`
	Situacao   Situacao        `json:"situacao"`
}

type ResumoFreteGratis struct {
	domain.ObjetoDeValor `json:"-"`
	Minimo               domain.Dinheiro `json:"minimoCentavos"`
	Falta                domain.Dinheiro `json:"faltaCentavos"`
	// ValeNoEstado é falso se só alguns estados participam e o CEP não é de um deles, ou ainda não veio.
	ValeNoEstado bool `json:"valeNoEstado"`
}

type ResumoEntrega struct {
	domain.ObjetoDeValor `json:"-"`
	Opcoes               []frete.Opcao `json:"opcoes"`
	Escolhida            string        `json:"escolhida"`
	// Aviso explica por que não há opções: CEP errado ou serviço fora do ar.
	Aviso string `json:"aviso"`
}

type ResumoCarrinho struct {
	domain.ObjetoDeValor `json:"-"`
	Itens                []ResumoItem              `json:"itens"`
	Quantidade           int                       `json:"quantidade"`
	Produtos             domain.Dinheiro           `json:"produtosCentavos"`
	FreteGratis          ResumoFreteGratis         `json:"freteGratis"`
	Entrega              ResumoEntrega             `json:"entrega"`
	Total                domain.Dinheiro           `json:"totalCentavos"`
	Parcelamento         configuracao.Parcelamento `json:"parcelamento"`
	DiasParaPostar       int                       `json:"diasParaPostar"`
	pacote               frete.Pacote
}

// Pacote tem só o que vai ser cobrado.
func (resumo ResumoCarrinho) Pacote() frete.Pacote { return resumo.pacote }

// Calcular usa o preço e o estoque de agora. As ofertas têm o SKU em minúsculas como chave.
func (carrinho *Carrinho) Calcular(ofertas map[string]Oferta, regras *configuracao.Configuracao) ResumoCarrinho {
	resumo := ResumoCarrinho{Itens: []ResumoItem{}, Entrega: ResumoEntrega{Opcoes: []frete.Opcao{}}, DiasParaPostar: regras.Dados().DiasParaPostar}
	for _, pedido := range carrinho.dados.Itens {
		item := ResumoItem{SKU: pedido.SKU, Situacao: ForaDaLoja}
		if oferta, existe := ofertas[strings.ToLower(pedido.SKU)]; existe {
			dados := oferta.Produto.Dados()
			item = ResumoItem{ProdutoID: dados.ID, SKU: oferta.Variacao.SKU, Endereco: dados.Endereco, Nome: dados.Nome, RotuloOpcao: dados.RotuloOpcao, Opcao: oferta.Variacao.Opcao,
				Preco: oferta.Variacao.Preco, Disponivel: max(0, oferta.Disponivel), Situacao: ForaDaLoja}
			if len(dados.Fotos) > 0 {
				item.Foto = dados.Fotos[0]
			}
			if oferta.Produto.NaLoja() {
				item.Quantidade = min(pedido.Quantidade, item.Disponivel)
				switch {
				case item.Quantidade == 0:
					item.Situacao = Esgotado
				case item.Quantidade < pedido.Quantidade:
					item.Situacao = Reduzido
				default:
					item.Situacao = Normal
				}
				item.Total = item.Preco.Vezes(item.Quantidade)
				resumo.pacote = resumo.pacote.Com(oferta.Variacao, item.Quantidade)
			}
		}
		resumo.Itens = append(resumo.Itens, item)
		resumo.Quantidade += item.Quantidade
		resumo.Produtos += item.Total
	}
	resumo.FreteGratis = ResumoFreteGratis{Minimo: regras.Dados().FreteGratisMinimo, Falta: regras.FaltaParaFreteGratis(resumo.Produtos), ValeNoEstado: len(regras.Dados().FreteGratisEstados) == 0}
	return resumo.fechar(regras)
}

// ComEntrega escolhe o serviço pedido, ou o mais barato se ele não existir.
func (resumo ResumoCarrinho) ComEntrega(servicos []frete.Servico, estado, pedido string, regras *configuracao.Configuracao) ResumoCarrinho {
	participantes := regras.Dados().FreteGratisEstados
	resumo.FreteGratis.ValeNoEstado = len(participantes) == 0 || slices.Contains(participantes, estado)
	resumo.Entrega = ResumoEntrega{Opcoes: frete.Montar(servicos, resumo.Produtos, estado, regras)}
	for posicao, opcao := range resumo.Entrega.Opcoes {
		if posicao == 0 || opcao.ID == pedido {
			resumo.Entrega.Escolhida = opcao.ID
		}
	}
	return resumo.fechar(regras)
}

// SemEntrega continua mostrando os produtos quando o frete não pôde ser calculado.
func (resumo ResumoCarrinho) SemEntrega(aviso string) ResumoCarrinho {
	resumo.Entrega.Aviso = aviso
	return resumo
}

func (resumo ResumoCarrinho) fechar(regras *configuracao.Configuracao) ResumoCarrinho {
	resumo.Total = resumo.Produtos
	for _, opcao := range resumo.Entrega.Opcoes {
		if opcao.ID == resumo.Entrega.Escolhida {
			resumo.Total += opcao.Valor
		}
	}
	resumo.Parcelamento = regras.ParcelarTotal(resumo.Produtos, resumo.Total)
	return resumo
}
