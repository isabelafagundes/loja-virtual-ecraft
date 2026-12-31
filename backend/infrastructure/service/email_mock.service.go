package service

import (
	"context"
	"errors"
	"os"
	"path/filepath"

	"ecraft/backend/domain/pedido"
)

// EmailMockService não envia nada: grava cada mensagem numa pasta, para conferir.
type EmailMockService struct {
	Pasta string
	// ForaDoAr imita o serviço sem responder. Só para testes.
	ForaDoAr bool
}

func (mock *EmailMockService) Enviar(_ context.Context, mensagem pedido.Mensagem) error {
	if mock.ForaDoAr {
		return errors.New("o e-mail simulado está fora do ar")
	}
	html, texto, erro := montarEmail(mensagem)
	if erro != nil {
		return erro
	}
	if erro := os.MkdirAll(mock.Pasta, 0o700); erro != nil {
		return erro
	}
	caminho := filepath.Join(mock.Pasta, mensagem.Chave)
	if erro := os.WriteFile(caminho+".html", []byte(html), 0o600); erro != nil {
		return erro
	}
	return os.WriteFile(caminho+".txt", []byte("Para: "+mensagem.Para+"\nAssunto: "+mensagem.Assunto+"\n\n"+texto), 0o600)
}
