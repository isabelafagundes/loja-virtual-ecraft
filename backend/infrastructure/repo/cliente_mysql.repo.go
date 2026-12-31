package repo

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"ecraft/backend/domain/carrinho"
	"ecraft/backend/domain/cliente"
	"ecraft/backend/infrastructure/banco"
)

type ClienteMySQLRepo struct{ banco *sql.DB }

func NovoClienteMySQLRepo(banco *sql.DB) *ClienteMySQLRepo { return &ClienteMySQLRepo{banco: banco} }

func (repo *ClienteMySQLRepo) ObterPorID(contexto context.Context, id string) (*cliente.Cliente, error) {
	return obterCliente(contexto, repo.banco, "id = ?", id)
}

// obterCliente recebe a condição escrita aqui no código.
func obterCliente(contexto context.Context, origem leitor, condicao, valor string) (*cliente.Cliente, error) {
	var dados cliente.Dados
	erro := percorrer(contexto, origem, "SELECT id, email, nome, telefone, criado_em FROM cliente WHERE "+condicao, []any{valor}, func(ler func(...any) error) error {
		return ler(&dados.ID, &dados.Email, &dados.Nome, &dados.Telefone, &dados.CriadoEm)
	})
	if erro != nil {
		return nil, erro
	}
	if dados.ID == "" {
		return nil, cliente.NovoPrecisaEntrar()
	}
	erro = percorrer(contexto, origem, `SELECT id, principal, cep, rua, numero_endereco, complemento, bairro, cidade, estado
		FROM cliente_endereco WHERE cliente = ? ORDER BY posicao`, []any{dados.ID}, func(ler func(...any) error) error {
		var item cliente.Endereco
		erro := ler(&item.ID, &item.Principal, &item.CEP, &item.Rua, &item.Numero, &item.Complemento, &item.Bairro, &item.Cidade, &item.Estado)
		dados.Enderecos = append(dados.Enderecos, item)
		return erro
	})
	if erro != nil {
		return nil, erro
	}
	erro = percorrer(contexto, origem, "SELECT produto FROM cliente_favorito WHERE cliente = ? ORDER BY posicao", []any{dados.ID}, func(ler func(...any) error) error {
		var produto string
		erro := ler(&produto)
		dados.Favoritos = append(dados.Favoritos, produto)
		return erro
	})
	if erro != nil {
		return nil, erro
	}
	return cliente.CarregarCliente(dados), nil
}

func (repo *ClienteMySQLRepo) Alterar(contexto context.Context, id string, mudar func(*cliente.Cliente) error) (*cliente.Cliente, error) {
	var alterado *cliente.Cliente
	erro := banco.Transacao(contexto, repo.banco, func(transacao *sql.Tx) error {
		var erro error
		if alterado, erro = obterCliente(contexto, transacao, "id = ? FOR UPDATE", id); erro != nil {
			return erro
		}
		if erro := mudar(alterado); erro != nil {
			return erro
		}
		dados := alterado.Dados()
		if _, erro := transacao.ExecContext(contexto, "UPDATE cliente SET nome = ?, telefone = ? WHERE id = ?", dados.Nome, dados.Telefone, id); erro != nil {
			return erro
		}
		for _, tabela := range []string{"cliente_endereco", "cliente_favorito"} {
			if _, erro := transacao.ExecContext(contexto, "DELETE FROM "+tabela+" WHERE cliente = ?", id); erro != nil {
				return erro
			}
		}
		var enderecos, favoritos [][]any
		for posicao, item := range dados.Enderecos {
			enderecos = append(enderecos, []any{id, item.ID, posicao, item.Principal, item.CEP, item.Rua, item.Numero, item.Complemento, item.Bairro, item.Cidade, item.Estado})
		}
		for posicao, produto := range dados.Favoritos {
			favoritos = append(favoritos, []any{id, produto, posicao})
		}
		if erro := inserir(contexto, transacao, "cliente_endereco (cliente, id, posicao, principal, cep, rua, numero_endereco, complemento, bairro, cidade, estado)", enderecos); erro != nil {
			return erro
		}
		return inserir(contexto, transacao, "cliente_favorito (cliente, produto, posicao)", favoritos)
	})
	return alterado, erro
}

func (repo *ClienteMySQLRepo) ObterOuCriar(contexto context.Context, novo *cliente.Cliente) (*cliente.Cliente, error) {
	dados := novo.Dados()
	_, erro := repo.banco.ExecContext(contexto, "INSERT INTO cliente (id, email, nome, criado_em) VALUES (?, ?, ?, ?)", dados.ID, dados.Email, dados.Nome, dados.CriadoEm.UTC())
	if erro != nil && !banco.ChaveRepetida(erro) {
		return nil, erro
	}
	return obterCliente(contexto, repo.banco, "email = ?", dados.Email)
}

type AcessoMySQLRepo struct{ banco *sql.DB }

func NovoAcessoMySQLRepo(banco *sql.DB) *AcessoMySQLRepo { return &AcessoMySQLRepo{banco: banco} }

func (repo *AcessoMySQLRepo) Criar(contexto context.Context, acesso *cliente.Acesso) error {
	dados := acesso.Dados()
	_, erro := repo.banco.ExecContext(contexto, "INSERT INTO acesso (codigo, meio, email, volta, favorito, criado_em, vence_em) VALUES (?, ?, ?, ?, ?, ?, ?)",
		dados.Codigo, dados.Meio, dados.Email, dados.Volta, dados.Favorito, dados.CriadoEm.UTC(), dados.VenceEm.UTC())
	return erro
}

