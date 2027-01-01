package http

import (
	"fmt"
	"strings"
	"testing"
)

func TestLimiteDePedidos(t *testing.T) {
	c := abrirCaixa(t)
	c.opcoes.Compra.PedidosPorVisitante = 2
	if _, erro := c.banco.Exec("UPDATE estoque SET saldo = 10 WHERE sku = ?", c.sku); erro != nil {
		t.Fatal(erro)
	}
	comprar := func(chave string, status int) string {
		t.Helper()
		return pedir(t, c.rotas, "POST", "/api/pedidos", emJSON(t, compraDeTeste(c.sku, chave)), status, nil)
	}
	errada := compraDeTeste(c.sku, "limite-errada")
	errada["comprador"].(map[string]any)["email"] = "x"
	pedir(t, c.rotas, "POST", "/api/pedidos", emJSON(t, errada), 422, nil)
	for numero := range 2 {
		// O mesmo envio, repetido, é o mesmo pedido.
		comprar(fmt.Sprint("limite", numero), 200)
		comprar(fmt.Sprint("limite", numero), 200)
	}
	if resposta := comprar("limite-demais", 429); !strings.Contains(resposta, "MUITAS_TENTATIVAS") {
		t.Error(resposta)
	}
	var presas int
	if erro := c.banco.QueryRow("SELECT COUNT(*) FROM pedido").Scan(&presas); erro != nil || presas != 2 {
		t.Error("o recusado não pode prender peça:", presas, erro)
	}
}
