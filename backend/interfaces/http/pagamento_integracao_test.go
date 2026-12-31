package http

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"ecraft/backend/domain/pedido"
	"ecraft/backend/infrastructure/repo"
	"ecraft/backend/infrastructure/service"
)

// caixa é a loja com um relógio que o teste adianta.
type caixa struct {
	t        *testing.T
	banco    *sql.DB
	opcoes   Opcoes
	rotas    *http.ServeMux
	provedor *service.PagamentoMockService
	agora    time.Time
	sku      string
	compras  int
}

func abrirCaixa(t *testing.T) *caixa {
	t.Helper()
	banco, _ := lojaMySQL(t)
	c := &caixa{t: t, banco: banco, opcoes: opcoesMySQL(banco), agora: time.Now().UTC().Truncate(time.Second)}
	relogio := func() time.Time { return c.agora }
	c.provedor = service.NovoPagamentoMockService(relogio)
	c.opcoes.Compra.Agora, c.opcoes.Pagamento.Agora, c.opcoes.Pagamento.Provedor, c.opcoes.Simulacao.Simulador = relogio, relogio, c.provedor, c.provedor
	c.rotas = novasRotas(c.opcoes)
	produtos := repo.NovoProdutoMySQLRepo(banco)
	if erro := repo.CarregarExemplo(context.Background(), c.agora, repo.NovoDepartamentoMySQLRepo(banco), produtos, repo.NovoEstoqueMySQLRepo(banco)); erro != nil {
		t.Fatal(erro)
	}
	c.sku = skusDe(t, produtos, "cisnes")[0]
	return c
}

// comprar leva dois dos três cisnes e abre a página de pagamento.
func (c *caixa) comprar() string {
	c.t.Helper()
	c.compras++
	var feito pedido.ResumoPedido
	pedir(c.t, c.rotas, "POST", "/api/pedidos", emJSON(c.t, compraDeTeste(c.sku, fmt.Sprint("pagar", c.compras))), 200, &feito)
	c.abrirPagamento(feito.Codigo)
	return feito.Codigo
}

func (c *caixa) abrirPagamento(codigo string) {
	c.t.Helper()
	var resposta struct{ Endereco string }
	pedir(c.t, c.rotas, "POST", "/api/pedidos/"+codigo+"/pagamento", "", 200, &resposta)
	if resposta.Endereco != "/pagamento-simulado/"+codigo {
		c.t.Fatal(resposta.Endereco)
	}
}

func (c *caixa) pagar(codigo string, forma pedido.Forma, recusar bool) {
	c.t.Helper()
	pedir(c.t, c.rotas, "POST", "/api/simulacao/"+codigo+"/pagar", emJSON(c.t, map[string]any{"forma": forma, "recusar": recusar}), 204, nil)
}

func (c *caixa) avisar(corpo []byte, assinatura string, status int) {
	c.t.Helper()
	requisicao := httptest.NewRequest("POST", "/api/pagamentos/aviso", strings.NewReader(string(corpo)))
	requisicao.Header.Set("X-Assinatura", assinatura)
	gravador := httptest.NewRecorder()
	c.rotas.ServeHTTP(gravador, requisicao)
	if gravador.Code != status {
		c.t.Fatalf("aviso: %d, esperava %d: %s", gravador.Code, status, gravador.Body)
	}
}

func (c *caixa) conferir() {
	c.t.Helper()
	if erro := c.opcoes.Pagamento.Conferir(context.Background()); erro != nil {
		c.t.Fatal(erro)
	}
}

func (c *caixa) esperar(codigo string, situacao pedido.Situacao, disponivel int) pedido.ResumoPedido {
	c.t.Helper()
	var visto pedido.ResumoPedido
	pedir(c.t, c.rotas, "GET", "/api/pedidos/"+codigo, "", 200, &visto)
	estoque, erro := repo.NovoEstoqueMySQLRepo(c.banco).ObterPorSKU(context.Background(), c.sku)
	if erro != nil {
		c.t.Fatal(erro)
	}
	if visto.Situacao != situacao || estoque.Disponivel() != disponivel {
		c.t.Fatalf("%s com %d disponíveis, esperava %s com %d", visto.Situacao, estoque.Disponivel(), situacao, disponivel)
	}
	return visto
}

