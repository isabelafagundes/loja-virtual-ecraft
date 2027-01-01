// Package service guarda as implementações dos contratos de application/service.
package service

import (
	"context"

	"ecraft/backend/domain/frete"
)

// FreteMockService usa valores inventados por região do CEP, os mesmos do protótipo.
type FreteMockService struct {
	// ForaDoAr imita a transportadora sem responder.
	ForaDoAr bool
}

func (mock *FreteMockService) Servicos(context.Context) ([]frete.Servico, error) {
	return []frete.Servico{{ID: "economica", Nome: "Entrega econômica"}, {ID: "rapida", Nome: "Entrega rápida (SEDEX)"}}, nil
}

func (mock *FreteMockService) Cotar(_ context.Context, destino frete.CEP, _ frete.Pacote) ([]frete.Servico, error) {
	if mock.ForaDoAr {
		return nil, frete.NovoFreteIndisponivel()
	}
	economica := frete.Servico{ID: "economica", Nome: "Entrega econômica", Valor: 24_90, DiasMinimos: 7, DiasMaximos: 10}
	rapida := frete.Servico{ID: "rapida", Nome: "Entrega rápida (SEDEX)", Valor: 44_90, DiasMinimos: 3, DiasMaximos: 5}
	switch destino.Numeros()[0] {
	case '0', '1':
		economica.Valor, economica.DiasMinimos, economica.DiasMaximos = 14_90, 3, 5
		rapida.Valor, rapida.DiasMinimos, rapida.DiasMaximos = 22_90, 1, 2
	case '2', '3', '4', '8', '9':
		economica.Valor, economica.DiasMinimos, economica.DiasMaximos = 18_90, 4, 6
		rapida.Valor, rapida.DiasMinimos, rapida.DiasMaximos = 29_90, 2, 3
	}
	return []frete.Servico{economica, rapida}, nil
}
