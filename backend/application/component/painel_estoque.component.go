package component

import (
	"context"
	"slices"
	"strings"

	"ecraft/backend/domain"
	"ecraft/backend/domain/administrador"
	"ecraft/backend/domain/estoque"
	"ecraft/backend/domain/produto"
)

const movimentacoesNaTela = 100

type EstoqueDoPainel struct {
	domain.ObjetoDeValor `json:"-"`
	Linha                LinhaDoEstoque         `json:"linha"`
	Historico            []estoque.Movimentacao `json:"historico"`
}

// ObterEstoque deixa de fora os arquivados: eles não são mais vendidos.
func (component *PainelComponent) ObterEstoque(contexto context.Context, texto string, soBaixo bool) ([]LinhaDoEstoque, error) {
	achados, erro := component.Cadastro.Buscar(contexto, texto)
	if erro != nil {
		return nil, erro
	}
	linhas, erro := component.linhasDoEstoque(contexto, slices.DeleteFunc(achados, func(item *produto.Produto) bool { return item.Dados().Situacao == produto.Arquivado }))
	if soBaixo {
		linhas = slices.DeleteFunc(linhas, func(linha LinhaDoEstoque) bool { return !linha.Baixo })
	}
	return linhas, erro
}

func (component *PainelComponent) ObterEstoqueDoSKU(contexto context.Context, sku string) (EstoqueDoPainel, error) {
	linha, erro := component.linhaDoSKU(contexto, sku)
	if erro != nil {
		return EstoqueDoPainel{}, erro
	}
	historico, erro := component.Vitrine.Estoques.ObterHistorico(contexto, linha.SKU, movimentacoesNaTela)
	return EstoqueDoPainel{Linha: linha, Historico: append([]estoque.Movimentacao{}, historico...)}, erro
}

func (component *PainelComponent) linhaDoSKU(contexto context.Context, sku string) (LinhaDoEstoque, error) {
	donos, erro := component.Vitrine.Produtos.ObterPorSKUs(contexto, []string{sku})
	if erro != nil {
		return LinhaDoEstoque{}, erro
	}
	linhas, erro := component.linhasDoEstoque(contexto, donos)
	if erro != nil {
		return LinhaDoEstoque{}, erro
	}
	for _, linha := range linhas {
		if strings.EqualFold(linha.SKU, sku) {
			return linha, nil
		}
	}
	return LinhaDoEstoque{}, estoque.NovoEstoqueNaoEncontrado()
}

// AjustarEstoque recebe o saldo que a pessoa via na tela, para não passar por cima de uma venda.
func (component *PainelComponent) AjustarEstoque(contexto context.Context, quem *administrador.Administrador, sku string, visto, saldo int, motivo string) (EstoqueDoPainel, error) {
	linha, erro := component.linhaDoSKU(contexto, sku)
	if erro != nil {
		return EstoqueDoPainel{}, erro
	}
	if erro := component.Vitrine.Estoques.Recontar(contexto, linha.SKU, visto, saldo, motivo, quem.Dados().Nome, component.Agora()); erro != nil {
		return EstoqueDoPainel{}, erro
	}
	return component.ObterEstoqueDoSKU(contexto, linha.SKU)
}