func TestPixNaoPagoEm30Minutos(t *testing.T) {
	c := abrirCaixa(t)
	codigo := c.comprar()
	c.agora = c.agora.Add(10 * time.Minute)
	c.pagar(codigo, pedido.Pix, false)
	visto := c.esperar(codigo, pedido.AguardandoPagamento, 1)
	if !visto.VenceEm.Equal(c.agora.Add(30*time.Minute)) || visto.Pagamento == nil || visto.Pagamento.Situacao != pedido.Pendente {
		t.Errorf("%+v", visto)
	}
	c.agora = c.agora.Add(30*time.Minute - time.Second)
	c.conferir()
	c.esperar(codigo, pedido.AguardandoPagamento, 1)
	c.agora = c.agora.Add(time.Second)
	c.conferir()
	if visto := c.esperar(codigo, pedido.Cancelado, 3); visto.PodePagar {
		t.Error("cancelado não pode ser pago")
	}
	// O Pix que sobrou foi desligado no provedor.
	if _, _, erro := c.provedor.ConfirmarPendente(context.Background(), codigo); erro == nil {
		t.Error("o Pix ainda podia ser pago")
	}
	pedir(t, c.rotas, "POST", "/api/pedidos/"+codigo+"/pagamento", "", 409, nil)
}

func TestBoletoTemTresDias(t *testing.T) {
	c := abrirCaixa(t)
	codigo := c.comprar()
	c.pagar(codigo, pedido.Boleto, false)
	c.agora = c.agora.Add(3*24*time.Hour - time.Second)
	c.conferir()
	c.esperar(codigo, pedido.AguardandoPagamento, 1)
	pedir(t, c.rotas, "POST", "/api/simulacao/"+codigo+"/avancar", "", 204, nil)
	c.agora = c.agora.Add(time.Hour)
	c.conferir()
	c.esperar(codigo, pedido.Pago, 1)
}

func TestRecusadoTentaDeNovo(t *testing.T) {
	c := abrirCaixa(t)
	codigo := c.comprar()
	c.pagar(codigo, pedido.Cartao, true)
	if visto := c.esperar(codigo, pedido.AguardandoPagamento, 1); !visto.PodePagar || visto.Pagamento.Situacao != pedido.Recusado {
		t.Errorf("%+v", visto)
	}
	c.abrirPagamento(codigo)
	c.pagar(codigo, pedido.Saldo, false)
	c.esperar(codigo, pedido.Pago, 1)
	pedir(t, c.rotas, "POST", "/api/pedidos/"+codigo+"/pagamento", "", 409, nil)
	// Voltar do pagamento com um endereço inventado não muda nada.
	outro := c.sku
	c.sku = skusDe(t, repo.NovoProdutoMySQLRepo(c.banco), "caneta-rosa")[0]
	compra := compraDeTeste(c.sku, "voltar")
	compra["itens"].([]map[string]any)[0]["quantidade"], compra["totalVistoCentavos"] = 1, 29_80
	var feito pedido.ResumoPedido
	pedir(t, c.rotas, "POST", "/api/pedidos", emJSON(t, compra), 200, &feito)
	texto := pedir(t, c.rotas, "GET", "/api/pedidos/"+feito.Codigo+"?status=approved&collection_status=approved", "", 200, nil)
	if !strings.Contains(texto, `"situacao":"aguardando-pagamento"`) {
		t.Error("o endereço de volta marcou como pago")
	}
	c.sku = outro
}

