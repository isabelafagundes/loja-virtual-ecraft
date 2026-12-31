package service

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"ecraft/backend/domain/frete"
)

func TestViaCep(t *testing.T) {
	respostas := map[string]string{
		"/ws/01001000/json/": `{"cep":"01001-000","logradouro":"Praça da Sé","bairro":"Sé","localidade":"São Paulo","uf":"SP"}`,
		"/ws/18150000/json/": `{"logradouro":"","bairro":"","localidade":"Ibiúna","uf":"SP"}`,
		"/ws/99999999/json/": `{"erro":"true"}`,
		"/ws/99999998/json/": `{"erro":true}`,
		"/ws/20000000/json/": `<html>manutenção</html>`,
	}
	servidor := httptest.NewServer(http.HandlerFunc(func(resposta http.ResponseWriter, requisicao *http.Request) {
		corpo, existe := respostas[requisicao.URL.Path]
		if !existe {
			resposta.WriteHeader(http.StatusInternalServerError)
			return
		}
		if requisicao.URL.Path == "/ws/20000000/json/" {
			time.Sleep(10 * time.Millisecond)
		}
		_, _ = resposta.Write([]byte(corpo))
	}))
	defer servidor.Close()
	buscar := func(endereco, texto string) (frete.Local, error) {
		cep, erro := frete.CriarCEP(texto)
		if erro != nil {
			t.Fatal(erro)
		}
		return (&CepViaCepService{&http.Client{Timeout: 2 * time.Second}, endereco}).Buscar(context.Background(), cep)
	}

	if local, erro := buscar(servidor.URL, "01001-000"); erro != nil || local != (frete.Local{Rua: "Praça da Sé", Bairro: "Sé", Cidade: "São Paulo", Estado: "SP"}) {
		t.Errorf("%+v %v", local, erro)
	}
	if local, erro := buscar(servidor.URL, "18150000"); erro != nil || local.Rua != "" || local.Cidade != "Ibiúna" {
		t.Errorf("cidade com um CEP só: %+v %v", local, erro)
	}
	for _, cep := range []string{"99999999", "99999998"} {
		if _, erro := buscar(servidor.URL, cep); !errors.As(erro, new(frete.CEPNaoEncontrado)) {
			t.Errorf("%s: %v", cep, erro)
		}
	}
	for _, cep := range []string{"20000000", "30000000"} {
		if _, erro := buscar(servidor.URL, cep); !errors.As(erro, new(frete.CEPForaDoAr)) {
			t.Errorf("%s: %v", cep, erro)
		}
	}
	servidor.Close()
	if _, erro := buscar(servidor.URL, "01001000"); !errors.As(erro, new(frete.CEPForaDoAr)) {
		t.Errorf("desligado: %v", erro)
	}
}
