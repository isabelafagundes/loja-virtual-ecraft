package pedido

import "testing"

func TestCriarFiltro(t *testing.T) {
	for texto, esperado := range map[string]Filtro{
		"":                  {},
		" #1001 ":           {Numero: 1001},
		"123.456.789-09":    {Documento: "12345678909"},
		"(11) 90000-0000":   {Documento: "11900000000"},
		"  Maria   Ex ":     {Texto: "Maria Ex"},
		"maria1@email.com":  {Texto: "maria1@email.com"},
		"99999999999999999": {Documento: "99999999999999999"},
	} {
		if obtido := CriarFiltro("", texto, -1, 0); obtido != esperado {
			t.Errorf("%q: %+v, esperava %+v", texto, obtido, esperado)
		}
	}
	if filtro := CriarFiltro("a-devolver", "", 9, 2); !filtro.ComDinheiroADevolver || filtro.Situacao != "" || filtro.AntesDe != 9 || filtro.Limite != 2 {
		t.Errorf("%+v", filtro)
	}
}
