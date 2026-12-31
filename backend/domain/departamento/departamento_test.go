package departamento

import (
	"strings"
	"testing"
)

func TestCriarDepartamento(t *testing.T) {
	sub := func(id, nome string) Subdepartamento { return Subdepartamento{ID: id, Nome: nome} }
	casos := []struct {
		nome   string
		dados  Dados
		aceita bool
	}{
		{"completo", Dados{ID: "stencils", Nome: "Stencils", Subdepartamentos: []Subdepartamento{sub("croche", "Crochê"), sub("baby", "Baby")}}, true},
		{"sem subdepartamentos", Dados{ID: "pinceis", Nome: "Pincéis"}, true},
		{"sem nome", Dados{ID: "pinceis", Nome: " "}, false},
		{"endereço com acento", Dados{ID: "pincéis", Nome: "Pincéis"}, false},
		{"endereço reservado", Dados{ID: "saldao", Nome: "Saldão"}, false},
		{"sub repetido", Dados{ID: "stencils", Nome: "Stencils", Subdepartamentos: []Subdepartamento{sub("baby", "Baby"), sub("baby", "Bebê")}}, false},
		{"sub sem nome", Dados{ID: "stencils", Nome: "Stencils", Subdepartamentos: []Subdepartamento{sub("baby", "")}}, false},
	}
	for _, caso := range casos {
		t.Run(caso.nome, func(t *testing.T) {
			if _, erro := CriarDepartamento(caso.dados); (erro == nil) != caso.aceita {
				t.Errorf("erro: %v", erro)
			}
		})
	}
}

func TestLimiteDeTamanho(t *testing.T) {
	if _, erro := CriarDepartamento(Dados{ID: "a", Nome: strings.Repeat("ç", 61)}); erro == nil {
		t.Error("aceitou um nome longo demais")
	}
	if _, erro := CriarDepartamento(Dados{ID: "a", Nome: strings.Repeat("ç", 60)}); erro != nil {
		t.Error(erro)
	}
}
