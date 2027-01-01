// Package component junta os UseCases que cada tela precisa.
package component

import (
	"context"
	"errors"
	"slices"
	"time"

	"ecraft/backend/application/usecase"
	"ecraft/backend/domain/ajuda"
	"ecraft/backend/domain/produto"
	"ecraft/backend/domain/termobuscado"
	"ecraft/backend/domain/vitrine"
)

const quantasSugestoes = 4

type VitrineComponent struct {
	Produtos      *usecase.ProdutoUseCase
	Departamentos *usecase.DepartamentoUseCase
	Estoques      *usecase.EstoqueUseCase
	Configuracao  *usecase.ConfiguracaoUseCase
	Termos        *usecase.TermoBuscadoUseCase
	Banners       *usecase.BannerUseCase
	Home          *usecase.HomeUseCase
	Vendas        *usecase.VendaUseCase
	Contato       *usecase.ContatoUseCase
	Textos        *usecase.TextoUseCase
	Agora         func() time.Time
}

func (component *VitrineComponent) ObterMenu(contexto context.Context) ([]vitrine.ResumoDepartamento, error) {
	todos, erro := component.Departamentos.ObterTodos(contexto)
	if erro != nil {
		return nil, erro
	}
	menu := []vitrine.ResumoDepartamento{}
	for _, item := range todos {
		menu = append(menu, vitrine.ResumirDepartamento(item))
	}
	return menu, nil
}

func (component *VitrineComponent) ObterHome(contexto context.Context) (vitrine.ResumoHome, error) {
	banners, erro := component.Banners.ObterTodos(contexto)
	if erro != nil {
		return vitrine.ResumoHome{}, erro
	}
	escolhas, erro := component.Home.Obter(contexto)
	if erro != nil {
		return vitrine.ResumoHome{}, erro
	}
	regras, erro := component.Configuracao.Obter(contexto)
	if erro != nil {
		return vitrine.ResumoHome{}, erro
	}
	produtos, erro := component.Produtos.ObterNaLoja(contexto)
	if erro != nil {
		return vitrine.ResumoHome{}, erro
	}
	itens, _, erro := component.comEstoque(contexto, produtos)
	if erro != nil {
		return vitrine.ResumoHome{}, erro
	}
	return vitrine.MontarHome(banners, itens, escolhas, regras, component.Agora()), nil
}

func (component *VitrineComponent) ObterVantagens(contexto context.Context) (vitrine.Vantagens, error) {
	regras, erro := component.Configuracao.Obter(contexto)
	if erro != nil {
		return vitrine.Vantagens{}, erro
	}
	return vitrine.ResumirVantagens(regras), nil
}

// ObterContato é público: só tem o que a família quer mostrar.
func (component *VitrineComponent) ObterContato(contexto context.Context) (vitrine.ResumoContato, error) {
	achado, erro := component.Contato.Obter(contexto)
	if erro != nil {
		return vitrine.ResumoContato{}, erro
	}
	return vitrine.ResumirContato(achado), nil
}

func (component *VitrineComponent) ObterAjuda(contexto context.Context) ([]vitrine.ParteDaAjuda, error) {
	partes, erro := component.Textos.ObterPartes(contexto)
	if erro != nil {
		return nil, erro
	}
	valores, erro := component.valoresDosTextos(contexto)
	if erro != nil {
		return nil, erro
	}
	prontas := []vitrine.ParteDaAjuda{}
	for _, parte := range partes {
		prontas = append(prontas, vitrine.ParteDaAjuda{ID: parte.ID, Titulo: parte.Titulo, Corpo: ajuda.Preencher(parte.Corpo, valores), Provisorio: parte.Provisorio})
	}
	return prontas, nil
}

func (component *VitrineComponent) valoresDosTextos(contexto context.Context) ([]ajuda.Valor, error) {
	regras, erro := component.Configuracao.Obter(contexto)
	if erro != nil {
		return nil, erro
	}
	empresa, erro := component.Contato.Obter(contexto)
	if erro != nil {
		return nil, erro
	}
	return ajuda.Valores(regras, empresa), nil
}

func (component *VitrineComponent) Listar(contexto context.Context, pedido vitrine.Filtro) (vitrine.Listagem, error) {
	filtro, erro := pedido.Validar()
	if erro != nil {
		return vitrine.Listagem{}, erro
	}
	if filtro.Departamento != "" {
		if erro := component.Departamentos.Conferir(contexto, filtro.Departamento, filtro.Subdepartamento); erro != nil {
			return vitrine.Listagem{}, erro
		}
	}
	regras, erro := component.Configuracao.Obter(contexto)
	if erro != nil {
		return vitrine.Listagem{}, erro
	}
	var produtos []*produto.Produto
	if filtro.Busca == "" {
		produtos, erro = component.Produtos.ObterNaLoja(contexto)
	} else {
		produtos, erro = component.Produtos.BuscarNaLoja(contexto, filtro.Busca)
	}
	if erro != nil {
		return vitrine.Listagem{}, erro
	}
	itens, _, erro := component.comEstoque(contexto, produtos)
	if erro != nil {
		return vitrine.Listagem{}, erro
	}
	return vitrine.Listar(itens, filtro, regras), nil
}

