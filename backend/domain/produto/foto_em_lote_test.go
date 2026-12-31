package produto

import (
	"strings"
	"testing"
)

func TestCodigoDaFoto(t *testing.T) {
	existe := func(codigo string) bool {
		return map[string]bool{"st-001": true, "kit_2": true, "7891": true}[strings.ToLower(codigo)]
	}
	for nome, esperado := range map[string]struct {
		codigo  string
		posicao int
	}{
		"ST-001.jpg": {"ST-001", 1}, "st-001_2.JPG": {"st-001", 2}, "ST-001_10.png": {"ST-001", 10}, "ST-001 (3).jpeg": {"ST-001", 3}, "ST-001(3).jpg": {"ST-001", 3},
		"kit_2.jpg": {"kit_2", 1}, "kit_2_3.jpg": {"kit_2", 3}, "7891.webp": {"7891", 1}, " ST-001 .jpg": {"ST-001", 1},
		"ST-0011.jpg": {}, "ST-001-2.jpg": {}, "foto.jpg": {}, ".jpg": {}, "": {}, "ST-001_x.jpg": {},
	} {
		if codigo, posicao := CodigoDaFoto(nome, existe); codigo != esperado.codigo || posicao != esperado.posicao {
			t.Errorf("%q: %q %d", nome, codigo, posicao)
		}
	}
}

func TestJuntarFotos(t *testing.T) {
	produto := criar(t, nil)
	if erro := produto.JuntarFotos([]string{"flores.webp", "b.jpg", "b.jpg"}); erro != nil {
		t.Fatal(erro)
	}
	if fotos := produto.Dados().Fotos; len(fotos) != 2 || fotos[1].Arquivo != "b.jpg" || fotos[1].Descricao == "" {
		t.Errorf("%+v", fotos)
	}
}
