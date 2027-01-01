// Package vitrine decide o que a cliente vê ao procurar produtos: filtros, ordem e selos.
// Tudo aqui é público, então nada interno pode entrar nos campos exportados.
package vitrine

import (
	"cmp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"ecraft/backend/domain"
	"ecraft/backend/domain/configuracao"
	"ecraft/backend/domain/departamento"
	"ecraft/backend/domain/produto"
)

const (
	porPagina      = 24
	paginasMaximas = 50
	letrasNaBusca  = 100
)

type FiltroInvalido struct{ domain.FalhaDominio }

func invalido(mensagem string) error {
	return FiltroInvalido{domain.NovaFalhaDominio(domain.DadoInvalido, "FILTRO_INVALIDO", mensagem)}
}

// ResumoProduto é o cartão da listagem.
type ResumoProduto struct {
	domain.ObjetoDeValor `json:"-"`
	Endereco             string                    `json:"endereco"`
	Titulo               string                    `json:"titulo"`
	Foto                 produto.Foto              `json:"foto"`
	Preco                domain.Dinheiro           `json:"precoCentavos"`
	Parcelamento         configuracao.Parcelamento `json:"parcelamento"`
	Saldao               bool                      `json:"saldao"`
	Novo                 bool                      `json:"novo"`
	SemEstoque           bool                      `json:"semEstoque"`
}

// Item é um produto publicado com o que a listagem precisa saber dele.
type Item struct {
	produto    *produto.Produto
	disponivel int
	agora      time.Time
	vendidos   int
}

// NovoItem recebe quantas peças há para vender, somando todas as opções.
func NovoItem(item *produto.Produto, disponivel int, agora time.Time) Item {
	return Item{produto: item, disponivel: disponivel, agora: agora}
}

// ComVendas informa quantas peças saíram há pouco: conta na relevância e nos mais vendidos.
func (item Item) ComVendas(vendidos int) Item {
	item.vendidos = vendidos
	return item
}

func (item Item) Resumir(regras *configuracao.Configuracao) ResumoProduto {
	dados, principal := item.produto.Dados(), item.produto.Principal()
	resumo := ResumoProduto{
		Endereco: dados.Endereco, Titulo: item.produto.Titulo(), Preco: principal.Preco,
		Parcelamento: regras.Parcelar(principal.Preco), Saldao: dados.Saldao,
		Novo: item.produto.Novidade(item.agora), SemEstoque: item.disponivel <= 0,
	}
	if len(dados.Fotos) > 0 {
		resumo.Foto = dados.Fotos[0]
	}
	return resumo
}

type Ordem string

const (
	Relevancia Ordem = ""
	MenorPreco Ordem = "menor"
	MaiorPreco Ordem = "maior"
	MaisNovos  Ordem = "novo"
)

// Filtro guarda o que a cliente escolheu. Vazio quer dizer "todos".
type Filtro struct {
	Departamento    string
	Subdepartamento string
	SoSaldao        bool
	SoNovidades     bool
	Busca           string
	// Preco vem em reais: "0-20", ou "50-" para acima de 50. O maior valor fica de fora.
	Preco   string
	Marca   string
	Cor     string
	Tamanho string
	Ordem   Ordem
	// Paginas diz quantas já foram abertas com "Ver mais produtos".
	Paginas int

	precoMinimo, precoMaximo domain.Dinheiro
}

func (filtro Filtro) Validar() (Filtro, error) {
	filtro.Busca = strings.TrimSpace(filtro.Busca)
	filtro.Paginas = max(filtro.Paginas, 1)
	switch {
	case !slices.Contains([]Ordem{Relevancia, MenorPreco, MaiorPreco, MaisNovos}, filtro.Ordem):
		return filtro, invalido("Esta ordem não existe.")
	case filtro.Paginas > paginasMaximas:
		return filtro, invalido("São produtos demais de uma vez. Use os filtros para achar o que procura.")
	case utf8.RuneCountInString(filtro.Busca) > letrasNaBusca:
		return filtro, invalido("A busca pode ter até 100 letras.")
	case filtro.Subdepartamento != "" && filtro.Departamento == "":
		return filtro, invalido("Escolha o departamento.")
	}
	if filtro.Preco != "" {
		menor, maior, faixa := strings.Cut(filtro.Preco, "-")
		minimo, erroMinimo := strconv.ParseUint(menor, 10, 20)
		maximo, erroMaximo := uint64(0), error(nil)
		if maior != "" {
			maximo, erroMaximo = strconv.ParseUint(maior, 10, 20)
		}
		if !faixa || erroMinimo != nil || erroMaximo != nil || maior != "" && maximo <= minimo {
			return filtro, invalido("Esta faixa de preço não existe.")
		}
		filtro.precoMinimo, filtro.precoMaximo = domain.Dinheiro(minimo*100), domain.Dinheiro(maximo*100)
	}
	return filtro, nil
}

