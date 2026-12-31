package usecase

import (
	"context"
	"crypto/rand"
	"errors"
	"strings"
	"time"

	"ecraft/backend/application/repo"
	"ecraft/backend/application/service"
	"ecraft/backend/domain"
	"ecraft/backend/domain/estoque"
	"ecraft/backend/domain/produto"
)

// CadastroProdutoUseCase é o que a família faz com um produto. A loja usa o ProdutoUseCase.
type CadastroProdutoUseCase struct {
	repo     repo.ProdutoRepo
	cadastro service.CadastroProdutoService
	fotos    service.ArmazenamentoFotoService
}

func NovoCadastroProdutoUseCase(repo repo.ProdutoRepo, cadastro service.CadastroProdutoService, fotos service.ArmazenamentoFotoService) *CadastroProdutoUseCase {
	return &CadastroProdutoUseCase{repo, cadastro, fotos}
}

// Buscar traz também rascunhos e arquivados. Sem texto, traz todos.
func (usecase *CadastroProdutoUseCase) Buscar(contexto context.Context, texto string) ([]*produto.Produto, error) {
	palavras := strings.Fields(texto)
	if len(palavras) == 0 {
		return usecase.repo.ObterTodos(contexto)
	}
	return usecase.repo.Buscar(contexto, strings.Join(palavras[:min(len(palavras), palavrasNaBusca)], " "))
}

func (usecase *CadastroProdutoUseCase) ObterPorID(contexto context.Context, id string) (*produto.Produto, error) {
	return usecase.repo.ObterPorID(contexto, id)
}

// Copiar devolve um rascunho preenchido, que só existe depois de salvo.
func (usecase *CadastroProdutoUseCase) Copiar(contexto context.Context, id string) (produto.Dados, error) {
	todos, erro := usecase.repo.ObterTodos(contexto)
	if erro != nil {
		return produto.Dados{}, erro
	}
	usados := map[string]bool{}
	var original *produto.Produto
	for _, item := range todos {
		dados := item.Dados()
		usados[strings.ToLower(dados.Codigo)] = true
		for _, variacao := range dados.Variacoes {
			usados[strings.ToLower(variacao.SKU)] = true
		}
		if dados.ID == id {
			original = item
		}
	}
	if original == nil {
		return produto.Dados{}, produto.NovoProdutoNaoEncontrado()
	}
	return original.Duplicar(func(codigo string) bool { return usados[strings.ToLower(codigo)] })
}

// Salvar cria quando não há ID. A primeira quantidade só vale para as opções novas:
// as que já existem mudam na tela de estoque, com motivo.
func (usecase *CadastroProdutoUseCase) Salvar(contexto context.Context, dados produto.Dados, quantidades map[string]int, responsavel string, agora time.Time) (*produto.Produto, error) {
	var atual *produto.Produto
	conhecidos, fotosConhecidas := map[string]bool{}, map[string]bool{}
	if dados.ID != "" {
		guardado, erro := usecase.repo.ObterPorID(contexto, dados.ID)
		if erro != nil {
			return nil, erro
		}
		if guardado.Dados().Versao != dados.Versao {
			return nil, produto.NovoProdutoMudou()
		}
		atual = guardado
		for _, variacao := range guardado.Dados().Variacoes {
			conhecidos[strings.ToLower(variacao.SKU)] = true
		}
		for _, foto := range guardado.Dados().Fotos {
			fotosConhecidas[foto.Arquivo] = true
		}
	}
	for _, foto := range dados.Fotos {
		if !fotosConhecidas[foto.Arquivo] && !usecase.fotos.Existe(foto.Arquivo) {
			return nil, produto.NovoFotoNaoEncontrada()
		}
	}
	endereco, erro := usecase.escolherEndereco(contexto, dados)
	if erro != nil {
		return nil, erro
	}
	dados.Endereco = endereco
	if atual == nil {
		dados.ID, dados.Versao = rand.Text(), 0
		atual, erro = produto.CriarProduto(dados)
	} else {
		erro = atual.Editar(dados)
	}
	if erro != nil {
		return nil, erro
	}
	porSKU, novos := map[string]int{}, []string{}
	for sku, quantidade := range quantidades {
		porSKU[strings.ToLower(strings.TrimSpace(sku))] = quantidade
	}
	for _, variacao := range atual.Dados().Variacoes {
		if !conhecidos[strings.ToLower(variacao.SKU)] {
			novos = append(novos, variacao.SKU)
		}
	}
	erro = usecase.cadastro.Salvar(contexto, atual, novos, func(item *estoque.Estoque) error {
		return item.Ajustar(porSKU[strings.ToLower(item.Dados().SKU)], "Estoque inicial", responsavel, agora)
	})
	if erro != nil {
		return nil, erro
	}
	return usecase.repo.ObterPorID(contexto, atual.Dados().ID)
}

// escolherEndereco tira o endereço do nome. Se outro produto já usa, põe o código junto.
func (usecase *CadastroProdutoUseCase) escolherEndereco(contexto context.Context, dados produto.Dados) (string, error) {
	opcoes := dados.Enderecos()
	for _, endereco := range opcoes {
		dono, erro := usecase.repo.ObterPorEndereco(contexto, endereco)
		if errors.As(erro, new(produto.ProdutoNaoEncontrado)) {
			return endereco, nil
		}
		if erro != nil {
			return "", erro
		}
		if dono.Dados().ID == dados.ID {
			return endereco, nil
		}
	}
	return "", domain.NovoDadoErrado("nome", "Use letras ou números no nome e no código do produto.")
}

func (usecase *CadastroProdutoUseCase) MudarSituacao(contexto context.Context, id string, versao int, situacao produto.Situacao, agora time.Time) (*produto.Produto, error) {
	atual, erro := usecase.repo.ObterPorID(contexto, id)
	if erro != nil {
		return nil, erro
	}
	if atual.Dados().Versao != versao {
		return nil, produto.NovoProdutoMudou()
	}
	if erro := atual.MudarSituacao(situacao, agora); erro != nil {
		return nil, erro
	}
	if erro := usecase.repo.Salvar(contexto, atual); erro != nil {
		return nil, erro
	}
	return usecase.repo.ObterPorID(contexto, id)
}
