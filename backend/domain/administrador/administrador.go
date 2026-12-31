// Package administrador diz quem da família entra no painel. Todas as pessoas têm o mesmo poder.
package administrador

import (
	"strings"
	"time"
	"unicode/utf8"

	"ecraft/backend/domain"
	"ecraft/backend/domain/cliente"
)

const (
	letrasNoNome = 80
	// A loja lembra a cliente por 60 dias. O painel pede para entrar de novo antes: ele mexe em dinheiro e estoque.
	validadeDaEntrada = 7 * 24 * time.Hour
)

type (
	// SemAcesso é a resposta para quem tem conta, mas não é da família.
	SemAcesso                 struct{ domain.FalhaDominio }
	AdministradorNaoExiste    struct{ domain.FalhaDominio }
	RemocaoDeSiMesmoProibida  struct{ domain.FalhaDominio }
	AdministradorJaCadastrado struct{ domain.FalhaDominio }
)

func NovoSemAcesso() error {
	return SemAcesso{domain.NovaFalhaDominio(domain.SemPermissao, "SEM_ACESSO_AO_PAINEL", "Esta área é só para quem cuida da loja.")}
}

func NovoAdministradorNaoExiste() error {
	return AdministradorNaoExiste{domain.NovaFalhaDominio(domain.NaoEncontrado, "ADMINISTRADOR_NAO_ENCONTRADO", "Esta pessoa não está mais na lista.")}
}

func NovoAdministradorJaCadastrado() error {
	return AdministradorJaCadastrado{domain.NovaFalhaDominio(domain.Conflito, "ADMINISTRADOR_JA_CADASTRADO", "Este e-mail já está na lista.")}
}

type Dados struct {
	// Email fica em minúsculas, igual ao da conta.
	Email    string    `json:"email"`
	Nome     string    `json:"nome"`
	CriadoEm time.Time `json:"criadoEm"`
}

type Administrador struct {
	domain.Agregado
	dados Dados
}

func CriarAdministrador(email, nome string, agora time.Time) (*Administrador, error) {
	nome = strings.Join(strings.Fields(nome), " ")
	if nome == "" || utf8.RuneCountInString(nome) > letrasNoNome {
		return nil, domain.NovoDadoErrado("nome", "Escreva o nome da pessoa, com até 80 letras.")
	}
	email, erro := cliente.CriarEmail(email)
	if erro != nil {
		return nil, erro
	}
	return CarregarAdministrador(Dados{Email: email, Nome: nome, CriadoEm: agora.UTC()}), nil
}

func CarregarAdministrador(dados Dados) *Administrador { return &Administrador{dados: dados} }

func (administrador *Administrador) Dados() Dados { return administrador.dados }

// ConferirEntrada pede para entrar de novo quando a sessão já tem uma semana.
func (administrador *Administrador) ConferirEntrada(entrouEm, agora time.Time) error {
	if agora.Before(entrouEm.Add(validadeDaEntrada)) {
		return nil
	}
	return cliente.PrecisaEntrar{FalhaDominio: domain.NovaFalhaDominio(domain.NaoEntrou, "PRECISA_ENTRAR", "Por segurança, o painel pede para entrar de novo a cada 7 dias.")}
}

// ConferirRemocao evita que alguém se tranque do lado de fora.
func (administrador *Administrador) ConferirRemocao(email string) error {
	if administrador.dados.Email == email {
		return RemocaoDeSiMesmoProibida{domain.NovaFalhaDominio(domain.Conflito, "REMOCAO_DE_SI_MESMO", "Você não pode tirar a si mesmo da lista. Peça a outra pessoa.")}
	}
	return nil
}