// Opcao é uma escolha do filtro, com quantos produtos ela tem.
type Opcao struct {
	domain.ObjetoDeValor `json:"-"`
	Valor                string `json:"valor"`
	Quantidade           int    `json:"quantidade"`
}

type Opcoes struct {
	domain.ObjetoDeValor `json:"-"`
	Tipos                []Opcao `json:"tipos"`
	Marcas               []Opcao `json:"marcas"`
	Cores                []Opcao `json:"cores"`
	Tamanhos             []Opcao `json:"tamanhos"`
}

type Listagem struct {
	domain.ObjetoDeValor `json:"-"`
	Produtos             []ResumoProduto `json:"produtos"`
	Total                int             `json:"total"`
	TemMais              bool            `json:"temMais"`
	Opcoes               Opcoes          `json:"opcoes"`
}

// Listar filtra e ordena. Os itens de uma busca já vêm só com o que foi achado.
func Listar(itens []Item, filtro Filtro, regras *configuracao.Configuracao) Listagem {
	// Os tipos contam o departamento inteiro, para a cliente poder trocar de um para outro.
	doDepartamento := filtrar(itens, func(item Item) bool {
		dados := item.produto.Dados()
		return (filtro.Departamento == "" || slices.Contains(dados.Departamentos, filtro.Departamento)) &&
			(!filtro.SoSaldao || dados.Saldao) && (!filtro.SoNovidades || item.produto.Novidade(item.agora))
	})
	daPagina := filtrar(doDepartamento, func(item Item) bool {
		return filtro.Subdepartamento == "" || slices.Contains(item.produto.Dados().Subdepartamentos, filtro.Departamento+"/"+filtro.Subdepartamento)
	})
	escolhidos := filtrar(daPagina, func(item Item) bool {
		preco := item.produto.Principal().Preco
		return preco >= filtro.precoMinimo && (filtro.precoMaximo == 0 || preco < filtro.precoMaximo) &&
			(filtro.Marca == "" || strings.EqualFold(item.produto.Dados().Marca, filtro.Marca)) &&
			(filtro.Cor == "" || contemSemCaixa(item.valores("cor"), filtro.Cor)) &&
			(filtro.Tamanho == "" || contemSemCaixa(item.valores("tamanho"), filtro.Tamanho))
	})
	ordenar(escolhidos, filtro)

	listagem := Listagem{Total: len(escolhidos), Produtos: []ResumoProduto{}, Opcoes: Opcoes{
		Tipos: contar(doDepartamento, func(item Item) []string {
			var tipos []string
			for _, sub := range item.produto.Dados().Subdepartamentos {
				if tipo, achou := strings.CutPrefix(sub, filtro.Departamento+"/"); achou {
					tipos = append(tipos, tipo)
				}
			}
			return tipos
		}),
		Marcas:   contar(daPagina, func(item Item) []string { return []string{item.produto.Dados().Marca} }),
		Cores:    contar(daPagina, func(item Item) []string { return item.valores("cor") }),
		Tamanhos: contar(daPagina, func(item Item) []string { return item.valores("tamanho") }),
	}}
	limite := min(len(escolhidos), filtro.Paginas*porPagina)
	for _, item := range escolhidos[:limite] {
		listagem.Produtos = append(listagem.Produtos, item.Resumir(regras))
	}
	listagem.TemMais = limite < len(escolhidos) && filtro.Paginas < paginasMaximas
	return listagem
}

// valores acha a cor ou o tamanho nas opções ("Tamanho de cada peça") e nas características ("Cor: Rosa").
func (item Item) valores(tipo string) []string {
	dados := item.produto.Dados()
	var valores []string
	if primeira, _, _ := strings.Cut(strings.ToLower(dados.RotuloOpcao), " "); primeira == tipo {
		for _, variacao := range dados.Variacoes {
			valores = append(valores, variacao.Opcao)
		}
	}
	for _, caracteristica := range dados.Caracteristicas {
		if strings.EqualFold(strings.TrimSpace(caracteristica.Nome), tipo) {
			valores = append(valores, caracteristica.Valor)
		}
	}
	return valores
}

