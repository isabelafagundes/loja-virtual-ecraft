package repo

import (
	"context"
	"database/sql"
	"slices"

	"ecraft/backend/domain/estoque"
	"ecraft/backend/domain/produto"
	"ecraft/backend/infrastructure/banco"
)

type CadastroProdutoMySQLService struct{ banco *sql.DB }

func NovoCadastroProdutoMySQLService(banco *sql.DB) *CadastroProdutoMySQLService {
	return &CadastroProdutoMySQLService{banco: banco}
}

func (service *CadastroProdutoMySQLService) Salvar(contexto context.Context, novo *produto.Produto, skus []string, mudar func(*estoque.Estoque) error) error {
	// A mesma ordem dos pedidos, para um não travar o outro.
	skus = slices.Sorted(slices.Values(skus))
	return banco.Transacao(contexto, service.banco, func(transacao *sql.Tx) error {
		if erro := salvarProduto(contexto, transacao, novo.Dados()); erro != nil {
			return erro
		}
		for _, sku := range skus {
			// O SKU pode ter sido de outra opção no passado. O histórico dele continua.
			if _, erro := transacao.ExecContext(contexto, "INSERT INTO estoque (sku, saldo) VALUES (?, 0) ON DUPLICATE KEY UPDATE saldo = saldo", sku); erro != nil {
				return erro
			}
		}
		estoques, erro := travarEstoques(contexto, transacao, skus)
		if erro != nil {
			return erro
		}
		for _, item := range estoques {
			if erro := mudar(item); erro != nil {
				return erro
			}
			if erro := gravarEstoque(contexto, transacao, item.Dados()); erro != nil {
				return erro
			}
		}
		return nil
	})
}
