package vitrine

import (
	"slices"

	"ecraft/backend/domain"
	"ecraft/backend/domain/configuracao"
	"ecraft/backend/domain/produto"
)

const quantosRelacionados = 4

// ResumoOpcao não leva peso nem medidas: só o frete precisa deles.
type ResumoOpcao struct {
	domain.ObjetoDeValor `json:"-"`
	SKU                  string                    `json:"sku"`
	Nome                 string                    `json:"nome"`
	Preco                domain.Dinheiro           `json:"precoCentavos"`
	Parcelamento         configuracao.Parcelamento `json:"parcelamento"`
	Disponivel           int                       `json:"disponivel"`
	// Ultimas avisa que resta pouco no estoque.
	Ultimas   bool `json:"ultimas"`
	Principal bool `json:"principal"`
}

// ResumoDetalhe é a página do produto.
type ResumoDetalhe struct {
	domain.ObjetoDeValor `json:"-"`
	Endereco             string                   `json:"endereco"`
	Codigo               string                   `json:"codigo"`
	Nome                 string                   `json:"nome"`
	Titulo               string                   `json:"titulo"`
	Descricao            string                   `json:"descricao"`
	Marca                string                   `json:"marca"`
	Departamentos        []string                 `json:"departamentos"`
	RotuloOpcao          string                   `json:"rotuloOpcao"`
	Opcoes               []ResumoOpcao            `json:"opcoes"`
	Fotos                []produto.Foto           `json:"fotos"`
	Caracteristicas      []produto.Caracteristica `json:"caracteristicas"`
	Saldao               bool                     `json:"saldao"`
	Novo                 bool                     `json:"novo"`
	DiasParaPostar       int                      `json:"diasParaPostar"`
	Relacionados         []ResumoProduto          `json:"relacionados"`
}

// Detalhar recebe quantas peças há de cada SKU e os outros produtos da loja.
func Detalhar(item Item, disponiveis map[string]int, outros []Item, regras *configuracao.Configuracao) ResumoDetalhe {
	dados := item.produto.Dados()
	detalhe := ResumoDetalhe{
		Endereco: dados.Endereco, Codigo: dados.Codigo, Nome: dados.Nome, Titulo: item.produto.Titulo(), Descricao: dados.Descricao,
		Marca: dados.Marca, Departamentos: dados.Departamentos, RotuloOpcao: dados.RotuloOpcao, Opcoes: []ResumoOpcao{},
		Fotos: append([]produto.Foto{}, dados.Fotos...), Caracteristicas: append([]produto.Caracteristica{}, dados.Caracteristicas...),
		Saldao: dados.Saldao, Novo: item.produto.Novidade(item.agora), DiasParaPostar: regras.Dados().DiasParaPostar, Relacionados: []ResumoProduto{},
	}
	for _, variacao := range dados.Variacoes {
		disponivel := max(0, disponiveis[variacao.SKU])
		detalhe.Opcoes = append(detalhe.Opcoes, ResumoOpcao{
			SKU: variacao.SKU, Nome: variacao.Opcao, Preco: variacao.Preco, Parcelamento: regras.Parcelar(variacao.Preco),
			Disponivel: disponivel, Ultimas: disponivel > 0 && disponivel <= regras.Dados().EstoqueBaixo, Principal: variacao.Principal,
		})
	}

	// "Combine com": outros departamentos primeiro, e nunca algo que não dá para comprar.
	candidatos := filtrar(outros, func(outro Item) bool { return outro.produto.Dados().ID != dados.ID && outro.disponivel > 0 })
	slices.SortStableFunc(candidatos, func(a, b Item) int { return primeiro(deFora(a, dados), deFora(b, dados)) })
	for _, outro := range candidatos[:min(len(candidatos), quantosRelacionados)] {
		detalhe.Relacionados = append(detalhe.Relacionados, outro.Resumir(regras))
	}
	return detalhe
}

func deFora(item Item, dados produto.Dados) bool {
	return !slices.ContainsFunc(item.produto.Dados().Departamentos, func(departamento string) bool {
		return slices.Contains(dados.Departamentos, departamento)
	})
}
