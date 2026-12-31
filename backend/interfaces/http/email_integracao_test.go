package http

import (
	"context"
	"errors"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"ecraft/backend/application/component"
	"ecraft/backend/domain/pedido"
	"ecraft/backend/infrastructure/repo"
)

// caixaDeEntrada guarda o que chegaria à cliente.
type caixaDeEntrada struct {
	trava     sync.Mutex
	assuntos  []string
	chaves    []string
	quebrados string
}

func (caixa *caixaDeEntrada) Enviar(_ context.Context, mensagem pedido.Mensagem) error {
	caixa.trava.Lock()
	defer caixa.trava.Unlock()
	if caixa.quebrados != "" && strings.Contains(mensagem.Assunto, caixa.quebrados) {
		return errors.New("serviço de e-mail fora do ar")
	}
	_, assunto, _ := strings.Cut(mensagem.Assunto, ": ")
	caixa.assuntos, caixa.chaves = append(caixa.assuntos, assunto), append(caixa.chaves, mensagem.Chave)
	return nil
}

func (c *caixa) correio(entrada *caixaDeEntrada) *component.EmailComponent {
	return &component.EmailComponent{
		Fila: repo.NovaFilaDeEmailMySQLService(c.banco), Pedidos: c.opcoes.Compra.Pedidos, Email: entrada,
		EnderecoDaLoja: "https://loja.test", Agora: func() time.Time { return c.agora },
	}
}

func conferirAssuntos(t *testing.T, entrada *caixaDeEntrada, esperados ...string) {
	t.Helper()
	if !slices.Equal(entrada.assuntos, esperados) {
		t.Fatalf("chegaram %q, esperava %q", entrada.assuntos, esperados)
	}
}

func TestUmEmailPorMudanca(t *testing.T) {
	c, contexto := abrirCaixa(t), context.Background()
	entrada := &caixaDeEntrada{}
	correio := c.correio(entrada)
	codigo := c.comprar()
	// O mesmo envio repetido não gera outro e-mail.
	pedir(t, c.rotas, "POST", "/api/pedidos", emJSON(t, compraDeTeste(c.sku, "pagar1")), 200, nil)
	c.pagar(codigo, pedido.Pix, false)
	c.conferir()

	// Dois programas enviando ao mesmo tempo não mandam o mesmo e-mail.
	var espera sync.WaitGroup
	for range 6 {
		espera.Go(func() {
			if erro := correio.Enviar(contexto); erro != nil {
				t.Error(erro)
			}
		})
	}
	espera.Wait()
	slices.Sort(entrada.assuntos)
	conferirAssuntos(t, entrada, "falta só pagar o Pix", "recebemos a sua compra")

	entrada.assuntos = nil
	for range 4 {
		pedir(t, c.rotas, "POST", "/api/simulacao/"+codigo+"/avancar", "", 204, nil)
	}
	pedir(t, c.rotas, "POST", "/api/simulacao/"+codigo+"/avancar", "", 409, nil)
	for range 2 {
		if erro := correio.Enviar(contexto); erro != nil {
			t.Fatal(erro)
		}
	}
	conferirAssuntos(t, entrada, "pagamento confirmado", "está a caminho", "foi entregue")
	slices.Sort(entrada.chaves)
	if len(slices.Compact(entrada.chaves)) != 5 {
		t.Errorf("chaves repetidas: %v", entrada.chaves)
	}
}

func TestEmailComFalhaTentaDeNovo(t *testing.T) {
	c, contexto := abrirCaixa(t), context.Background()
	entrada := &caixaDeEntrada{quebrados: "recebemos"}
	correio := c.correio(entrada)
	codigo := c.comprar()
	c.pagar(codigo, pedido.Cartao, false)
	// Um e-mail com falha não segura o outro, e a compra continua normal.
	if erro := correio.Enviar(contexto); erro == nil || strings.Contains(erro.Error(), "maria") {
		t.Errorf("a falha sumiu ou mostrou o e-mail da cliente: %v", erro)
	}
	conferirAssuntos(t, entrada, "pagamento confirmado")
	c.esperar(codigo, pedido.Pago, 1)

	entrada.quebrados = ""
	c.agora = c.agora.Add(59 * time.Second)
	if erro := correio.Enviar(contexto); erro != nil {
		t.Fatal(erro)
	}
	conferirAssuntos(t, entrada, "pagamento confirmado")
	c.agora = c.agora.Add(time.Second)
	if erro := correio.Enviar(contexto); erro != nil {
		t.Fatal(erro)
	}
	conferirAssuntos(t, entrada, "pagamento confirmado", "recebemos a sua compra")
}

func TestEmailDoPedidoCancelado(t *testing.T) {
	c, contexto := abrirCaixa(t), context.Background()
	entrada := &caixaDeEntrada{}
	correio := c.correio(entrada)
	codigo := c.comprar()
	c.pagar(codigo, pedido.Pix, false)
	c.agora = c.agora.Add(30 * time.Minute)
	c.conferir()
	c.esperar(codigo, pedido.Cancelado, 3)
	if erro := correio.Enviar(contexto); erro != nil {
		t.Fatal(erro)
	}
	// O lembrete para pagar perdeu o sentido e não sai.
	conferirAssuntos(t, entrada, "recebemos a sua compra", "foi cancelado")
	if erro := correio.Enviar(contexto); erro != nil {
		t.Fatal(erro)
	}
	conferirAssuntos(t, entrada, "recebemos a sua compra", "foi cancelado")
}
