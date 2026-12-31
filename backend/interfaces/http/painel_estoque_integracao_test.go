package http

import (
	"context"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"ecraft/backend/application/component"
	"ecraft/backend/domain/pedido"
	"ecraft/backend/infrastructure/repo"
)

func TestAjustarEstoque(t *testing.T) {
	c := abrirCaixa(t)
	ana := abrirPainel(t, c)
	caminho := "/api/painel/estoque/" + c.sku
	var item component.EstoqueDoPainel
	ajustar := func(visto, saldo, status int) string {
		t.Helper()
		var destino any
		if status == 200 {
			destino = &item
		}
		return ana.pedir("PUT", caminho, map[string]any{"saldoVisto": visto, "saldo": saldo, "motivo": "Contagem"}, status, destino)
	}
	ana.pedir("GET", caminho, nil, 200, &item)
	inicial := item.Linha.Saldo

	// Uma compra reserva duas peças, sem mudar o que está na prateleira.
	codigo := c.comprar()
	ana.pedir("GET", caminho, nil, 200, &item)
	if item.Linha.Saldo != inicial || item.Linha.Reservado != 2 || item.Linha.Disponivel != inicial-2 {
		t.Fatalf("%+v", item.Linha)
	}
	if corpo := ajustar(inicial, 1, 422); !strings.Contains(corpo, "Há 2 em pedidos") {
		t.Error(corpo)
	}
	c.pagar(codigo, pedido.Cartao, false)
	c.conferir()
	// A venda saiu enquanto Ana contava.
	if corpo := ajustar(inicial, 50, 409); !strings.Contains(corpo, "ESTOQUE_MUDOU") {
		t.Error(corpo)
	}
	ajustar(inicial-2, 50, 200)
	if item.Linha.Saldo != 50 || len(item.Historico) < 2 {
		t.Fatalf("%+v", item)
	}
	if m := item.Historico[0]; m.Responsavel != "Ana" || m.Motivo != "Contagem" || m.SaldoNovo != 50 || m.Em.IsZero() {
		t.Errorf("%+v", m)
	}
	if m := item.Historico[1]; !strings.HasPrefix(m.Motivo, "Venda do pedido") {
		t.Errorf("%+v", m)
	}
	conferirCadeia(t, item)

	ana.pedir("PUT", "/api/painel/estoque/NAO-EXISTE", map[string]any{"saldo": 5, "motivo": "x"}, 404, nil)
	if corpo := ana.pedir("PUT", caminho, map[string]any{"saldoVisto": 50, "saldo": 5}, 422, nil); !strings.Contains(corpo, "motivo") {
		t.Error(corpo)
	}
}

// conferirCadeia exige que cada mudança comece onde a anterior parou e termine no saldo de hoje.
func conferirCadeia(t *testing.T, item component.EstoqueDoPainel) {
	t.Helper()
	saldo := item.Linha.Saldo
	for _, m := range item.Historico {
		if m.SaldoNovo != saldo {
			t.Fatalf("mudança sem registro: %+v", item.Historico)
		}
		saldo = m.SaldoAnterior
	}
	if saldo != 0 {
		t.Errorf("o começo não foi registrado: %d", saldo)
	}
}

func TestAjusteDuranteCompras(t *testing.T) {
	c := abrirCaixa(t)
	ana := abrirPainel(t, c)
	caminho := "/api/painel/estoque/" + c.sku
	var item component.EstoqueDoPainel
	ana.pedir("GET", caminho, nil, 200, &item)
	ana.pedir("PUT", caminho, map[string]any{"saldoVisto": item.Linha.Saldo, "saldo": 10, "motivo": "Chegou mercadoria"}, 200, &item)
	inicial := item.Linha.Saldo
	var espera sync.WaitGroup
	compras, ajustes := make(chan int, 8), make(chan int, 4)
	for numero := range 8 {
		espera.Go(func() {
			gravador := httptest.NewRecorder()
			corpo := emJSON(t, compraDeTeste(c.sku, "junto-"+string(rune('a'+numero))))
			c.rotas.ServeHTTP(gravador, httptest.NewRequest("POST", "/api/pedidos", strings.NewReader(corpo)))
			compras <- gravador.Code
		})
	}
	for range 4 {
		espera.Go(func() {
			requisicao := httptest.NewRequest("PUT", caminho, strings.NewReader(emJSON(t, map[string]any{"saldoVisto": inicial, "saldo": 4, "motivo": "Perda"})))
			for _, guardado := range ana.cookies {
				requisicao.AddCookie(guardado)
			}
			gravador := httptest.NewRecorder()
			c.rotas.ServeHTTP(gravador, requisicao)
			ajustes <- gravador.Code
		})
	}
	espera.Wait()
	close(compras)
	close(ajustes)
	vendidas, feitos := 0, 0
	for status := range compras {
		if status == 200 || status == 201 {
			vendidas++
		} else if status != 409 {
			t.Errorf("compra respondeu %d", status)
		}
	}
	for status := range ajustes {
		if status == 200 {
			feitos++
		} else if status != 409 && status != 422 {
			t.Errorf("ajuste respondeu %d", status)
		}
	}
	guardado, erro := repo.NovoEstoqueMySQLRepo(c.banco).ObterPorSKU(context.Background(), c.sku)
	if erro != nil {
		t.Fatal(erro)
	}
	if feitos > 1 || vendidas == 0 || guardado.Disponivel() < 0 || guardado.Dados().Saldo-guardado.Disponivel() != vendidas*2 {
		t.Errorf("ajustes %d, vendas %d, saldo %d, disponível %d", feitos, vendidas, guardado.Dados().Saldo, guardado.Disponivel())
	}
	ana.pedir("GET", caminho, nil, 200, &item)
	conferirCadeia(t, item)

	var lista []component.LinhaDoEstoque
	ana.pedir("GET", "/api/painel/estoque?baixo=1", nil, 200, &lista)
	for _, linha := range lista {
		if !linha.Baixo {
			t.Errorf("%+v", linha)
		}
	}
	if len(lista) == 0 {
		t.Error("o alerta sumiu")
	}
}
