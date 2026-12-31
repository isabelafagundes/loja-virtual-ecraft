// Package repo traz só os contratos. As implementações ficam em infrastructure/repo.
package repo

import (
	"context"

	"ecraft/backend/domain/configuracao"
	"ecraft/backend/domain/departamento"
	"ecraft/backend/domain/estoque"
	"ecraft/backend/domain/produto"
)

// ProdutoRepo recusa com CodigoRepetido um código, SKU ou endereço de outro produto.
type ProdutoRepo interface {
	ObterTodos(contexto context.Context) ([]*produto.Produto, error)
	ObterPorID(contexto context.Context, id string) (*produto.Produto, error)
	ObterPorEndereco(contexto context.Context, endereco string) (*produto.Produto, error)
	// ObterPorSKUs traz também rascunhos e arquivados. SKU que não existe é ignorado.
	ObterPorSKUs(contexto context.Context, skus []string) ([]*produto.Produto, error)
	// Buscar acha os produtos que têm todas as palavras no nome, no código, na marca
	// ou no departamento, sem diferenciar acentos e maiúsculas. Texto vazio não acha nada.
	Buscar(contexto context.Context, texto string) ([]*produto.Produto, error)
	// Salvar recusa com ProdutoMudou quem parte de uma versão antiga. Depois de salvar, leia de novo.
	Salvar(contexto context.Context, produto *produto.Produto) error
	Excluir(contexto context.Context, id string) error
}

type DepartamentoRepo interface {
	// ObterTodos vem na ordem do menu.
	ObterTodos(contexto context.Context) ([]*departamento.Departamento, error)
	ObterPorID(contexto context.Context, id string) (*departamento.Departamento, error)
	Salvar(contexto context.Context, departamento *departamento.Departamento) error
	Excluir(contexto context.Context, id string) error
}

// EstoqueRepo trata o SKU sem diferenciar maiúsculas.
type EstoqueRepo interface {
	ObterPorSKU(contexto context.Context, sku string) (*estoque.Estoque, error)
	// ObterVarios ignora os SKUs que não existem.
	ObterVarios(contexto context.Context, skus []string) ([]*estoque.Estoque, error)
	// Criar não mexe num estoque que já existe, para uma importação não apagar vendas.
	Criar(contexto context.Context, estoque *estoque.Estoque) error
	// Alterar carrega, muda e grava sem que outra venda entre no meio. É o único
	// jeito de mudar um saldo. Se mudar devolver erro, nada é gravado.
	// A função mudar pode rodar mais de uma vez, então só deve mexer no estoque recebido.
	Alterar(contexto context.Context, sku string, mudar func(*estoque.Estoque) error) error
	// ObterHistorico traz as últimas mudanças de saldo, da mais nova para a mais antiga.
	ObterHistorico(contexto context.Context, sku string, limite int) ([]estoque.Movimentacao, error)
}

// ConfiguracaoRepo devolve o padrão enquanto nada foi salvo.
type ConfiguracaoRepo interface {
	Obter(contexto context.Context) (*configuracao.Configuracao, error)
	Salvar(contexto context.Context, configuracao *configuracao.Configuracao) error
}
