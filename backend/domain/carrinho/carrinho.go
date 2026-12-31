// Package carrinho junta o que a cliente quer levar. Ele não guarda preço:
// o valor vem sempre do catálogo.
package carrinho

import (
	"fmt"
	"slices"
	"strings"

	"ecraft/backend/domain"
)

const (
	itensMaximos      = 50
	quantidadeMaxima  = 999
	letrasMaximasNoID = 60
)

type CarrinhoInvalido struct{ domain.FalhaDominio }

func invalido(mensagem string) error {
	return CarrinhoInvalido{domain.NovaFalhaDominio(domain.DadoInvalido, "CARRINHO_INVALIDO", mensagem)}
}

type Item struct {
	domain.Entidade `json:"-"`
	SKU             string `json:"sku"`
	Quantidade      int    `json:"quantidade"`
}

type Dados struct {
	Itens []Item `json:"itens"`
}

type Carrinho struct {
	domain.Agregado
	dados Dados
}

// CriarCarrinho soma um SKU que veio repetido.
func CriarCarrinho(dados Dados) (*Carrinho, error) {
	carrinho := &Carrinho{}
	for _, item := range dados.Itens {
		if item.SKU == "" || len(item.SKU) > letrasMaximasNoID || item.Quantidade < 1 || item.Quantidade > quantidadeMaxima {
			return nil, invalido(fmt.Sprintf("Há um item errado no carrinho. A quantidade vai de 1 a %d.", quantidadeMaxima))
		}
		if atual := carrinho.achar(item.SKU); atual != nil {
			atual.Quantidade = min(atual.Quantidade+item.Quantidade, quantidadeMaxima)
			continue
		}
		carrinho.dados.Itens = append(carrinho.dados.Itens, item)
	}
	if len(carrinho.dados.Itens) > itensMaximos {
		return nil, invalido(fmt.Sprintf("O carrinho aceita até %d produtos diferentes.", itensMaximos))
	}
	return carrinho, nil
}

func (carrinho *Carrinho) Dados() Dados { return Dados{Itens: slices.Clone(carrinho.dados.Itens)} }

// Juntar traz os itens de outro carrinho, ao entrar na conta. No que se repete vale a
// maior quantidade: somar dobraria a compra a cada vez que a cliente entrasse.
func (carrinho *Carrinho) Juntar(outro *Carrinho) error {
	dados := carrinho.Dados()
	for _, item := range outro.dados.Itens {
		if atual := carrinho.achar(item.SKU); atual != nil {
			posicao := slices.IndexFunc(dados.Itens, func(meu Item) bool { return meu.SKU == atual.SKU })
			dados.Itens[posicao].Quantidade = max(atual.Quantidade, item.Quantidade)
			continue
		}
		dados.Itens = append(dados.Itens, item)
	}
	junto, erro := CriarCarrinho(dados)
	if erro != nil {
		return erro
	}
	carrinho.dados = junto.dados
	return nil
}

func (carrinho *Carrinho) achar(sku string) *Item {
	for posicao := range carrinho.dados.Itens {
		if strings.EqualFold(carrinho.dados.Itens[posicao].SKU, sku) {
			return &carrinho.dados.Itens[posicao]
		}
	}
	return nil
}
