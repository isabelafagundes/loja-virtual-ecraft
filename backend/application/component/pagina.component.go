package component

import (
	"context"
	"errors"
	"strings"

	"ecraft/backend/domain"
	"ecraft/backend/domain/vitrine"
)

// Endereços que existem, mas são de cada cliente. O começo basta: o React cuida do resto.
var paginasInternas = []string{"busca", "carrinho", "compra", "conta", "entrar", "google-simulado", "favoritos", "pedido", "pagamento-simulado", "painel"}

// DescreverPagina devolve falso quando o endereço não existe. A lista acompanha rota.ts, no frontend.
func (component *VitrineComponent) DescreverPagina(contexto context.Context, caminho string) (vitrine.Pagina, bool, error) {
	if pagina, existe := vitrine.PaginaSimples(caminho); existe {
		return pagina, true, nil
	}
	partes := strings.Split(strings.Trim(caminho, "/"), "/")
	for _, interna := range paginasInternas {
		if partes[0] == interna {
			return vitrine.PaginaInterna(), true, nil
		}
	}
	pagina, existe, erro := vitrine.Pagina{}, false, error(nil)
	switch {
	case partes[0] == "produto" && len(partes) == 2:
		pagina, erro = component.paginaDoProduto(contexto, partes[1])
		existe = erro == nil
	case partes[0] == "departamento" && len(partes) == 2:
		pagina, existe, erro = component.paginaDoDepartamento(contexto, partes[1], "")
	case partes[0] == "departamento" && len(partes) == 3:
		pagina, existe, erro = component.paginaDoDepartamento(contexto, partes[1], partes[2])
	}
	if existe {
		return pagina, true, nil
	}
	var conhecido domain.ErroDominio
	if errors.As(erro, &conhecido) && conhecido.Categoria() == domain.NaoEncontrado {
		erro = nil
	}
	return vitrine.PaginaNaoEncontrada(), false, erro
}

func (component *VitrineComponent) paginaDoProduto(contexto context.Context, endereco string) (vitrine.Pagina, error) {
	achado, erro := component.Produtos.ObterNaLojaPorEndereco(contexto, endereco)
	if erro != nil {
		return vitrine.Pagina{}, erro
	}
	var skus []string
	for _, variacao := range achado.Dados().Variacoes {
		skus = append(skus, variacao.SKU)
	}
	disponiveis, erro := component.Estoques.ObterDisponiveis(contexto, skus)
	return vitrine.PaginaDoProduto(achado, disponiveis), erro
}

func (component *VitrineComponent) paginaDoDepartamento(contexto context.Context, id, sub string) (vitrine.Pagina, bool, error) {
	achado, erro := component.Departamentos.ObterPorID(contexto, id)
	if erro != nil {
		return vitrine.Pagina{}, false, erro
	}
	pagina, existe := vitrine.PaginaDoDepartamento(achado, sub)
	return pagina, existe, nil
}

// ObterMapa traz os endereços que o Google deve conhecer.
func (component *VitrineComponent) ObterMapa(contexto context.Context) ([]string, error) {
	caminhos := []string{"/", "/produtos", "/novidades", "/saldao", "/ajuda"}
	menu, erro := component.Departamentos.ObterTodos(contexto)
	if erro != nil {
		return nil, erro
	}
	for _, item := range menu {
		dados := item.Dados()
		caminhos = append(caminhos, "/departamento/"+dados.ID)
		for _, sub := range dados.Subdepartamentos {
			caminhos = append(caminhos, "/departamento/"+dados.ID+"/"+sub.ID)
		}
	}
	produtos, erro := component.Produtos.ObterNaLoja(contexto)
	if erro != nil {
		return nil, erro
	}
	for _, item := range produtos {
		caminhos = append(caminhos, "/produto/"+item.Dados().Endereco)
	}
	return caminhos, nil
}