func TestAvisosFalsosRepetidosEForaDeOrdem(t *testing.T) {
	c, contexto := abrirCaixa(t), context.Background()
	codigo := c.comprar()
	pendente, assinaturaPendente, erro := c.provedor.Pagar(contexto, codigo, pedido.Pix, false)
	if erro != nil {
		t.Fatal(erro)
	}
	aprovado, assinatura, erro := c.provedor.ConfirmarPendente(contexto, codigo)
	if erro != nil {
		t.Fatal(erro)
	}
	c.avisar(aprovado, "", 403)
	c.avisar(aprovado, strings.Repeat("0", 64), 403)
	c.avisar([]byte(`{"id":"x","pagamento":"y"}`), assinatura, 403)
	c.esperar(codigo, pedido.AguardandoPagamento, 1)

	// O provedor cai no meio: o aviso não é dado como tratado e o próximo envio funciona.
	c.provedor.ForaDoAr = true
	c.avisar(aprovado, assinatura, 500)
	c.provedor.ForaDoAr = false

	var espera sync.WaitGroup
	for range 8 {
		espera.Go(func() {
			if erro := c.opcoes.Pagamento.ReceberAviso(contexto, aprovado, assinatura); erro != nil {
				t.Error(erro)
			}
		})
	}
	espera.Wait()
	c.avisar(pendente, assinaturaPendente, 204)
	c.esperar(codigo, pedido.Pago, 1)
	var vendas, mudancas int
	if erro := c.banco.QueryRow("SELECT (SELECT COUNT(*) FROM estoque_movimentacao WHERE motivo LIKE 'Venda%'), (SELECT COUNT(*) FROM pedido_historico)").Scan(&vendas, &mudancas); erro != nil {
		t.Fatal(erro)
	}
	if vendas != 1 || mudancas != 2 {
		t.Errorf("%d vendas e %d mudanças: o aviso repetido contou de novo", vendas, mudancas)
	}
}

func TestAvisoPerdidoEProvedorForaDoAr(t *testing.T) {
	c, contexto := abrirCaixa(t), context.Background()
	codigo := c.comprar()
	c.pagar(codigo, pedido.Pix, false)
	// Pagou, mas o aviso nunca chegou.
	if _, _, erro := c.provedor.ConfirmarPendente(contexto, codigo); erro != nil {
		t.Fatal(erro)
	}
	c.agora = c.agora.Add(30 * time.Minute)
	c.provedor.ForaDoAr = true
	if erro := c.opcoes.Pagamento.Conferir(contexto); erro == nil {
		t.Error("a falha do provedor sumiu")
	}
	c.esperar(codigo, pedido.AguardandoPagamento, 1)
	pedir(t, c.rotas, "POST", "/api/pedidos/"+codigo+"/pagamento", "", 409, nil)
	c.provedor.ForaDoAr = false
	c.conferir()
	c.esperar(codigo, pedido.Pago, 1)
}

func TestPagamentoNoInstanteDoVencimento(t *testing.T) {
	c, contexto := abrirCaixa(t), context.Background()
	for range 6 {
		codigo := c.comprar()
		c.pagar(codigo, pedido.Pix, false)
		c.agora = c.agora.Add(30 * time.Minute)
		aviso, assinatura, erro := c.provedor.ConfirmarPendente(contexto, codigo)
		if erro != nil {
			t.Fatal(erro)
		}
		var espera sync.WaitGroup
		espera.Go(func() {
			if erro := c.opcoes.Pagamento.Conferir(contexto); erro != nil {
				t.Error(erro)
			}
		})
		espera.Go(func() {
			if erro := c.opcoes.Pagamento.ReceberAviso(contexto, aviso, assinatura); erro != nil {
				t.Error(erro)
			}
		})
		espera.Wait()
		c.esperar(codigo, pedido.Pago, 1)
		if _, erro := c.banco.Exec("UPDATE estoque SET saldo = 3 WHERE sku = ?", c.sku); erro != nil {
			t.Fatal(erro)
		}
	}
}

func TestSimulacaoNaoExisteEmProducao(t *testing.T) {
	c := abrirCaixa(t)
	codigo := c.comprar()
	c.opcoes.Simulacao = nil
	pedir(t, novasRotas(c.opcoes), "POST", "/api/simulacao/"+codigo+"/pagar", `{"forma":"cartao"}`, 404, nil)
	c.esperar(codigo, pedido.AguardandoPagamento, 1)
}
