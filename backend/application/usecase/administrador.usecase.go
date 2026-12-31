package usecase

import (
	"context"
	"time"

	"ecraft/backend/application/repo"
	"ecraft/backend/domain/administrador"
	"ecraft/backend/domain/cliente"
)

type AdministradorUseCase struct{ repo repo.AdministradorRepo }

func NovoAdministradorUseCase(repo repo.AdministradorRepo) *AdministradorUseCase {
	return &AdministradorUseCase{repo}
}

func (usecase *AdministradorUseCase) ObterPorEmail(contexto context.Context, email string) (*administrador.Administrador, error) {
	return usecase.repo.ObterPorEmail(contexto, email)
}

func (usecase *AdministradorUseCase) ObterTodos(contexto context.Context) ([]*administrador.Administrador, error) {
	return usecase.repo.ObterTodos(contexto)
}

func (usecase *AdministradorUseCase) Cadastrar(contexto context.Context, email, nome string, agora time.Time) error {
	novo, erro := administrador.CriarAdministrador(email, nome, agora)
	if erro != nil {
		return erro
	}
	return usecase.repo.Criar(contexto, novo)
}

func (usecase *AdministradorUseCase) Remover(contexto context.Context, quem *administrador.Administrador, email string) error {
	email, erro := cliente.CriarEmail(email)
	if erro != nil {
		return erro
	}
	if erro := quem.ConferirRemocao(email); erro != nil {
		return erro
	}
	return usecase.repo.Excluir(contexto, email)
}
