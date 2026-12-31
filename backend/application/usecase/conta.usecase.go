package usecase

import (
	"context"
	"crypto/rand"
	"errors"
	"time"

	"ecraft/backend/application/repo"
	"ecraft/backend/domain/carrinho"
	"ecraft/backend/domain/cliente"
)

type ClienteUseCase struct{ repo repo.ClienteRepo }

func NovoClienteUseCase(repo repo.ClienteRepo) *ClienteUseCase { return &ClienteUseCase{repo} }

func (usecase *ClienteUseCase) ObterPorID(contexto context.Context, id string) (*cliente.Cliente, error) {
	return usecase.repo.ObterPorID(contexto, id)
}

// ObterOuCriar recebe um e-mail já confirmado. Na primeira vez, a conta nasce aqui.
func (usecase *ClienteUseCase) ObterOuCriar(contexto context.Context, email, nome string, agora time.Time) (*cliente.Cliente, error) {
	novo, erro := cliente.CriarCliente(cliente.Dados{ID: rand.Text(), Email: email, Nome: nome, CriadoEm: agora})
	if erro != nil {
		return nil, erro
	}
	return usecase.repo.ObterOuCriar(contexto, novo)
}

func (usecase *ClienteUseCase) Alterar(contexto context.Context, id string, mudar func(*cliente.Cliente) error) (*cliente.Cliente, error) {
	return usecase.repo.Alterar(contexto, id, mudar)
}

type AcessoUseCase struct{ repo repo.AcessoRepo }

func NovoAcessoUseCase(repo repo.AcessoRepo) *AcessoUseCase { return &AcessoUseCase{repo} }

// CriarLink devolve também o código secreto: ele só existe aqui e no e-mail.
func (usecase *AcessoUseCase) CriarLink(contexto context.Context, email string, destino cliente.Destino, agora time.Time) (*cliente.Acesso, string, error) {
	codigo := rand.Text()
	novo, erro := cliente.CriarAcessoPorLink(codigo, email, destino, agora)
	if erro != nil {
		return nil, "", erro
	}
	return novo, codigo, usecase.repo.Criar(contexto, novo)
}

func (usecase *AcessoUseCase) CriarGoogle(contexto context.Context, destino cliente.Destino, agora time.Time) (string, error) {
	estado := rand.Text()
	return estado, usecase.repo.Criar(contexto, cliente.CriarAcessoPorGoogle(estado, destino, agora))
}

func (usecase *AcessoUseCase) Usar(contexto context.Context, codigo string, meio cliente.Meio, agora time.Time) (cliente.DadosDoAcesso, error) {
	var usado cliente.DadosDoAcesso
	erro := usecase.repo.Alterar(contexto, cliente.Embaralhar(codigo), func(acesso *cliente.Acesso) error {
		erro := acesso.Usar(meio, agora)
		usado = acesso.Dados()
		return erro
	})
	return usado, erro
}

func (usecase *AcessoUseCase) ExcluirVencidos(contexto context.Context, agora time.Time) error {
	return usecase.repo.ExcluirVencidos(contexto, agora)
}

type SessaoUseCase struct{ repo repo.SessaoRepo }

func NovoSessaoUseCase(repo repo.SessaoRepo) *SessaoUseCase { return &SessaoUseCase{repo} }

// Abrir devolve o código que vai no cookie.
func (usecase *SessaoUseCase) Abrir(contexto context.Context, dona string, agora time.Time) (string, error) {
	codigo := rand.Text()
	return codigo, usecase.repo.Criar(contexto, cliente.CriarSessao(codigo, dona, agora))
}

func (usecase *SessaoUseCase) Obter(contexto context.Context, codigo string, agora time.Time) (cliente.DadosDaSessao, error) {
	if codigo == "" {
		return cliente.DadosDaSessao{}, cliente.NovoPrecisaEntrar()
	}
	sessao, erro := usecase.repo.Obter(contexto, cliente.Embaralhar(codigo))
	if erro != nil {
		return cliente.DadosDaSessao{}, erro
	}
	if !sessao.Vale(agora) {
		return cliente.DadosDaSessao{}, cliente.NovoPrecisaEntrar()
	}
	return sessao.Dados(), nil
}

func (usecase *SessaoUseCase) Fechar(contexto context.Context, codigo string) error {
	if codigo == "" {
		return nil
	}
	return usecase.repo.Excluir(contexto, cliente.Embaralhar(codigo))
}

func (usecase *SessaoUseCase) ExcluirVencidas(contexto context.Context, agora time.Time) error {
	return usecase.repo.ExcluirVencidas(contexto, agora)
}

type CarrinhoUseCase struct{ repo repo.CarrinhoRepo }

func NovoCarrinhoUseCase(repo repo.CarrinhoRepo) *CarrinhoUseCase { return &CarrinhoUseCase{repo} }

func (usecase *CarrinhoUseCase) Obter(contexto context.Context, dona string) (*carrinho.Carrinho, error) {
	return usecase.repo.Obter(contexto, dona)
}

// Juntar põe no carrinho da conta o que ela escolheu antes de entrar.
func (usecase *CarrinhoUseCase) Juntar(contexto context.Context, dona string, daVisitante carrinho.Dados) (*carrinho.Carrinho, error) {
	trazido, erro := carrinho.CriarCarrinho(daVisitante)
	if erro != nil {
		// Um carrinho estragado no navegador não pode impedir ninguém de entrar.
		trazido, _ = carrinho.CriarCarrinho(carrinho.Dados{})
	}
	return usecase.repo.Alterar(contexto, dona, func(daConta *carrinho.Carrinho) (*carrinho.Carrinho, error) {
		erro := daConta.Juntar(trazido)
		if errors.As(erro, new(carrinho.CarrinhoInvalido)) {
			// Os dois não cabem juntos: vale o que ela acabou de escolher.
			return trazido, nil
		}
		return daConta, erro
	})
}

func (usecase *CarrinhoUseCase) Trocar(contexto context.Context, dona string, dados carrinho.Dados) error {
	novo, erro := carrinho.CriarCarrinho(dados)
	if erro != nil {
		return erro
	}
	_, erro = usecase.repo.Alterar(contexto, dona, func(*carrinho.Carrinho) (*carrinho.Carrinho, error) { return novo, nil })
	return erro
}
