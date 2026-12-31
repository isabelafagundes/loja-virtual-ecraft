package termobuscado

import (
	"strings"
	"testing"
	"time"
)

func TestCriarTermoBuscado(t *testing.T) {
	for texto, esperado := range map[string]string{
		"  Flores   do CAMPO ": "flores do campo", "Coração": "coração", "st-001": "st-001",
		"ab": "", "": "", "12345": "", "...": "", strings.Repeat("a", 61): "", "a\x00bc": "",
	} {
		termo, erro := CriarTermoBuscado(texto, time.Now())
		if esperado == "" {
			if erro == nil {
				t.Errorf("aceitou %q", texto)
			}
			continue
		}
		if erro != nil || termo.Dados().Texto != esperado || termo.Dados().Vezes != 1 {
			t.Errorf("%q: %v, %v", texto, termo, erro)
		}
	}
}
