package component

import (
	"context"
	"errors"
	"strings"

	"ecraft/backend/application/service"
	"ecraft/backend/application/usecase"
	"ecraft/backend/domain"
	"ecraft/backend/domain/carrinho"
	"ecraft/backend/domain/frete"
)

type CarrinhoComponent struct {
	Produtos     *usecase.ProdutoUseCase
	Estoques     *usecase.EstoqueUseCase
	Configuracao *usecase.ConfiguracaoUseCase
	Frete        service.FreteService
}

// PedidoDeCalculo é o que o navegador manda. Preço nunca vem de lá.
type PedidoDeCalculo struct {
	carrinho.Dados
	CEP     string `json:"cep"`
	Servico string `json:"servico"`
}

// Calcular serve ao carrinho e ao frete da página do produto. Um problema no frete
// vira aviso, para a cliente não perder de vista os produtos.
func (component *CarrinhoComponent) Calcular(contexto context.Context, pedido PedidoDeCalculo) (carrinho.ResumoCarrinho, error) {
	atual, erro := carrinho.CriarCarrinho(pedido.Dados)
	if erro != nil {
		return carrinho.ResumoCarrinho{}, erro
	}
	regras, erro := component.Configuracao.Obter(contexto)
	if erro != nil {
		return carrinho.ResumoCarrinho{}, erro
	}
	ofertas, erro := component.ofertas(contexto, atual)
	if erro != nil {
		return carrinho.ResumoCarrinho{}, erro
	}
	resumo := atual.Calcular(ofertas, regras)
	if pedido.CEP == "" || resumo.Quantidade == 0 {
		return resumo, nil
	}
	destino, erro := frete.CriarCEP(pedido.CEP)
	if erro != nil {
		return resumo.SemEntrega(erro.Error()), nil
	}
	servicos, erro := component.Frete.Cotar(contexto, destino, resumo.Pacote())
	var conhecido domain.ErroDominio
	if errors.As(erro, &conhecido) {
		return resumo.SemEntrega(conhecido.Error()), nil
	}
	if erro != nil {
		return carrinho.ResumoCarrinho{}, erro
	}
	if len(servicos) == 0 {
		return resumo.SemEntrega("Nenhuma entrega atende este CEP. Fale com a gente para combinar."), nil
	}
	return resumo.ComEntrega(servicos, destino.Estado(), pedido.Servico, regras), nil
}

func (component *CarrinhoComponent) ofertas(contexto context.Context, atual *carrinho.Carrinho) (map[string]carrinho.Oferta, error) {
	var skus []string
	for _, item := range atual.Dados().Itens {
		skus = append(skus, item.SKU)
	}
	ofertas := map[string]carrinho.Oferta{}
	if len(skus) == 0 {
		return ofertas, nil
	}
	produtos, erro := component.Produtos.ObterPorSKUs(contexto, skus)
	if erro != nil {
		return nil, erro
	}
	disponiveis, erro := component.Estoques.ObterDisponiveis(contexto, skus)
	if erro != nil {
		return nil, erro
	}
	for _, sku := range skus {
		for _, achado := range produtos {
			for _, variacao := range achado.Dados().Variacoes {
				if strings.EqualFold(variacao.SKU, sku) {
					ofertas[strings.ToLower(sku)] = carrinho.Oferta{Produto: achado, Variacao: variacao, Disponivel: disponiveis[sku]}
				}
			}
		}
	}
	return ofertas, nil
}
