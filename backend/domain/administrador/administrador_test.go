package administrador

import (
	"errors"
	"strings"
	"testing"
	"time"

	"ecraft/backend/domain"
	"ecraft/backend/domain/cliente"
)

var agora = time.Date(2026, 12, 27, 12, 0, 0, 0, time.UTC)

func TestCriarAdministrador(t *testing.T) {
	ana, erro := CriarAdministrador(" Ana@Exemplo.com ", "  Ana   Exemplo ", agora)
	if erro != nil || ana.Dados() != (Dados{"ana@exemplo.com", "Ana Exemplo", agora}) {
		t.Fatalf("%+v, %v", ana, erro)
	}
	for campo, dados := range map[string][2]string{"nome": {"ana@exemplo.com", " "}, "email": {"ana", "Ana"}} {
		_, erro := CriarAdministrador(dados[0], dados[1], agora)
		var errado domain.DadoErrado
		if !errors.As(erro, &errado) || errado.Campo() != campo {
			t.Errorf("%s: %v", campo, erro)
		}
	}
	if _, erro := CriarAdministrador("ana@exemplo.com", strings.Repeat("ã", 81), agora); erro == nil {
		t.Error("aceitou um nome longo demais")
	}
}

func TestRegraDeAcesso(t *testing.T) {
	ana, _ := CriarAdministrador("ana@exemplo.com", "Ana", agora)
	if erro := ana.ConferirEntrada(agora, agora.Add(7*24*time.Hour-time.Second)); erro != nil {
		t.Error(erro)
	}
	if erro := ana.ConferirEntrada(agora, agora.Add(7*24*time.Hour)); !errors.As(erro, new(cliente.PrecisaEntrar)) {
		t.Errorf("depois de uma semana: %v", erro)
	}
	if ana.ConferirRemocao("ana@exemplo.com") == nil || ana.ConferirRemocao("bia@exemplo.com") != nil {
		t.Error("só a si mesmo não pode")
	}
}
