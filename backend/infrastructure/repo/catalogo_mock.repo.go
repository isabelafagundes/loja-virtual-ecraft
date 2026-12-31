// Package repo guarda as implementações dos contratos de application/repo.
package repo

import (
	"cmp"
	"context"
	"slices"
	"strings"
	"sync"

	"ecraft/backend/domain/configuracao"
	"ecraft/backend/domain/departamento"
	"ecraft/backend/domain/estoque"
	"ecraft/backend/domain/produto"
)

// Os mocks guardam os dados na memória e não os objetos, para que mudar um
// agregado sem salvar não tenha efeito, como num banco de verdade.

type ProdutoMockRepo struct {
	trava         sync.RWMutex
	porID         map[string]produto.Dados
	departamentos *DepartamentoMockRepo
}

// NovoProdutoMockRepo usa os departamentos para achar um produto pelo nome deles.
func NovoProdutoMockRepo(departamentos *DepartamentoMockRepo) *ProdutoMockRepo {
	return &ProdutoMockRepo{porID: map[string]produto.Dados{}, departamentos: departamentos}
}

func (repo *ProdutoMockRepo) ObterTodos(context.Context) ([]*produto.Produto, error) {
	repo.trava.RLock()
	defer repo.trava.RUnlock()
	var todos []*produto.Produto
	for _, dados := range repo.porID {
		todos = append(todos, produto.CarregarProduto(dados))
	}
	slices.SortFunc(todos, func(a, b *produto.Produto) int { return cmp.Compare(a.Dados().Codigo, b.Dados().Codigo) })
	return todos, nil
}

func (repo *ProdutoMockRepo) ObterPorID(_ context.Context, id string) (*produto.Produto, error) {
	repo.trava.RLock()
	defer repo.trava.RUnlock()
	dados, existe := repo.porID[id]
	if !existe {
		return nil, produto.NovoProdutoNaoEncontrado()
	}
	return produto.CarregarProduto(dados), nil
}

func (repo *ProdutoMockRepo) ObterPorEndereco(_ context.Context, endereco string) (*produto.Produto, error) {
	repo.trava.RLock()
	defer repo.trava.RUnlock()
	for _, dados := range repo.porID {
		if dados.Endereco == endereco {
			return produto.CarregarProduto(dados), nil
		}
	}
	return nil, produto.NovoProdutoNaoEncontrado()
}

func (repo *ProdutoMockRepo) ObterPorSKUs(contexto context.Context, skus []string) ([]*produto.Produto, error) {
	todos, _ := repo.ObterTodos(contexto)
	return slices.DeleteFunc(todos, func(item *produto.Produto) bool {
		return !slices.ContainsFunc(item.Dados().Variacoes, func(variacao produto.Variacao) bool {
			return slices.ContainsFunc(skus, func(sku string) bool { return strings.EqualFold(sku, variacao.SKU) })
		})
	}), nil
}

func (repo *ProdutoMockRepo) Buscar(contexto context.Context, texto string) ([]*produto.Produto, error) {
	palavras := strings.Fields(simplificar(texto))
	if len(palavras) == 0 {
		return nil, nil
	}
	nomes := map[string]string{}
	menu, _ := repo.departamentos.ObterTodos(contexto)
	for _, item := range menu {
		dados := item.Dados()
		nomes[dados.ID] = dados.Nome
		for _, sub := range dados.Subdepartamentos {
			nomes[dados.ID+"/"+sub.ID] = sub.Nome
		}
	}
	todos, _ := repo.ObterTodos(contexto)
	return slices.DeleteFunc(todos, func(item *produto.Produto) bool {
		dados := item.Dados()
		partes := []string{dados.Nome, dados.Codigo, dados.Marca}
		for _, variacao := range dados.Variacoes {
			partes = append(partes, variacao.SKU)
		}
		for _, chave := range slices.Concat(dados.Departamentos, dados.Subdepartamentos) {
			partes = append(partes, nomes[chave])
		}
		// A quebra de linha impede que uma palavra case com o fim de um campo e o começo do outro.
		conteudo := simplificar(strings.Join(partes, "\n"))
		return slices.ContainsFunc(palavras, func(palavra string) bool { return !strings.Contains(conteudo, palavra) })
	}), nil
}

