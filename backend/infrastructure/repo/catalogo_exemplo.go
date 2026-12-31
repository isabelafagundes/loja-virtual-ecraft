package repo

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"time"

	contratos "ecraft/backend/application/repo"
	"ecraft/backend/domain/departamento"
	"ecraft/backend/domain/estoque"
	"ecraft/backend/domain/produto"
)

//go:embed catalogo_exemplo.json
var catalogoExemplo []byte

// CarregarExemplo grava o catálogo fictício do protótipo, passando pelas mesmas
// regras de um cadastro de verdade. Serve para o mock e para o MySQL.
func CarregarExemplo(contexto context.Context, agora time.Time, departamentos contratos.DepartamentoRepo, produtos contratos.ProdutoRepo, estoques contratos.EstoqueRepo) error {
	var exemplo struct {
		Departamentos []departamento.Dados
		Produtos      []struct {
			produto.Dados
			Novidade bool
		}
		Estoques map[string]int
	}
	if erro := json.Unmarshal(catalogoExemplo, &exemplo); erro != nil {
		return fmt.Errorf("catálogo de exemplo: %w", erro)
	}
	for _, dados := range exemplo.Departamentos {
		novo, erro := departamento.CriarDepartamento(dados)
		if erro != nil {
			return fmt.Errorf("departamento %s: %w", dados.ID, erro)
		}
		if erro := departamentos.Salvar(contexto, novo); erro != nil {
			return erro
		}
	}
	for _, dados := range exemplo.Produtos {
		// Rodar de novo volta o produto ao que era.
		if atual, erro := produtos.ObterPorID(contexto, dados.ID); erro == nil {
			dados.Versao = atual.Dados().Versao
		}
		novo, erro := produto.CriarProduto(dados.Dados)
		if erro != nil {
			return fmt.Errorf("produto %s: %w", dados.Codigo, erro)
		}
		publicacao := agora.AddDate(0, -6, 0)
		if dados.Novidade {
			publicacao = agora.AddDate(0, 0, -1)
		}
		if erro := novo.Publicar(publicacao); erro != nil {
			return fmt.Errorf("produto %s: %w", dados.Codigo, erro)
		}
		if erro := produtos.Salvar(contexto, novo); erro != nil {
			return erro
		}
	}
	for sku, saldo := range exemplo.Estoques {
		novo, erro := estoque.CriarEstoque(sku)
		if erro != nil {
			return erro
		}
		if erro := novo.Ajustar(saldo, "Catálogo de exemplo", "sistema", agora); erro != nil {
			return fmt.Errorf("estoque %s: %w", sku, erro)
		}
		if erro := estoques.Criar(contexto, novo); erro != nil {
			return erro
		}
	}
	return nil
}
