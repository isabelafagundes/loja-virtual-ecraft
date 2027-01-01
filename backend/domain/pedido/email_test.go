package pedido

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

func tipos(avisos []AvisoDeEmail) string {
	var nomes []string
	for _, aviso := range avisos {
		nomes = append(nomes, string(aviso.Tipo)+":"+aviso.Referencia)
	}
	return strings.Join(nomes, " ")
}

func TestEmailsDeCadaMudanca(t *testing.T) {
	atual, estoques := reservado(t, map[string]int{"A": 1, "B": 2})
	passo := func(esperado string, mudar func() error) {
		t.Helper()
		antes := CarregarPedido(atual.Dados())
		if erro := mudar(); erro != nil {
			t.Fatal(erro)
		}
		if obtido := tipos(atual.EmailsDesde(antes)); obtido != esperado {
			t.Errorf("%q, esperava %q", obtido, esperado)
		}
	}
	pagar := func(id string, forma Forma, situacao SituacaoPagamento) func() error {
		return func() error {
			return atual.ReceberPagamento(tentativa(id, forma, situacao), estoques, prazos, agora)
		}
	}
	if obtido := tipos(atual.EmailsDesde(CarregarPedido(Dados{}))); obtido != "recebido:0" {
		t.Errorf("pedido novo: %q", obtido)
	}
	passo("", pagar("a", Cartao, Recusado))
	passo("", pagar("b", Cartao, Pendente))
	passo("pendente:c", pagar("c", Pix, Pendente))
	passo("", pagar("c", Pix, Pendente))
	passo("cancelado:1", func() error { return atual.Cancelar(estoques, "prazo", Loja, agora) })
	passo("pago:2", pagar("c", Pix, Aprovado))
	passo("devolucao:d", pagar("d", Boleto, Aprovado))
	passo("", func() error { return atual.Separar("ana", agora) })
	passo("enviado:4", func() error { return atual.Enviar("BR1", "ana", agora) })
	passo("entregue:5", func() error { return atual.Entregar("ana", agora) })
	passo("", pagar("d", Boleto, PagamentoDevolvido))
	passo("reembolsado:6", pagar("c", Pix, PagamentoDevolvido))
}

func TestTextoDosEmails(t *testing.T) {
	em := func(situacao Situacao, pagamentos ...Pagamento) *Pedido {
		dados := novoPedido(t).Dados()
		dados.Situacao, dados.Pagamentos, dados.Entrega.Rastreio = situacao, pagamentos, "EXEMPLO1BR"
		dados.VenceEm = time.Date(2026, 12, 28, 1, 30, 0, 0, time.UTC)
		return CarregarPedido(dados)
	}
	for _, caso := range []struct {
		tipo   TipoEmail
		pedido *Pedido
		textos []string
	}{
		{EmailRecebido, em(AguardandoPagamento), []string{"Recebemos o seu pedido, Maria!", "2 x Stencil, 20 cm: R$", "Total: R$", "79,60"}},
		// 1h30 em Londres ainda é 22h30 do dia anterior em Brasília.
		{EmailPendente, em(AguardandoPagamento, tentativa("1", Pix, Pendente)), []string{"Falta só pagar o Pix", "27/12/2026 às 22:30", "79,60"}},
		{EmailPendente, em(AguardandoPagamento, tentativa("1", Boleto, Pendente)), []string{"Falta só pagar o boleto", "27/12/2026 às 22:30", "lotérica"}},
		{EmailPago, em(Pago), []string{"Pagamento confirmado. Obrigada, Maria!", "79,60"}},
		{EmailEnviado, em(Enviado), []string{"está a caminho", "EXEMPLO1BR", "Entrega econômica"}},
		{EmailEntregue, em(Entregue), []string{"foi entregue", "7 dias"}},
		{EmailCancelado, em(Cancelado), []string{"foi cancelado", "prazo para pagar acabou"}},
		{EmailReembolsado, em(Reembolsado), []string{"Devolvemos o seu dinheiro"}},
		{EmailDevolucao, em(Cancelado, tentativa("1", Pix, Aprovado)), []string{"Vamos devolver", "79,60"}},
	} {
		mensagem, vale := caso.pedido.Escrever(AvisoDeEmail{Tipo: caso.tipo}, "https://loja.test")
		texto := fmt.Sprint(mensagem)
		if !vale || mensagem.Para != "maria@exemplo.com" || !strings.HasPrefix(mensagem.Assunto, "Pedido 1001: ") || mensagem.Botao.Endereco != "https://loja.test/pedido/"+strings.Repeat("c", 26) {
			t.Errorf("%s: %+v", caso.tipo, mensagem)
		}
		for _, esperado := range caso.textos {
			if !strings.Contains(texto, esperado) {
				t.Errorf("%s: falta %q em %s", caso.tipo, esperado, texto)
			}
		}
		for _, segredo := range []string{"12345678909", "123.456", "11900000000"} {
			if strings.Contains(texto, segredo) {
				t.Errorf("%s mostra %q", caso.tipo, segredo)
			}
		}
	}

	// Na hora de enviar, estes já não fazem sentido.
	for tipo, atual := range map[TipoEmail]*Pedido{
		EmailPendente: em(Pago, tentativa("1", Pix, Aprovado)), EmailCancelado: em(Pago), EmailDevolucao: em(Pago, tentativa("1", Pix, Aprovado)), "outro": em(Pago),
	} {
		if _, vale := atual.Escrever(AvisoDeEmail{Tipo: tipo}, ""); vale {
			t.Errorf("%s não deveria sair", tipo)
		}
	}
}
