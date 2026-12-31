package component

import (
	"context"
	"crypto/rand"
	"errors"
	"slices"

	"ecraft/backend/domain"
	"ecraft/backend/domain/cliente"
	"ecraft/backend/domain/pedido"
	"ecraft/backend/domain/produto"
	"ecraft/backend/domain/vitrine"
)

// ResumoConta é a página Minha conta. Só a dona vê.
type ResumoConta struct {
	domain.ObjetoDeValor `json:"-"`
	Nome                 string                 `json:"nome"`
	Email                string                 `json:"email"`
	Telefone             string                 `json:"telefone"`
	Enderecos            []cliente.Endereco     `json:"enderecos"`
	Pedidos              []pedido.ResumoNaConta `json:"pedidos"`
}

func (component *ContaComponent) ObterConta(contexto context.Context, codigo string) (ResumoConta, error) {
	dona, erro := component.QuemEntrou(contexto, codigo)
	if erro != nil {
		return ResumoConta{}, erro
	}
	dados := dona.Dados()
	// Ela provou que o e-mail é dela, então vê também o que comprou sem conta.
	pedidos, erro := component.Pedidos.ObterPorEmail(contexto, dados.Email)
	if erro != nil {
		return ResumoConta{}, erro
	}
	resumo := ResumoConta{Nome: dados.Nome, Email: dados.Email, Telefone: dados.Telefone, Enderecos: append([]cliente.Endereco{}, dados.Enderecos...), Pedidos: []pedido.ResumoNaConta{}}
	for _, item := range pedidos {
		resumo.Pedidos = append(resumo.Pedidos, item.ResumirNaConta())
	}
	return resumo, nil
}

func (component *ContaComponent) alterar(contexto context.Context, codigo string, mudar func(*cliente.Cliente) error) error {
	dona, erro := component.QuemEntrou(contexto, codigo)
	if erro != nil {
		return erro
	}
	_, erro = component.Clientes.Alterar(contexto, dona.Dados().ID, mudar)
	return erro
}

func (component *ContaComponent) MudarDados(contexto context.Context, codigo, nome, telefone string) error {
	return component.alterar(contexto, codigo, func(dona *cliente.Cliente) error { return dona.MudarDados(nome, telefone) })
}

func (component *ContaComponent) AdicionarEndereco(contexto context.Context, codigo string, novo cliente.Endereco) error {
	novo.ID = rand.Text()
	return component.alterar(contexto, codigo, func(dona *cliente.Cliente) error { return dona.AdicionarEndereco(novo) })
}

func (component *ContaComponent) MudarEndereco(contexto context.Context, codigo string, mudado cliente.Endereco) error {
	return component.alterar(contexto, codigo, func(dona *cliente.Cliente) error { return dona.MudarEndereco(mudado) })
}

func (component *ContaComponent) ExcluirEndereco(contexto context.Context, codigo, id string) error {
	return component.alterar(contexto, codigo, func(dona *cliente.Cliente) error { return dona.ExcluirEndereco(id) })
}

// ObterFavoritos mostra primeiro o que ela guardou por último.
func (component *ContaComponent) ObterFavoritos(contexto context.Context, codigo string) ([]vitrine.ResumoProduto, error) {
	dona, erro := component.QuemEntrou(contexto, codigo)
	if erro != nil {
		return nil, erro
	}
	favoritos := dona.Dados().Favoritos
	slices.Reverse(favoritos)
	return component.Vitrine.ObterPorIDs(contexto, favoritos)
}

func (component *ContaComponent) Favoritar(contexto context.Context, codigo, endereco string) error {
	if _, erro := component.QuemEntrou(contexto, codigo); erro != nil {
		return erro
	}
	achado, erro := component.Vitrine.Produtos.ObterNaLojaPorEndereco(contexto, endereco)
	if erro != nil {
		return erro
	}
	return component.alterar(contexto, codigo, func(dona *cliente.Cliente) error { return dona.Favoritar(achado.Dados().ID) })
}

func (component *ContaComponent) Desfavoritar(contexto context.Context, codigo, endereco string) error {
	if _, erro := component.QuemEntrou(contexto, codigo); erro != nil {
		return erro
	}
	achado, erro := component.Vitrine.Produtos.ObterNaLojaPorEndereco(contexto, endereco)
	if errors.As(erro, new(produto.ProdutoNaoEncontrado)) {
		return nil // saiu da loja: já não aparece nos favoritos
	}
	if erro != nil {
		return erro
	}
	return component.alterar(contexto, codigo, func(dona *cliente.Cliente) error {
		dona.Desfavoritar(achado.Dados().ID)
		return nil
	})
}

func (component *ContaComponent) Excluir(contexto context.Context, codigo string) error {
	dona, erro := component.QuemEntrou(contexto, codigo)
	if erro != nil {
		return erro
	}
	return component.Exclusao.Excluir(contexto, dona.Dados().ID)
}
