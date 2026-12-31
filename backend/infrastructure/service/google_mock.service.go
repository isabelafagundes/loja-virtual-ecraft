package service

import (
	"context"
	"crypto/rand"
	"net/url"
	"sync"

	"ecraft/backend/application/service"
	"ecraft/backend/domain/cliente"
)

// GoogleMockService imita o Google: a própria loja mostra uma página para escolher a conta.
type GoogleMockService struct {
	trava   sync.Mutex
	codigos map[string]service.Identidade
}

func (mock *GoogleMockService) Iniciar(_ context.Context, estado string) (string, error) {
	return "/google-simulado?" + url.Values{"state": {estado}}.Encode(), nil
}

func (mock *GoogleMockService) Escolher(_ context.Context, identidade service.Identidade) (string, error) {
	email, erro := cliente.CriarEmail(identidade.Email)
	if erro != nil {
		return "", erro
	}
	identidade.Email, identidade.EmailConfirmado = email, true
	mock.trava.Lock()
	defer mock.trava.Unlock()
	if mock.codigos == nil {
		mock.codigos = map[string]service.Identidade{}
	}
	codigo := rand.Text()
	mock.codigos[codigo] = identidade
	return codigo, nil
}

func (mock *GoogleMockService) Concluir(_ context.Context, codigo string) (service.Identidade, error) {
	mock.trava.Lock()
	defer mock.trava.Unlock()
	identidade, existe := mock.codigos[codigo]
	if !existe {
		return service.Identidade{}, cliente.NovoAcessoRecusado()
	}
	delete(mock.codigos, codigo)
	return identidade, nil
}
