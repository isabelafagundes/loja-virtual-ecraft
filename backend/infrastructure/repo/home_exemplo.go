package repo

import (
	"context"
	"fmt"

	contratos "ecraft/backend/application/repo"
	"ecraft/backend/domain/banner"
	"ecraft/backend/domain/home"
)

// CarregarHomeExemplo grava os banners e as vitrines do protótipo. O catálogo de exemplo vem antes.
func CarregarHomeExemplo(contexto context.Context, banners contratos.BannerRepo, homes contratos.HomeRepo, produtos contratos.ProdutoRepo) error {
	for ordem, dados := range []banner.Dados{
		{ID: "exemplo-stencils", Etiqueta: "Novidade da semana", Titulo: "Stencils feitos por nós, para o", Destaque: "seu próximo projeto",
			Texto:      "Fazemos os stencils aqui e reunimos canetas, pincéis e termocolantes para você criar.",
			TextoBotao: "Ver os stencils", Destino: "/departamento/stencils", Foto: "banner-pano-de-copa.webp", FocoX: 70,
			DescricaoFoto: "Mulher sorrindo pintando rosas cor-de-rosa em um pano de copa com pincel, ao lado de uma janela com flores"},
		{ID: "exemplo-pinceis", Etiqueta: "Pincéis", Titulo: "Para cada traço,", Destaque: "o pincel certo",
			Texto:      "Pincéis de vários tamanhos para pintar do contorno ao menor detalhe.",
			TextoBotao: "Ver os pincéis", Destino: "/departamento/pinceis", Foto: "banner-jogo-americano.webp", FocoX: 76,
			DescricaoFoto: "Mulher sorrindo pintando com pincel um jogo americano com o tema Hora do Café"},
		{ID: "exemplo-canetas", Etiqueta: "Pintura criativa", Titulo: "Sua ideia,", Destaque: "pintada do seu jeito",
			Texto:      "Canetas e pincéis para transformar o que você imagina em uma peça única, feita por você.",
			TextoBotao: "Ver canetas de tecido", Destino: "/departamento/canetas", Foto: "banner-bolsa.webp", FocoX: 72,
			DescricaoFoto: "Mulher sorrindo pintando uma bolsa de tecido com a estampa colorida de uma mãe com o filho no colo"},
	} {
		dados.Ordem, dados.Ativo = ordem, true
		novo, erro := banner.CriarBanner(dados)
		if erro != nil {
			return fmt.Errorf("banner %s: %w", dados.ID, erro)
		}
		if erro := banners.Salvar(contexto, novo); erro != nil {
			return erro
		}
	}
	escolhas := home.Dados{ComoComprar: true}
	for _, endereco := range []string{"coracao-mae", "kit-pinceis", "caneta-rosa", "colecao-decorativos"} {
		achado, erro := produtos.ObterPorEndereco(contexto, endereco)
		if erro != nil {
			return fmt.Errorf("produto %s: %w", endereco, erro)
		}
		escolhas.MaisVendidos = append(escolhas.MaisVendidos, achado.Dados().ID)
	}
	nova, erro := home.CriarHome(escolhas)
	if erro != nil {
		return erro
	}
	return homes.Salvar(contexto, nova)
}