var semAcentos = strings.NewReplacer("á", "a", "à", "a", "â", "a", "ã", "a", "ä", "a", "é", "e", "è", "e", "ê", "e", "ë", "e",
	"í", "i", "ì", "i", "î", "i", "ï", "i", "ó", "o", "ò", "o", "ô", "o", "õ", "o", "ö", "o", "ú", "u", "ù", "u", "û", "u", "ü", "u", "ç", "c", "ñ", "n")

func simplificar(texto string) string { return semAcentos.Replace(strings.ToLower(texto)) }

func (repo *ProdutoMockRepo) Salvar(_ context.Context, novo *produto.Produto) error {
	repo.trava.Lock()
	defer repo.trava.Unlock()
	dados := novo.Dados()
	for id, outro := range repo.porID {
		if id == dados.ID {
			continue
		}
		if strings.EqualFold(outro.Codigo, dados.Codigo) {
			return produto.NovoCodigoRepetido(dados.Codigo)
		}
		if outro.Endereco == dados.Endereco {
			return produto.NovoCodigoRepetido(dados.Endereco)
		}
		for _, variacao := range dados.Variacoes {
			if slices.ContainsFunc(outro.Variacoes, func(existente produto.Variacao) bool { return strings.EqualFold(existente.SKU, variacao.SKU) }) {
				return produto.NovoCodigoRepetido(variacao.SKU)
			}
		}
	}
	if repo.porID[dados.ID].Versao != dados.Versao {
		return produto.NovoProdutoMudou()
	}
	dados.Versao++
	repo.porID[dados.ID] = dados
	return nil
}

func (repo *ProdutoMockRepo) Excluir(_ context.Context, id string) error {
	repo.trava.Lock()
	defer repo.trava.Unlock()
	if _, existe := repo.porID[id]; !existe {
		return produto.NovoProdutoNaoEncontrado()
	}
	delete(repo.porID, id)
	return nil
}

type DepartamentoMockRepo struct {
	trava sync.RWMutex
	porID map[string]departamento.Dados
}

func NovoDepartamentoMockRepo() *DepartamentoMockRepo {
	return &DepartamentoMockRepo{porID: map[string]departamento.Dados{}}
}

func (repo *DepartamentoMockRepo) ObterTodos(context.Context) ([]*departamento.Departamento, error) {
	repo.trava.RLock()
	defer repo.trava.RUnlock()
	var todos []*departamento.Departamento
	for _, dados := range repo.porID {
		todos = append(todos, departamento.CarregarDepartamento(dados))
	}
	slices.SortFunc(todos, func(a, b *departamento.Departamento) int {
		return cmp.Or(cmp.Compare(a.Dados().Ordem, b.Dados().Ordem), cmp.Compare(a.Dados().ID, b.Dados().ID))
	})
	return todos, nil
}

func (repo *DepartamentoMockRepo) ObterPorID(_ context.Context, id string) (*departamento.Departamento, error) {
	repo.trava.RLock()
	defer repo.trava.RUnlock()
	dados, existe := repo.porID[id]
	if !existe {
		return nil, departamento.NovoDepartamentoNaoEncontrado()
	}
	return departamento.CarregarDepartamento(dados), nil
}

func (repo *DepartamentoMockRepo) Salvar(_ context.Context, novo *departamento.Departamento) error {
	repo.trava.Lock()
	defer repo.trava.Unlock()
	repo.porID[novo.Dados().ID] = novo.Dados()
	return nil
}

func (repo *DepartamentoMockRepo) Excluir(_ context.Context, id string) error {
	repo.trava.Lock()
	defer repo.trava.Unlock()
	if _, existe := repo.porID[id]; !existe {
		return departamento.NovoDepartamentoNaoEncontrado()
	}
	delete(repo.porID, id)
	return nil
}

