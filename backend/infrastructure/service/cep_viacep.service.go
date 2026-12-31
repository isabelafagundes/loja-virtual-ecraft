package service

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"time"

	"ecraft/backend/domain/frete"
)

// CepViaCepService consulta o ViaCEP pelo servidor, para o navegador da cliente não falar com outros sites.
type CepViaCepService struct {
	cliente  *http.Client
	endereco string
}

func NovoCepViaCepService() *CepViaCepService {
	return &CepViaCepService{&http.Client{Timeout: 5 * time.Second}, "https://viacep.com.br"}
}

func (servico *CepViaCepService) Buscar(contexto context.Context, cep frete.CEP) (frete.Local, error) {
	requisicao, erro := http.NewRequestWithContext(contexto, http.MethodGet, servico.endereco+"/ws/"+cep.Numeros()+"/json/", nil)
	if erro != nil {
		return frete.Local{}, erro
	}
	resposta, erro := servico.cliente.Do(requisicao)
	if erro != nil {
		// O erro traz o endereço com o CEP, que é da cliente: fica fora do registro.
		slog.Warn("o ViaCEP não respondeu")
		return frete.Local{}, frete.NovoCEPForaDoAr()
	}
	defer resposta.Body.Close()
	var corpo struct {
		Erro       any    `json:"erro"`
		Logradouro string `json:"logradouro"`
		Bairro     string `json:"bairro"`
		Localidade string `json:"localidade"`
		UF         string `json:"uf"`
	}
	if resposta.StatusCode != http.StatusOK || json.NewDecoder(io.LimitReader(resposta.Body, 64<<10)).Decode(&corpo) != nil {
		slog.Warn("o ViaCEP respondeu algo estranho", "status", resposta.StatusCode)
		return frete.Local{}, frete.NovoCEPForaDoAr()
	}
	if corpo.Erro != nil || corpo.Localidade == "" {
		return frete.Local{}, frete.NovoCEPNaoEncontrado()
	}
	return frete.Local{Rua: corpo.Logradouro, Bairro: corpo.Bairro, Cidade: corpo.Localidade, Estado: corpo.UF}, nil
}