func (repo *AcessoMySQLRepo) Alterar(contexto context.Context, codigo string, mudar func(*cliente.Acesso) error) error {
	return banco.Transacao(contexto, repo.banco, func(transacao *sql.Tx) error {
		dados, usadoEm := cliente.DadosDoAcesso{}, sql.NullTime{}
		erro := transacao.QueryRowContext(contexto, "SELECT codigo, meio, email, volta, favorito, criado_em, vence_em, usado_em FROM acesso WHERE codigo = ? FOR UPDATE", codigo).
			Scan(&dados.Codigo, &dados.Meio, &dados.Email, &dados.Volta, &dados.Favorito, &dados.CriadoEm, &dados.VenceEm, &usadoEm)
		if errors.Is(erro, sql.ErrNoRows) {
			return cliente.NovoAcessoRecusado()
		}
		if erro != nil {
			return erro
		}
		dados.UsadoEm = usadoEm.Time
		acesso := cliente.CarregarAcesso(dados)
		if erro := mudar(acesso); erro != nil {
			return erro
		}
		_, erro = transacao.ExecContext(contexto, "UPDATE acesso SET usado_em = ? WHERE codigo = ?", dataOuNulo(acesso.Dados().UsadoEm), codigo)
		return erro
	})
}

func (repo *AcessoMySQLRepo) ExcluirVencidos(contexto context.Context, agora time.Time) error {
	_, erro := repo.banco.ExecContext(contexto, "DELETE FROM acesso WHERE vence_em <= ?", agora.UTC())
	return erro
}

type SessaoMySQLRepo struct{ banco *sql.DB }

func NovoSessaoMySQLRepo(banco *sql.DB) *SessaoMySQLRepo { return &SessaoMySQLRepo{banco: banco} }

func (repo *SessaoMySQLRepo) Criar(contexto context.Context, sessao *cliente.Sessao) error {
	dados := sessao.Dados()
	_, erro := repo.banco.ExecContext(contexto, "INSERT INTO sessao (codigo, cliente, criada_em, vence_em) VALUES (?, ?, ?, ?)", dados.Codigo, dados.Cliente, dados.CriadaEm.UTC(), dados.VenceEm.UTC())
	return erro
}

func (repo *SessaoMySQLRepo) Obter(contexto context.Context, codigo string) (*cliente.Sessao, error) {
	var dados cliente.DadosDaSessao
	erro := repo.banco.QueryRowContext(contexto, "SELECT codigo, cliente, criada_em, vence_em FROM sessao WHERE codigo = ?", codigo).
		Scan(&dados.Codigo, &dados.Cliente, &dados.CriadaEm, &dados.VenceEm)
	if errors.Is(erro, sql.ErrNoRows) {
		return nil, cliente.NovoPrecisaEntrar()
	}
	return cliente.CarregarSessao(dados), erro
}

func (repo *SessaoMySQLRepo) Excluir(contexto context.Context, codigo string) error {
	_, erro := repo.banco.ExecContext(contexto, "DELETE FROM sessao WHERE codigo = ?", codigo)
	return erro
}

func (repo *SessaoMySQLRepo) ExcluirVencidas(contexto context.Context, agora time.Time) error {
	_, erro := repo.banco.ExecContext(contexto, "DELETE FROM sessao WHERE vence_em <= ?", agora.UTC())
	return erro
}

type CarrinhoMySQLRepo struct{ banco *sql.DB }

func NovoCarrinhoMySQLRepo(banco *sql.DB) *CarrinhoMySQLRepo { return &CarrinhoMySQLRepo{banco: banco} }

func (repo *CarrinhoMySQLRepo) Obter(contexto context.Context, dona string) (*carrinho.Carrinho, error) {
	return carregarCarrinho(contexto, repo.banco, dona)
}

func carregarCarrinho(contexto context.Context, origem leitor, dona string) (*carrinho.Carrinho, error) {
	var dados carrinho.Dados
	erro := percorrer(contexto, origem, "SELECT sku, quantidade FROM cliente_carrinho WHERE cliente = ? ORDER BY posicao", []any{dona}, func(ler func(...any) error) error {
		var item carrinho.Item
		erro := ler(&item.SKU, &item.Quantidade)
		dados.Itens = append(dados.Itens, item)
		return erro
	})
	if erro != nil {
		return nil, erro
	}
	return carrinho.CriarCarrinho(dados)
}

func (repo *CarrinhoMySQLRepo) Alterar(contexto context.Context, dona string, mudar func(*carrinho.Carrinho) (*carrinho.Carrinho, error)) (*carrinho.Carrinho, error) {
	var novo *carrinho.Carrinho
	erro := banco.Transacao(contexto, repo.banco, func(transacao *sql.Tx) error {
		// Um carrinho vazio não tem linhas para travar, então a trava é na cliente.
		var existe int
		if erro := transacao.QueryRowContext(contexto, "SELECT 1 FROM cliente WHERE id = ? FOR UPDATE", dona).Scan(&existe); erro != nil {
			if errors.Is(erro, sql.ErrNoRows) {
				return cliente.NovoPrecisaEntrar()
			}
			return erro
		}
		atual, erro := carregarCarrinho(contexto, transacao, dona)
		if erro != nil {
			return erro
		}
		if novo, erro = mudar(atual); erro != nil {
			return erro
		}
		if _, erro := transacao.ExecContext(contexto, "DELETE FROM cliente_carrinho WHERE cliente = ?", dona); erro != nil {
			return erro
		}
		var linhas [][]any
		for posicao, item := range novo.Dados().Itens {
			linhas = append(linhas, []any{dona, posicao, item.SKU, item.Quantidade})
		}
		return inserir(contexto, transacao, "cliente_carrinho (cliente, posicao, sku, quantidade)", linhas)
	})
	return novo, erro
}
