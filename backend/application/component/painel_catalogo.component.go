package component

import (
	"context"
	"errors"
	"slices"
	"strings"

	"ecraft/backend/domain"
	"ecraft/backend/domain/administrador"
	"ecraft/backend/domain/departamento"
	"ecraft/backend/domain/produto"
)

// ProdutoNaLista é uma linha da tela de produtos.
type ProdutoNaLista struct {
	domain.ObjetoDeValor `json:"-"`
	ID                   string           `json:"id"`
	Codigo               string           `json:"codigo"`
	Nome                 string           `json:"nome"`
	Foto                 produto.Foto     `json:"foto"`
	Preco                domain.Dinheiro  `json:"precoCentavos"`
	Opcoes               int              `json:"opcoes"`
	Situacao             produto.Situacao `json:"situacao"`
	Saldao               bool             `json:"saldao"`
}

type ProdutoDoPainel struct {
	domain.ObjetoDeValor `json:"-"`
	Produto              produto.Dados `json:"produto"`
	// Pendencias é o que falta para publicar.
	Pendencias []string `json:"pendencias"`
	// Disponiveis são as peças que podem ser vendidas de cada SKU.
	Disponiveis map[string]int `json:"disponiveis"`
}

func (component *PainelComponent) ObterProdutos(contexto context.Context, texto string, situacao produto.Situacao) ([]ProdutoNaLista, error) {
	achados, erro := component.Cadastro.Buscar(contexto, texto)
	if erro != nil {
		return nil, erro
	}
	lista := []ProdutoNaLista{}
	for _, item := range achados {
		dados := item.Dados()
		if situacao != "" && dados.Situacao != situacao {
			continue
		}
		linha := ProdutoNaLista{ID: dados.ID, Codigo: dados.Codigo, Nome: dados.Nome, Preco: item.Principal().Preco, Opcoes: len(dados.Variacoes), Situacao: dados.Situacao, Saldao: dados.Saldao}
		if len(dados.Fotos) > 0 {
			linha.Foto = dados.Fotos[0]
		}
		lista = append(lista, linha)
	}
	return lista, nil
}

func (component *PainelComponent) ObterProduto(contexto context.Context, id string) (ProdutoDoPainel, error) {
	return component.montarProduto(contexto)(component.Cadastro.ObterPorID(contexto, id))
}

func (component *PainelComponent) CopiarProduto(contexto context.Context, id string) (ProdutoDoPainel, error) {
	dados, erro := component.Cadastro.Copiar(contexto, id)
	return ProdutoDoPainel{Produto: semListasVazias(dados), Pendencias: []string{}, Disponiveis: map[string]int{}}, erro
}

func (component *PainelComponent) SalvarProduto(contexto context.Context, quem *administrador.Administrador, dados produto.Dados, quantidades map[string]int) (ProdutoDoPainel, error) {
	for _, id := range dados.Departamentos {
		if erro := component.Vitrine.Departamentos.Conferir(contexto, id, ""); erro != nil {
			return ProdutoDoPainel{}, departamentoSumiu(erro)
		}
	}
	for _, chave := range dados.Subdepartamentos {
		id, sub, _ := strings.Cut(chave, "/")
		if erro := component.Vitrine.Departamentos.Conferir(contexto, id, sub); erro != nil {
			return ProdutoDoPainel{}, departamentoSumiu(erro)
		}
	}
	return component.montarProduto(contexto)(component.Cadastro.Salvar(contexto, dados, quantidades, quem.Dados().Nome, component.Agora()))
}

func (component *PainelComponent) MudarSituacaoDoProduto(contexto context.Context, id string, versao int, situacao produto.Situacao) (ProdutoDoPainel, error) {
	return component.montarProduto(contexto)(component.Cadastro.MudarSituacao(contexto, id, versao, situacao, component.Agora()))
}

func (component *PainelComponent) montarProduto(contexto context.Context) func(*produto.Produto, error) (ProdutoDoPainel, error) {
	return func(item *produto.Produto, erro error) (ProdutoDoPainel, error) {
		if erro != nil {
			return ProdutoDoPainel{}, erro
		}
		dados := item.Dados()
		var skus []string
		for _, variacao := range dados.Variacoes {
			skus = append(skus, variacao.SKU)
		}
		disponiveis, erro := component.Vitrine.Estoques.ObterDisponiveis(contexto, skus)
		return ProdutoDoPainel{Produto: semListasVazias(dados), Pendencias: append([]string{}, item.Pendencias()...), Disponiveis: disponiveis}, erro
	}
}

