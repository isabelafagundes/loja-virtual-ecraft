package vitrine

import (
	"cmp"
	"slices"
	"time"

	"ecraft/backend/domain"
	"ecraft/backend/domain/banner"
	"ecraft/backend/domain/configuracao"
	"ecraft/backend/domain/home"
	"ecraft/backend/domain/produto"
)

const quantosNaHome = 4

type ResumoBanner struct {
	domain.ObjetoDeValor `json:"-"`
	Etiqueta             string       `json:"etiqueta"`
	Titulo               string       `json:"titulo"`
	Destaque             string       `json:"destaque"`
	Texto                string       `json:"texto"`
	TextoBotao           string       `json:"textoBotao"`
	Destino              string       `json:"destino"`
	Foto                 produto.Foto `json:"foto"`
	FocoX                int          `json:"focoX"`
}

type ResumoHome struct {
	domain.ObjetoDeValor `json:"-"`
	Banners              []ResumoBanner  `json:"banners"`
	Novidades            []ResumoProduto `json:"novidades"`
	MaisVendidos         []ResumoProduto `json:"maisVendidos"`
	ComoComprar          bool            `json:"comoComprar"`
}

// MontarHome põe os fixados primeiro e completa com o que dá para comprar: nas novidades,
// os produtos mais novos; nos mais vendidos, os que mais saíram há pouco.
func MontarHome(banners []*banner.Banner, itens []Item, escolhas *home.Home, regras *configuracao.Configuracao, agora time.Time) ResumoHome {
	dados := escolhas.Dados()
	montada := ResumoHome{Banners: []ResumoBanner{}, ComoComprar: dados.ComoComprar}
	for _, item := range banners {
		if item.NoAr(agora) {
			montada.Banners = append(montada.Banners, resumirBanner(item.Dados()))
		}
	}
	novos := filtrar(itens, func(item Item) bool { return item.produto.Novidade(item.agora) && item.disponivel > 0 })
	ordenar(novos, Filtro{Ordem: MaisNovos})
	montada.Novidades = montarVitrine(itens, dados.Novidades, novos, regras)
	vendidos := filtrar(itens, func(item Item) bool { return item.vendidos > 0 && item.disponivel > 0 })
	slices.SortStableFunc(vendidos, func(a, b Item) int { return cmp.Compare(b.vendidos, a.vendidos) })
	montada.MaisVendidos = montarVitrine(itens, dados.MaisVendidos, vendidos, regras)
	return montada
}

// montarVitrine ignora um fixado que saiu da loja.
func montarVitrine(itens []Item, fixados []string, automaticos []Item, regras *configuracao.Configuracao) []ResumoProduto {
	var escolhidos []Item
	for _, id := range fixados {
		if posicao := slices.IndexFunc(itens, func(item Item) bool { return item.produto.Dados().ID == id }); posicao >= 0 {
			escolhidos = append(escolhidos, itens[posicao])
		}
	}
	for _, item := range automaticos {
		if !slices.Contains(fixados, item.produto.Dados().ID) {
			escolhidos = append(escolhidos, item)
		}
	}
	resumos := []ResumoProduto{}
	for _, item := range escolhidos[:min(len(escolhidos), quantosNaHome)] {
		resumos = append(resumos, item.Resumir(regras))
	}
	return resumos
}

func resumirBanner(dados banner.Dados) ResumoBanner {
	return ResumoBanner{Etiqueta: dados.Etiqueta, Titulo: dados.Titulo, Destaque: dados.Destaque, Texto: dados.Texto, TextoBotao: dados.TextoBotao,
		Destino: dados.Destino, Foto: produto.Foto{Arquivo: dados.Foto, Descricao: dados.DescricaoFoto}, FocoX: dados.FocoX}
}
