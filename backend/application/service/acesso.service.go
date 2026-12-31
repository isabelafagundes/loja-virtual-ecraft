package service

import (
	"context"
	"time"

	"ecraft/backend/domain"
)

// Identidade é o que o Google garante sobre quem entrou.
type Identidade struct {
	domain.ObjetoDeValor `json:"-"`
	Email                string `json:"email"`
	Nome                 string `json:"nome"`
	EmailConfirmado      bool   `json:"-"`
}

// LoginGoogleService segue o caminho do OAuth: leva ao Google e, na volta, troca o código pela identidade.
type LoginGoogleService interface {
	// Iniciar devolve a página onde ela escolhe a conta. O estado volta junto, para conferir que foi ela quem pediu.
	Iniciar(contexto context.Context, estado string) (endereco string, erro error)
	// Concluir aceita cada código uma vez.
	Concluir(contexto context.Context, codigo string) (Identidade, error)
}

// SimuladorGoogleService faz o papel da página do Google. Nunca em produção.
type SimuladorGoogleService interface {
	Escolher(contexto context.Context, identidade Identidade) (codigo string, erro error)
}

// LimiteService conta tentativas. Devolve falso quando já houve demais no período.
type LimiteService interface {
	Permitir(chave string, maximo int, periodo time.Duration) bool
}