func ordenar(itens []Item, filtro Filtro) {
	busca := strings.ToLower(filtro.Busca)
	slices.SortStableFunc(itens, func(a, b Item) int {
		switch filtro.Ordem {
		case MenorPreco:
			return cmp.Compare(a.produto.Principal().Preco, b.produto.Principal().Preco)
		case MaiorPreco:
			return cmp.Compare(b.produto.Principal().Preco, a.produto.Principal().Preco)
		case MaisNovos:
			return b.produto.Dados().PublicadoEm.Compare(a.produto.Dados().PublicadoEm)
		}
		// Primeiro o que dá para comprar, depois quem tem a palavra no próprio nome, depois o que mais sai.
		return cmp.Or(primeiro(a.disponivel > 0, b.disponivel > 0),
			primeiro(noNome(a, busca), noNome(b, busca)), cmp.Compare(b.vendidos, a.vendidos))
	})
}

func noNome(item Item, busca string) bool {
	return busca != "" && strings.Contains(strings.ToLower(item.produto.Dados().Nome), busca)
}

func primeiro(a, b bool) int {
	switch {
	case a == b:
		return 0
	case a:
		return -1
	}
	return 1
}

func filtrar(itens []Item, serve func(Item) bool) []Item {
	var achados []Item
	for _, item := range itens {
		if serve(item) {
			achados = append(achados, item)
		}
	}
	return achados
}

func contemSemCaixa(valores []string, procurado string) bool {
	return slices.ContainsFunc(valores, func(valor string) bool { return strings.EqualFold(valor, procurado) })
}

// contar conta cada produto uma vez por valor e devolve em ordem alfabética.
func contar(itens []Item, valores func(Item) []string) []Opcao {
	opcoes := []Opcao{}
	posicoes := map[string]int{}
	for _, item := range itens {
		vistos := map[string]bool{}
		for _, valor := range valores(item) {
			chave := strings.ToLower(valor)
			if chave == "" || vistos[chave] {
				continue
			}
			vistos[chave] = true
			posicao, existe := posicoes[chave]
			if !existe {
				posicao = len(opcoes)
				posicoes[chave] = posicao
				opcoes = append(opcoes, Opcao{Valor: valor})
			}
			opcoes[posicao].Quantidade++
		}
	}
	slices.SortFunc(opcoes, func(a, b Opcao) int { return cmp.Compare(strings.ToLower(a.Valor), strings.ToLower(b.Valor)) })
	return opcoes
}

type ResumoDepartamento struct {
	domain.ObjetoDeValor `json:"-"`
	ID                   string                         `json:"id"`
	Nome                 string                         `json:"nome"`
	Frase                string                         `json:"frase"`
	Foto                 string                         `json:"foto"`
	Subdepartamentos     []departamento.Subdepartamento `json:"subdepartamentos"`
}

func ResumirDepartamento(item *departamento.Departamento) ResumoDepartamento {
	dados := item.Dados()
	return ResumoDepartamento{ID: dados.ID, Nome: dados.Nome, Frase: dados.Frase, Foto: dados.Foto,
		Subdepartamentos: append([]departamento.Subdepartamento{}, dados.Subdepartamentos...)}
}

// Vantagens são os números da faixa azul no alto da loja.
type Vantagens struct {
	domain.ObjetoDeValor `json:"-"`
	FreteGratisMinimo    domain.Dinheiro `json:"freteGratisMinimoCentavos"`
	FreteGratisNoBrasil  bool            `json:"freteGratisNoBrasil"`
	ParcelamentoMinimo   domain.Dinheiro `json:"parcelamentoMinimoCentavos"`
	ParcelasMaximas      int             `json:"parcelasMaximas"`
	Formas               []string        `json:"formas"`
}

func ResumirVantagens(regras *configuracao.Configuracao) Vantagens {
	dados := regras.Dados()
	return Vantagens{FreteGratisMinimo: dados.FreteGratisMinimo, FreteGratisNoBrasil: len(dados.FreteGratisEstados) == 0,
		ParcelamentoMinimo: dados.ParcelamentoMinimo, ParcelasMaximas: dados.ParcelasMaximas, Formas: dados.Formas}
}