// Sugerir devolve os primeiros resultados enquanto a cliente digita.
func (component *VitrineComponent) Sugerir(contexto context.Context, texto string) ([]vitrine.ResumoProduto, error) {
	filtro, erro := vitrine.Filtro{Busca: texto}.Validar()
	if erro != nil {
		return nil, erro
	}
	if filtro.Busca == "" {
		return []vitrine.ResumoProduto{}, nil
	}
	listagem, erro := component.Listar(contexto, filtro)
	if erro != nil {
		return nil, erro
	}
	return listagem.Produtos[:min(len(listagem.Produtos), quantasSugestoes)], nil
}

func (component *VitrineComponent) Detalhar(contexto context.Context, endereco string) (vitrine.ResumoDetalhe, error) {
	achado, erro := component.Produtos.ObterNaLojaPorEndereco(contexto, endereco)
	if erro != nil {
		return vitrine.ResumoDetalhe{}, erro
	}
	todos, erro := component.Produtos.ObterNaLoja(contexto)
	if erro != nil {
		return vitrine.ResumoDetalhe{}, erro
	}
	regras, erro := component.Configuracao.Obter(contexto)
	if erro != nil {
		return vitrine.ResumoDetalhe{}, erro
	}
	outros, disponiveis, erro := component.comEstoque(contexto, append(todos, achado))
	if erro != nil {
		return vitrine.ResumoDetalhe{}, erro
	}
	item := outros[len(outros)-1]
	return vitrine.Detalhar(item, disponiveis, outros, regras), nil
}

// ObterPorIDs segue a ordem pedida e pula o que saiu da loja.
func (component *VitrineComponent) ObterPorIDs(contexto context.Context, ids []string) ([]vitrine.ResumoProduto, error) {
	produtos, erro := component.naOrdem(contexto, ids)
	if erro != nil {
		return nil, erro
	}
	regras, erro := component.Configuracao.Obter(contexto)
	if erro != nil {
		return nil, erro
	}
	itens, _, erro := component.comEstoque(contexto, produtos)
	resumos := []vitrine.ResumoProduto{}
	for _, item := range itens {
		resumos = append(resumos, item.Resumir(regras))
	}
	return resumos, erro
}

func (component *VitrineComponent) enderecosDe(contexto context.Context, ids []string) ([]string, error) {
	produtos, erro := component.naOrdem(contexto, ids)
	enderecos := []string{}
	for _, item := range produtos {
		enderecos = append(enderecos, item.Dados().Endereco)
	}
	return enderecos, erro
}

func (component *VitrineComponent) naOrdem(contexto context.Context, ids []string) ([]*produto.Produto, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	todos, erro := component.Produtos.ObterNaLoja(contexto)
	if erro != nil {
		return nil, erro
	}
	var achados []*produto.Produto
	for _, id := range ids {
		if posicao := slices.IndexFunc(todos, func(item *produto.Produto) bool { return item.Dados().ID == id }); posicao >= 0 {
			achados = append(achados, todos[posicao])
		}
	}
	return achados, nil
}

func (component *VitrineComponent) ObterMaisBuscados(contexto context.Context) ([]string, error) {
	return component.Termos.ObterMaisBuscados(contexto)
}

// RegistrarBusca só conta o que acha algum produto. A lista é pública, e assim
// ofensas ou dados pessoais digitados por engano nunca aparecem nela.
func (component *VitrineComponent) RegistrarBusca(contexto context.Context, texto string) error {
	filtro, erro := vitrine.Filtro{Busca: texto}.Validar()
	if erro != nil {
		return erro
	}
	achados, erro := component.Produtos.BuscarNaLoja(contexto, filtro.Busca)
	if erro != nil || len(achados) == 0 {
		return erro
	}
	erro = component.Termos.Contar(contexto, filtro.Busca, component.Agora())
	if errors.As(erro, new(termobuscado.TermoInvalido)) {
		return nil // curta ou longa demais: a busca vale, só não entra na lista
	}
	return erro
}

func (component *VitrineComponent) comEstoque(contexto context.Context, produtos []*produto.Produto) ([]vitrine.Item, map[string]int, error) {
	var skus []string
	for _, item := range produtos {
		for _, variacao := range item.Dados().Variacoes {
			skus = append(skus, variacao.SKU)
		}
	}
	disponiveis, erro := component.Estoques.ObterDisponiveis(contexto, skus)
	if erro != nil {
		return nil, nil, erro
	}
	agora := component.Agora()
	vendas, erro := component.Vendas.ContarRecentes(contexto, agora)
	if erro != nil {
		return nil, nil, erro
	}
	var itens []vitrine.Item
	for _, item := range produtos {
		total := 0
		for _, variacao := range item.Dados().Variacoes {
			total += max(0, disponiveis[variacao.SKU])
		}
		itens = append(itens, vitrine.NovoItem(item, total, agora).ComVendas(vendas[item.Dados().ID]))
	}
	return itens, disponiveis, nil
}