// semListasVazias troca o null do JSON por [].
func semListasVazias(dados produto.Dados) produto.Dados {
	dados.Departamentos = append([]string{}, dados.Departamentos...)
	dados.Subdepartamentos = append([]string{}, dados.Subdepartamentos...)
	dados.Fotos = append([]produto.Foto{}, dados.Fotos...)
	dados.Caracteristicas = append([]produto.Caracteristica{}, dados.Caracteristicas...)
	return dados
}

func departamentoSumiu(erro error) error {
	if errors.As(erro, new(departamento.DepartamentoNaoEncontrado)) {
		return domain.NovoDadoErrado("departamentos", "Um dos departamentos escolhidos não existe mais. Carregue a página de novo.")
	}
	return erro
}

func (component *PainelComponent) GuardarFoto(contexto context.Context, conteudo []byte) (produto.Foto, error) {
	arquivo, erro := component.Fotos.Guardar(contexto, conteudo)
	return produto.Foto{Arquivo: arquivo}, erro
}

func (component *PainelComponent) ObterDepartamentos(contexto context.Context) ([]departamento.Dados, error) {
	todos, erro := component.Vitrine.Departamentos.ObterTodos(contexto)
	lista := []departamento.Dados{}
	for _, item := range todos {
		dados := item.Dados()
		dados.Subdepartamentos = append([]departamento.Subdepartamento{}, dados.Subdepartamentos...)
		lista = append(lista, dados)
	}
	return lista, erro
}

// SalvarDepartamento cria quando não há ID. Os endereços saem dos nomes e não mudam mais.
func (component *PainelComponent) SalvarDepartamento(contexto context.Context, dados departamento.Dados) error {
	novo := dados.ID == ""
	if novo {
		dados.ID = domain.CriarEndereco(dados.Nome)
	}
	atual, erro := component.Vitrine.Departamentos.ObterPorID(contexto, dados.ID)
	switch {
	case erro != nil && !(novo && errors.As(erro, new(departamento.DepartamentoNaoEncontrado))):
		return erro
	case erro == nil && novo:
		return domain.NovoDadoErrado("nome", "Já existe um departamento com este nome.")
	}
	for posicao := range dados.Subdepartamentos {
		if sub := &dados.Subdepartamentos[posicao]; sub.ID == "" {
			sub.ID = domain.CriarEndereco(sub.Nome)
		}
	}
	if (novo || atual.Dados().Foto != dados.Foto) && !component.Fotos.Existe(dados.Foto) {
		return domain.NovoDadoErrado("foto", "Escolha uma foto para o departamento.")
	}
	mudado, erro := departamento.CriarDepartamento(dados)
	if erro != nil {
		return erro
	}
	if !novo {
		for _, antigo := range atual.Dados().Subdepartamentos {
			fica := slices.ContainsFunc(dados.Subdepartamentos, func(sub departamento.Subdepartamento) bool { return sub.ID == antigo.ID })
			if fica {
				continue
			}
			if erro := component.conferirSemProdutos(contexto, antigo.Nome, func(item produto.Dados) bool {
				return slices.Contains(item.Subdepartamentos, dados.ID+"/"+antigo.ID)
			}); erro != nil {
				return erro
			}
		}
	}
	return component.Vitrine.Departamentos.Salvar(contexto, mudado)
}

func (component *PainelComponent) ExcluirDepartamento(contexto context.Context, id string) error {
	atual, erro := component.Vitrine.Departamentos.ObterPorID(contexto, id)
	if erro != nil {
		return erro
	}
	if erro := component.conferirSemProdutos(contexto, atual.Dados().Nome, func(item produto.Dados) bool { return slices.Contains(item.Departamentos, id) }); erro != nil {
		return erro
	}
	return component.Vitrine.Departamentos.Excluir(contexto, id)
}

// conferirSemProdutos olha também rascunhos e arquivados: eles podem voltar para a loja.
func (component *PainelComponent) conferirSemProdutos(contexto context.Context, nome string, usa func(produto.Dados) bool) error {
	todos, erro := component.Cadastro.Buscar(contexto, "")
	if erro != nil {
		return erro
	}
	quantos := 0
	for _, item := range todos {
		if usa(item.Dados()) {
			quantos++
		}
	}
	if quantos > 0 {
		return departamento.NovoDepartamentoEmUso(nome, quantos)
	}
	return nil
}
