package domain

import "testing"

func TestCriarEndereco(t *testing.T) {
	for nome, esperado := range map[string]string{
		"Coração de Mãe": "coracao-de-mae", "  Stencil 20 x 20 cm! ": "stencil-20-x-20-cm", "PINCÉIS & cia": "pinceis-cia",
		"../../etc/passwd": "etc-passwd", "***": "", "": "",
	} {
		if obtido := CriarEndereco(nome); obtido != esperado {
			t.Errorf("%q virou %q, esperava %q", nome, obtido, esperado)
		}
	}
}
