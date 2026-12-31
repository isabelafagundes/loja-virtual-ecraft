package cliente

import (
	"slices"
	"strings"

	"ecraft/backend/domain"
	"ecraft/backend/domain/pedido"
)

const (
	maximoDeEnderecos = 10
	maximoDeFavoritos = 200
)

// Endereco é um lugar de entrega guardado na conta.
type Endereco struct {
	domain.Entidade `json:"-"`
	pedido.Endereco
	ID string `json:"id"`
	// Principal é o que já vem preenchido na compra. Havendo endereços, sempre há um.
	Principal bool `json:"principal"`
}

type (
	EnderecoNaoEncontrado struct{ domain.FalhaDominio }
	ContaCheia            struct{ domain.FalhaDominio }
)

func contaCheia(mensagem string) error {
	return ContaCheia{domain.NovaFalhaDominio(domain.Conflito, "CONTA_CHEIA", mensagem)}
}

// MudarDados aceita ficar sem telefone. O e-mail não muda, porque é ele que identifica a conta.
func (cliente *Cliente) MudarDados(nome, telefone string) error {
	nome, erro := pedido.CriarNome(nome)
	if erro != nil {
		return erro
	}
	if strings.TrimSpace(telefone) != "" {
		if telefone, erro = pedido.CriarTelefone(telefone); erro != nil {
			return erro
		}
	} else {
		telefone = ""
	}
	cliente.dados.Nome, cliente.dados.Telefone = nome, telefone
	return nil
}

// CompletarNome usa o nome que veio do Google, sem trocar o que ela escreveu.
func (cliente *Cliente) CompletarNome(nome string) {
	if cliente.dados.Nome != "" {
		return
	}
	if nome, erro := pedido.CriarNome(nome); erro == nil {
		cliente.dados.Nome = nome
	}
}

func (cliente *Cliente) posicaoDoEndereco(id string) (int, error) {
	posicao := slices.IndexFunc(cliente.dados.Enderecos, func(item Endereco) bool { return item.ID == id })
	if posicao < 0 {
		return 0, EnderecoNaoEncontrado{domain.NovaFalhaDominio(domain.NaoEncontrado, "ENDERECO_NAO_ENCONTRADO", "Não achamos esse endereço na sua conta.")}
	}
	return posicao, nil
}

// AdicionarEndereco não repete: um endereço igual a outro já guardado fica sendo o mesmo.
func (cliente *Cliente) AdicionarEndereco(novo Endereco) error {
	conferido, erro := pedido.CriarEndereco(novo.Endereco)
	if erro != nil {
		return erro
	}
	novo.Endereco = conferido
	for _, item := range cliente.dados.Enderecos {
		if item.Endereco == conferido {
			if novo.Principal {
				cliente.tornarPrincipal(item.ID)
			}
			return nil
		}
	}
	if len(cliente.dados.Enderecos) >= maximoDeEnderecos {
		return contaCheia("Você já tem 10 endereços guardados. Apague um para colocar outro.")
	}
	principal := novo.Principal || len(cliente.dados.Enderecos) == 0
	cliente.dados.Enderecos = append(cliente.dados.Enderecos, novo)
	if principal {
		cliente.tornarPrincipal(novo.ID)
	}
	return nil
}

func (cliente *Cliente) MudarEndereco(mudado Endereco) error {
	posicao, erro := cliente.posicaoDoEndereco(mudado.ID)
	if erro != nil {
		return erro
	}
	conferido, erro := pedido.CriarEndereco(mudado.Endereco)
	if erro != nil {
		return erro
	}
	cliente.dados.Enderecos[posicao].Endereco = conferido
	if mudado.Principal {
		cliente.tornarPrincipal(mudado.ID)
	}
	return nil
}

func (cliente *Cliente) ExcluirEndereco(id string) error {
	posicao, erro := cliente.posicaoDoEndereco(id)
	if erro != nil {
		return erro
	}
	eraPrincipal := cliente.dados.Enderecos[posicao].Principal
	cliente.dados.Enderecos = slices.Delete(cliente.dados.Enderecos, posicao, posicao+1)
	if eraPrincipal && len(cliente.dados.Enderecos) > 0 {
		cliente.tornarPrincipal(cliente.dados.Enderecos[0].ID)
	}
	return nil
}

func (cliente *Cliente) tornarPrincipal(id string) {
	for posicao := range cliente.dados.Enderecos {
		cliente.dados.Enderecos[posicao].Principal = cliente.dados.Enderecos[posicao].ID == id
	}
}

// Favoritar recebe o ID do produto, que não muda se ele trocar de nome.
func (cliente *Cliente) Favoritar(produto string) error {
	if slices.Contains(cliente.dados.Favoritos, produto) {
		return nil
	}
	if len(cliente.dados.Favoritos) >= maximoDeFavoritos {
		return contaCheia("Você já tem 200 favoritos. Tire algum para guardar este.")
	}
	cliente.dados.Favoritos = append(cliente.dados.Favoritos, produto)
	return nil
}

func (cliente *Cliente) Desfavoritar(produto string) {
	cliente.dados.Favoritos = slices.DeleteFunc(cliente.dados.Favoritos, func(guardado string) bool { return guardado == produto })
}
