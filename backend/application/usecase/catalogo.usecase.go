// Package usecase guarda as operações de cada agregado.
package usecase

import (
	"context"
	"strings"
	"time"

	"ecraft/backend/application/repo"
	"ecraft/backend/domain/configuracao"
	"ecraft/backend/domain/departamento"
	"ecraft/backend/domain/estoque"
	"ecraft/backend/domain/produto"
)

// Cada palavra a mais deixa a busca mais pesada.
const palavrasNaBusca = 8

type ProdutoUseCase struct{ repo repo.ProdutoRepo }

func NovoProdutoUseCase(repo repo.ProdutoRepo) *ProdutoUseCase { return &ProdutoUseCase{repo} }

func (usecase *ProdutoUseCase) ObterNaLoja(contexto context.Context) ([]*produto.Produto, error) {
	return naLoja(usecase.repo.ObterTodos(contexto))
}

func (usecase *ProdutoUseCase) BuscarNaLoja(contexto context.Context, texto string) ([]*produto.Produto, error) {
	palavras := strings.Fields(texto)
	return naLoja(usecase.repo.Buscar(contexto, strings.Join(palavras[:min(len(palavras), palavrasNaBusca)], " ")))
}

// ObterPorSKUs traz também o que saiu da loja, para o carrinho saber dizer o nome.
func (usecase *ProdutoUseCase) ObterPorSKUs(contexto context.Context, skus []string) ([]*produto.Produto, error) {
	return usecase.repo.ObterPorSKUs(contexto, skus)
}

// ObterNaLojaPorEndereco trata rascunho e arquivado como se não existissem.
func (usecase *ProdutoUseCase) ObterNaLojaPorEndereco(contexto context.Context, endereco string) (*produto.Produto, error) {
	achado, erro := usecase.repo.ObterPorEndereco(contexto, endereco)
	if erro != nil {
		return nil, erro
	}
	if !achado.NaLoja() {
		return nil, produto.NovoProdutoNaoEncontrado()
	}
	return achado, nil
}

func naLoja(todos []*produto.Produto, erro error) ([]*produto.Produto, error) {
	if erro != nil {
		return nil, erro
	}
	var publicados []*produto.Produto
	for _, item := range todos {
		if item.NaLoja() {
			publicados = append(publicados, item)
		}
	}
	return publicados, nil
}

type DepartamentoUseCase struct{ repo repo.DepartamentoRepo }

func NovoDepartamentoUseCase(repo repo.DepartamentoRepo) *DepartamentoUseCase {
	return &DepartamentoUseCase{repo}
}

func (usecase *DepartamentoUseCase) ObterTodos(contexto context.Context) ([]*departamento.Departamento, error) {
	return usecase.repo.ObterTodos(contexto)
}

func (usecase *DepartamentoUseCase) ObterPorID(contexto context.Context, id string) (*departamento.Departamento, error) {
	return usecase.repo.ObterPorID(contexto, id)
}

func (usecase *DepartamentoUseCase) Salvar(contexto context.Context, novo *departamento.Departamento) error {
	return usecase.repo.Salvar(contexto, novo)
}

func (usecase *DepartamentoUseCase) Excluir(contexto context.Context, id string) error {
	return usecase.repo.Excluir(contexto, id)
}

// Conferir devolve erro se o departamento ou o subdepartamento não existir.
func (usecase *DepartamentoUseCase) Conferir(contexto context.Context, id, sub string) error {
	achado, erro := usecase.repo.ObterPorID(contexto, id)
	if erro != nil {
		return erro
	}
	if sub == "" {
		return nil
	}
	for _, existente := range achado.Dados().Subdepartamentos {
		if existente.ID == sub {
			return nil
		}
	}
	return departamento.NovoDepartamentoNaoEncontrado()
}

type EstoqueUseCase struct{ repo repo.EstoqueRepo }

func NovoEstoqueUseCase(repo repo.EstoqueRepo) *EstoqueUseCase { return &EstoqueUseCase{repo} }

func (usecase *EstoqueUseCase) ObterVarios(contexto context.Context, skus []string) ([]*estoque.Estoque, error) {
	return usecase.repo.ObterVarios(contexto, skus)
}

func (usecase *EstoqueUseCase) ObterHistorico(contexto context.Context, sku string, limite int) ([]estoque.Movimentacao, error) {
	return usecase.repo.ObterHistorico(contexto, sku, limite)
}

// Recontar abre o estoque se ele ainda não existe. Quem chama confere se o SKU é de um produto.
func (usecase *EstoqueUseCase) Recontar(contexto context.Context, sku string, visto, saldo int, motivo, responsavel string, agora time.Time) error {
	novo, erro := estoque.CriarEstoque(sku)
	if erro != nil {
		return erro
	}
	if erro := usecase.repo.Criar(contexto, novo); erro != nil {
		return erro
	}
	return usecase.repo.Alterar(contexto, sku, func(atual *estoque.Estoque) error {
		return atual.Recontar(visto, saldo, motivo, responsavel, agora)
	})
}

// ObterDisponiveis diz quantas peças de cada SKU podem ser vendidas. As chaves são os SKUs pedidos.
func (usecase *EstoqueUseCase) ObterDisponiveis(contexto context.Context, skus []string) (map[string]int, error) {
	estoques, erro := usecase.repo.ObterVarios(contexto, skus)
	if erro != nil {
		return nil, erro
	}
	porSKU := map[string]int{}
	for _, item := range estoques {
		porSKU[strings.ToLower(item.Dados().SKU)] = item.Disponivel()
	}
	disponiveis := map[string]int{}
	for _, sku := range skus {
		disponiveis[sku] = porSKU[strings.ToLower(sku)]
	}
	return disponiveis, nil
}

type ConfiguracaoUseCase struct{ repo repo.ConfiguracaoRepo }

func NovoConfiguracaoUseCase(repo repo.ConfiguracaoRepo) *ConfiguracaoUseCase {
	return &ConfiguracaoUseCase{repo}
}

func (usecase *ConfiguracaoUseCase) Obter(contexto context.Context) (*configuracao.Configuracao, error) {
	return usecase.repo.Obter(contexto)
}

func (usecase *ConfiguracaoUseCase) Salvar(contexto context.Context, dados configuracao.Dados) error {
	nova, erro := configuracao.CriarConfiguracao(dados)
	if erro != nil {
		return erro
	}
	return usecase.repo.Salvar(contexto, nova)
}
