package banco

import (
	"context"
	"strings"
	"testing"
)

func TestAbrirNaoRevelaSenha(t *testing.T) {
	_, erro := Abrir(context.Background(), "ecraft:segredo@errado")
	if erro == nil || strings.Contains(erro.Error(), "segredo") {
		t.Errorf("erro: %v", erro)
	}
}
