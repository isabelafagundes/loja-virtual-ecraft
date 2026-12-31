package cliente

import (
	"errors"
	"fmt"
	"testing"

	"ecraft/backend/domain"
	"ecraft/backend/domain/pedido"
)

func maria(t *testing.T) *Cliente {
	t.Helper()
	nova, erro := CriarCliente(Dados{ID: "1", Email: "maria@exemplo.com"})
	if erro != nil {
		t.Fatal(erro)
	}
	return nova
}

func casa(id, numero string, principal bool) Endereco {
	return Endereco{ID: id, Principal: principal, Endereco: pedido.Endereco{CEP: "01001-000", Rua: "Praça da Sé", Numero: numero, Bairro: "Sé", Cidade: "São Paulo", Estado: "sp"}}
}

func principais(cliente *Cliente) (ids []string) {
	for _, item := range cliente.Dados().Enderecos {
		if item.Principal {
			ids = append(ids, item.ID)
		}
	}
	return ids
}

func TestEnderecosDaConta(t *testing.T) {
	cliente := maria(t)
	conferir := func(quantos int, principal string) {
		t.Helper()
		if ids := principais(cliente); len(cliente.Dados().Enderecos) != quantos || len(ids) != 1 || ids[0] != principal {
			t.Errorf("%+v", cliente.Dados().Enderecos)
		}
	}
	fazer := func(erro error) {
		t.Helper()
		if erro != nil {
			t.Fatal(erro)
		}
	}
	fazer(cliente.AdicionarEndereco(casa("a", "10", false)))
	conferir(1, "a")
	fazer(cliente.AdicionarEndereco(casa("b", "20", false)))
	conferir(2, "a")
	// Igual ao primeiro: não repete.
	fazer(cliente.AdicionarEndereco(casa("c", " 10 ", false)))
	conferir(2, "a")
	fazer(cliente.MudarEndereco(casa("b", "21", true)))
	conferir(2, "b")
	// Desmarcar o principal não deixa a conta sem nenhum.
	fazer(cliente.MudarEndereco(casa("b", "22", false)))
	conferir(2, "b")
	fazer(cliente.ExcluirEndereco("b"))
	conferir(1, "a")
	if cliente.ExcluirEndereco("b") == nil || cliente.MudarEndereco(casa("z", "1", false)) == nil {
		t.Error("mexeu num endereço que não existe")
	}
	var errado domain.DadoErrado
	if erro := cliente.AdicionarEndereco(casa("d", "", false)); !errors.As(erro, &errado) || errado.Campo() != "numero" {
		t.Error(erro)
	}
	for posicao := 1; posicao < 10; posicao++ {
		fazer(cliente.AdicionarEndereco(casa(fmt.Sprint(posicao), fmt.Sprint("n", posicao), false)))
	}
	if cliente.AdicionarEndereco(casa("x", "99", false)) == nil {
		t.Error("passou de 10")
	}
	// Quem recebe os dados não muda a conta por fora.
	cliente.Dados().Enderecos[0].Rua = "outra"
	if cliente.Dados().Enderecos[0].Rua != "Praça da Sé" {
		t.Error("a cópia mudou a conta")
	}
}

func TestDadosDaConta(t *testing.T) {
	cliente := maria(t)
	cliente.CompletarNome("Maria")
	cliente.CompletarNome("Maria Exemplo")
	cliente.CompletarNome("Outro Nome")
	if cliente.Dados().Nome != "Maria Exemplo" {
		t.Error(cliente.Dados().Nome)
	}
	if erro := cliente.MudarDados(" Maria  Aparecida ", "(11) 90000-0000"); erro != nil || cliente.Dados().Nome != "Maria Aparecida" || cliente.Dados().Telefone != "11900000000" {
		t.Errorf("%v %+v", erro, cliente.Dados())
	}
	if cliente.MudarDados("Maria", "") == nil || cliente.MudarDados("Maria Exemplo", "123") == nil {
		t.Error("aceitou dado errado")
	}
	if erro := cliente.MudarDados("Maria Exemplo", " "); erro != nil || cliente.Dados().Telefone != "" {
		t.Error("o telefone é opcional")
	}
}

func TestFavoritos(t *testing.T) {
	cliente := maria(t)
	for _, produto := range []string{"p1", "p2", "p1"} {
		if erro := cliente.Favoritar(produto); erro != nil {
			t.Fatal(erro)
		}
	}
	cliente.Desfavoritar("p1")
	cliente.Desfavoritar("p1")
	if guardados := cliente.Dados().Favoritos; len(guardados) != 1 || guardados[0] != "p2" {
		t.Errorf("%v", guardados)
	}
}
