// Package service traz os contratos dos serviços de fora da loja.
package service

import (
	"context"

	"ecraft/backend/domain/frete"
)

// FreteService devolve FreteIndisponivel quando a transportadora não responde.
type FreteService interface {
	Cotar(contexto context.Context, destino frete.CEP, pacote frete.Pacote) ([]frete.Servico, error)
}
