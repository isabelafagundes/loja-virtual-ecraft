package usecase

import (
	"context"
	"strings"
	"time"

	"ecraft/backend/domain/estoque"
	"ecraft/backend/domain/importacao"
	"ecraft/backend/domain/produto"
)

// Importar grava um produto da planilha e as quantidades dele, ou nada.
func (usecase *CadastroProdutoUseCase) Importar(contexto context.Context, planejado importacao.ProdutoPlanejado, responsavel string, agora time.Time) error {
	var skus []string
	for _, variacao := range planejado.Produto.Dados().Variacoes {
		if _, conta := planejado.Contagens[strings.ToLower(variacao.SKU)]; conta {
			skus = append(skus, variacao.SKU)
		}
	}
	return usecase.cadastro.Salvar(contexto, planejado.Produto, skus, func(item *estoque.Estoque) error {
		contagem := planejado.Contagens[strings.ToLower(item.Dados().SKU)]
		return item.Recontar(contagem.Visto, contagem.Saldo, importacao.Motivo, responsavel, agora)
	})
}

// JuntarFotos acrescenta ao produto as fotos que já foram enviadas.
func (usecase *CadastroProdutoUseCase) JuntarFotos(contexto context.Context, id string, arquivos []string) (*produto.Produto, error) {
	for _, arquivo := range arquivos {
		if !usecase.fotos.Existe(arquivo) {
			return nil, produto.NovoFotoNaoEncontrada()
		}
	}
	atual, erro := usecase.repo.ObterPorID(contexto, id)
	if erro != nil {
		return nil, erro
	}
	if erro := atual.JuntarFotos(arquivos); erro != nil {
		return nil, erro
	}
	if erro := usecase.repo.Salvar(contexto, atual); erro != nil {
		return nil, erro
	}
	return usecase.repo.ObterPorID(contexto, id)
}
