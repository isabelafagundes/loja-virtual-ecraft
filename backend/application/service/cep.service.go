package service

import (
	"context"

	"ecraft/backend/domain/frete"
)

// CepService devolve CEPNaoEncontrado ou CEPForaDoAr. Nos dois casos a cliente escreve o endereço.
type CepService interface {
	Buscar(contexto context.Context, cep frete.CEP) (frete.Local, error)
}