type EstoqueMockRepo struct {
	trava  sync.RWMutex
	porSKU map[string]estoque.Dados
	// historico vem do mais novo para o mais antigo.
	historico map[string][]estoque.Movimentacao
}

func NovoEstoqueMockRepo() *EstoqueMockRepo {
	return &EstoqueMockRepo{porSKU: map[string]estoque.Dados{}, historico: map[string][]estoque.Movimentacao{}}
}

func (repo *EstoqueMockRepo) ObterPorSKU(_ context.Context, sku string) (*estoque.Estoque, error) {
	repo.trava.RLock()
	defer repo.trava.RUnlock()
	dados, existe := repo.porSKU[strings.ToLower(sku)]
	if !existe {
		return nil, estoque.NovoEstoqueNaoEncontrado()
	}
	return estoque.CarregarEstoque(dados), nil
}

func (repo *EstoqueMockRepo) ObterVarios(_ context.Context, skus []string) ([]*estoque.Estoque, error) {
	repo.trava.RLock()
	defer repo.trava.RUnlock()
	var achados []*estoque.Estoque
	for _, sku := range skus {
		if dados, existe := repo.porSKU[strings.ToLower(sku)]; existe {
			achados = append(achados, estoque.CarregarEstoque(dados))
		}
	}
	return achados, nil
}

func (repo *EstoqueMockRepo) Criar(_ context.Context, novo *estoque.Estoque) error {
	repo.trava.Lock()
	defer repo.trava.Unlock()
	if _, existe := repo.porSKU[strings.ToLower(novo.Dados().SKU)]; !existe {
		repo.guardar(novo)
	}
	return nil
}

func (repo *EstoqueMockRepo) Alterar(_ context.Context, sku string, mudar func(*estoque.Estoque) error) error {
	repo.trava.Lock()
	defer repo.trava.Unlock()
	dados, existe := repo.porSKU[strings.ToLower(sku)]
	if !existe {
		return estoque.NovoEstoqueNaoEncontrado()
	}
	atual := estoque.CarregarEstoque(dados)
	if erro := mudar(atual); erro != nil {
		return erro
	}
	repo.guardar(atual)
	return nil
}

func (repo *EstoqueMockRepo) guardar(item *estoque.Estoque) {
	dados := item.Dados()
	for _, movimentacao := range dados.Movimentacoes {
		chave := strings.ToLower(dados.SKU)
		repo.historico[chave] = slices.Insert(repo.historico[chave], 0, movimentacao)
	}
	dados.Movimentacoes = nil // já gravadas: ao carregar, vêm só as novas
	repo.porSKU[strings.ToLower(dados.SKU)] = dados
}

func (repo *EstoqueMockRepo) ObterHistorico(_ context.Context, sku string, limite int) ([]estoque.Movimentacao, error) {
	repo.trava.RLock()
	defer repo.trava.RUnlock()
	historico := repo.historico[strings.ToLower(sku)]
	return slices.Clone(historico[:min(limite, len(historico))]), nil
}

type ConfiguracaoMockRepo struct {
	trava sync.RWMutex
	atual configuracao.Dados
}

func NovoConfiguracaoMockRepo() *ConfiguracaoMockRepo {
	return &ConfiguracaoMockRepo{atual: configuracao.Padrao().Dados()}
}

func (repo *ConfiguracaoMockRepo) Obter(context.Context) (*configuracao.Configuracao, error) {
	repo.trava.RLock()
	defer repo.trava.RUnlock()
	return configuracao.CarregarConfiguracao(repo.atual), nil
}

func (repo *ConfiguracaoMockRepo) Salvar(_ context.Context, nova *configuracao.Configuracao) error {
	repo.trava.Lock()
	defer repo.trava.Unlock()
	repo.atual = nova.Dados()
	return nil
}
