package service

import (
	"context"

	"ecraft/backend/domain/frete"
)

// CepMockService conhece poucos CEPs: 88888-888 imita o serviço fora do ar, e o resto não existe.
type CepMockService struct{}

func (CepMockService) Buscar(_ context.Context, cep frete.CEP) (frete.Local, error) {
	switch cep.Numeros() {
	case "01001000":
		return frete.Local{Rua: "Praça da Sé", Bairro: "Sé", Cidade: "São Paulo", Estado: "SP"}, nil
	case "18150000":
		return frete.Local{Cidade: "Ibiúna", Estado: "SP"}, nil
	case "88888888":
		return frete.Local{}, frete.NovoCEPForaDoAr()
	}
	return frete.Local{}, frete.NovoCEPNaoEncontrado()
}
