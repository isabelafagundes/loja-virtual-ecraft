package http

import (
	"context"
	"fmt"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"ecraft/backend/application/component"
	"ecraft/backend/domain"
	"ecraft/backend/domain/pedido"
	"ecraft/backend/infrastructure/service"
)

// mesa é a Ana cuidando de um pedido.
type mesa struct {
	*caixa
	ana     *navegador
	entrada *caixaDeEntrada
	codigo  string
	numero  int
	visto   pedido.PedidoNoPainel
}

func abrirMesa(t *testing.T) *mesa {
	t.Helper()
	c := abrirCaixa(t)
	c.opcoes.Painel.Notas = &service.NotaLocalService{Pasta: t.TempDir()}
	return &mesa{caixa: c, ana: abrirPainel(t, c), entrada: &caixaDeEntrada{}}
}

// vender deixa um pedido de R$ 46,70 pago e guarda o seu número.
func (m *mesa) vender() {
	m.t.Helper()
	m.codigo = m.comprar()
	m.pagar(m.codigo, pedido.Cartao, false)
	m.numero = m.esperar(m.codigo, pedido.Pago, 1).Numero
	m.ver()
}

func (m *mesa) ver() {
	m.t.Helper()
	m.visto = pedido.PedidoNoPainel{}
	m.ana.pedir("GET", fmt.Sprintf("/api/painel/pedidos/%d", m.numero), nil, 200, &m.visto)
}

func (m *mesa) fazer(metodo, caminho string, corpo any, status int) string {
	m.t.Helper()
	texto := m.ana.pedir(metodo, fmt.Sprintf("/api/painel/pedidos/%d%s", m.numero, caminho), corpo, status, nil)
	m.ver()
	return texto
}

func (m *mesa) reembolsar(chave string, valor, restante domain.Dinheiro, voltam bool, status int) string {
	m.t.Helper()
	return m.fazer("POST", "/reembolsos", m.devolucao(chave, valor, restante, voltam), status)
}

func (m *mesa) devolucao(chave string, valor, restante domain.Dinheiro, voltam bool) map[string]any {
	return map[string]any{"chave": "chave-da-devolucao-" + chave, "pagamento": m.visto.Pagamentos[len(m.visto.Pagamentos)-1].ID, "valorCentavos": valor, "restanteVistoCentavos": restante, "motivo": "Desistiu", "voltamPecas": voltam}
}

// chegaram confere os e-mails novos desde a última vez.
func (m *mesa) chegaram(assuntos ...string) {
	m.t.Helper()
	m.entrada.assuntos = nil
	if erro := m.correio(m.entrada).Enviar(context.Background()); erro != nil {
		m.t.Fatal(erro)
	}
	conferirAssuntos(m.t, m.entrada, assuntos...)
}

func (m *mesa) enviarPDF(conteudo string, status int) {
	m.t.Helper()
	requisicao := httptest.NewRequest("PUT", fmt.Sprintf("/api/painel/pedidos/%d/nota/arquivo", m.numero), strings.NewReader(conteudo))
	for _, guardado := range m.ana.cookies {
		requisicao.AddCookie(guardado)
	}
	gravador := httptest.NewRecorder()
	m.rotas.ServeHTTP(gravador, requisicao)
	if gravador.Code != status {
		m.t.Fatalf("nota: %d, esperava %d: %s", gravador.Code, status, gravador.Body)
	}
}

func TestDoPagoAoEntregue(t *testing.T) {
	m := abrirMesa(t)
	m.vender()
	m.chegaram("recebemos a sua compra", "pagamento confirmado")
	if v := m.visto; v.Comprador.CPF != "12345678909" || v.Total != 46_70 || v.Livre != 46_70 || v.Proximo != "separar" || v.PodeGerarEtiqueta || len(v.Itens) != 1 || v.Itens[0].SKU != m.sku {
		t.Errorf("%+v", v)
	}
	m.fazer("POST", "/etiqueta", nil, 409)
	m.fazer("GET", "/etiqueta", nil, 404)
	m.fazer("POST", "/enviar", map[string]string{"rastreio": "BR1"}, 409)
	m.fazer("POST", "/separar", nil, 200)
	m.fazer("POST", "/separar", nil, 409)
	m.chegaram()

	// Gerar de novo não compra outra etiqueta.
	for range 2 {
		m.fazer("POST", "/etiqueta", nil, 200)
	}
	if !m.visto.TemEtiqueta || m.visto.PodeGerarEtiqueta || m.visto.Entrega.Rastreio != fmt.Sprintf("EXEMPLO%dBR", m.numero) || m.visto.Situacao != pedido.EmSeparacao {
		t.Errorf("%+v", m.visto)
	}
	if texto := m.fazer("GET", "/etiqueta", nil, 200); !strings.HasPrefix(texto, "%PDF-") {
		t.Error(texto)
	}
	if texto := m.fazer("POST", "/enviar", map[string]string{"rastreio": " "}, 422); !strings.Contains(texto, `"campo":"rastreio"`) {
		t.Error(texto)
	}
	m.fazer("POST", "/enviar", map[string]string{"rastreio": "BR1"}, 200)
	m.fazer("PUT", "/rastreio", map[string]string{"rastreio": "BR2"}, 200)
	m.chegaram("está a caminho", "o código de rastreio mudou")
	m.fazer("POST", "/entregar", nil, 200)
	m.fazer("PUT", "/rastreio", map[string]string{"rastreio": "BR3"}, 409)
	m.chegaram("foi entregue")
	if h := m.visto.Historico; len(h) != 5 || h[4].Situacao != pedido.Entregue || h[4].Responsavel != "Ana" || m.visto.Proximo != "" {
		t.Errorf("%+v", h)
	}
	if visto := m.esperar(m.codigo, pedido.Entregue, 1); visto.Entrega.Rastreio != "BR2" {
		t.Error(visto.Entrega)
	}
}

func TestEtiquetaForaDoAr(t *testing.T) {
	m := abrirMesa(t)
	m.opcoes.Painel.Etiquetas = &service.EtiquetaMockService{ForaDoAr: true}
	m.vender()
	m.fazer("POST", "/separar", nil, 200)
	if texto := m.fazer("POST", "/etiqueta", nil, 503); !strings.Contains(texto, "à mão") || m.visto.TemEtiqueta {
		t.Error(texto)
	}
	m.fazer("POST", "/enviar", map[string]string{"rastreio": "BR1"}, 200)
}

func TestNotaFiscal(t *testing.T) {
	m := abrirMesa(t)
	m.vender()
	m.fazer("GET", "/nota/arquivo", nil, 404)
	m.fazer("PUT", "/nota", map[string]string{"nota": " 000.123 "}, 200)
	m.enviarPDF("<script>", 422)
	m.enviarPDF("%PDF-"+strings.Repeat("a", tamanhoDaNota), 413)
	m.enviarPDF("%PDF-1.4 minha nota", 200)
	if m.ver(); m.visto.NotaNumero != "000.123" || !m.visto.NotaTemArquivo {
		t.Errorf("%+v", m.visto)
	}
	if texto := m.fazer("GET", "/nota/arquivo", nil, 200); texto != "%PDF-1.4 minha nota" {
		t.Error(texto)
	}
	// A página da cliente abre sem senha: não pode dizer nada da nota nem de quem mexeu.
	texto := pedir(t, m.rotas, "GET", "/api/pedidos/"+m.codigo, "", 200, nil)
	for _, segredo := range []string{"000.123", "Ana", "12345678909"} {
		if strings.Contains(texto, segredo) {
			t.Errorf("a página da cliente mostra %q", segredo)
		}
	}
	m.numero++
	m.ana.pedir("GET", fmt.Sprintf("/api/painel/pedidos/%d", m.numero), nil, 404, nil)
}

func TestReembolsoParcialETotal(t *testing.T) {
	m := abrirMesa(t)
	m.vender()
	m.chegaram("recebemos a sua compra", "pagamento confirmado")
	if texto := m.reembolsar("maior", 46_71, 46_70, false, 422); !strings.Contains(texto, `"campo":"valor"`) {
		t.Error(texto)
	}
	// Apertar o botão duas vezes devolve uma vez só.
	for range 2 {
		m.reembolsar("a", 10_00, 46_70, false, 200)
	}
	if m.visto.Situacao != pedido.Pago || m.visto.Livre != 36_70 || len(m.visto.Reembolsos) != 1 || m.visto.Reembolsos[0].Responsavel != "Ana" || m.visto.Reembolsos[0].Situacao != pedido.ReembolsoFeito {
		t.Fatalf("%+v", m.visto)
	}
	m.chegaram("devolvemos R$ 10,00")
	if visto := m.esperar(m.codigo, pedido.Pago, 1); visto.Devolvido != 10_00 || visto.ADevolver != 0 {
		t.Errorf("%+v", visto)
	}
	// Bia ainda via o valor antigo.
	m.reembolsar("b", 5_00, 46_70, false, 409)
	m.reembolsar("c", 36_70, 36_70, true, 200)
	m.esperar(m.codigo, pedido.Reembolsado, 3)
	m.chegaram("devolvemos o seu dinheiro")
	m.fazer("POST", "/separar", nil, 409)
	if texto := m.reembolsar("d", 1, 0, false, 422); !strings.Contains(texto, "Não há mais nada") {
		t.Error(texto)
	}
	m.conferir()
	m.chegaram()
	var item component.EstoqueDoPainel
	m.ana.pedir("GET", "/api/painel/estoque/"+m.sku, nil, 200, &item)
	if item.Historico[0].Motivo != fmt.Sprintf("Volta do pedido %d", m.numero) || item.Historico[0].Responsavel != "Ana" {
		t.Errorf("%+v", item.Historico[0])
	}
	conferirCadeia(t, item)
}

func TestReembolsoSemRespostaOuRecusado(t *testing.T) {
	m := abrirMesa(t)
	m.vender()
	m.chegaram("recebemos a sua compra", "pagamento confirmado")
	for _, falha := range []struct {
		nome         string
		ligar, volta func()
		restante     domain.Dinheiro
	}{
		{"fora", func() { m.provedor.ForaDoAr = true }, func() { m.provedor.ForaDoAr = false }, 46_70},
		// O dinheiro saiu, mas a loja não ficou sabendo.
		{"perdida", func() { m.provedor.SemResposta = true }, func() { m.provedor.SemResposta = false }, 36_70},
	} {
		falha.ligar()
		m.reembolsar(falha.nome, 10_00, falha.restante, false, 200)
		ultimo := func() pedido.Reembolso { return m.visto.Reembolsos[len(m.visto.Reembolsos)-1] }
		if ultimo().Situacao != pedido.ReembolsoAndando || m.visto.Livre != falha.restante-10_00 {
			t.Fatalf("%s: %+v", falha.nome, m.visto)
		}
		if erro := m.opcoes.Pagamento.Conferir(context.Background()); erro == nil {
			t.Error("a falha sumiu do registro")
		}
		m.chegaram()
		falha.volta()
		for range 2 {
			m.conferir()
		}
		if m.ver(); ultimo().Situacao != pedido.ReembolsoFeito || m.visto.Livre != falha.restante-10_00 {
			t.Errorf("%s: %+v", falha.nome, m.visto)
		}
		m.chegaram("devolvemos R$ 10,00")
	}
	if _, noProvedor, erro := m.provedor.Obter(context.Background(), m.visto.Pagamentos[0].ID); erro != nil || noProvedor.Devolvido != 20_00 {
		t.Errorf("saiu %s, %v", noProvedor.Devolvido, erro)
	}

	m.provedor.Recusar = true
	m.reembolsar("recusada", 26_70, 26_70, true, 200)
	if r := m.visto.Reembolsos[2]; r.Situacao != pedido.ReembolsoRecusado || r.Recusa == "" || m.visto.Livre != 26_70 || m.visto.Situacao != pedido.Pago {
		t.Errorf("%+v", m.visto)
	}
	m.chegaram()
	m.provedor.Recusar = false
	m.reembolsar("de-novo", 26_70, 26_70, false, 200)
	// As peças não voltaram: Ana desmarcou.
	m.esperar(m.codigo, pedido.Reembolsado, 1)
}

func TestDuasPessoasReembolsando(t *testing.T) {
	m := abrirMesa(t)
	m.vender()
	var espera sync.WaitGroup
	respostas := make(chan int, 8)
	for posicao := range 8 {
		espera.Go(func() {
			corpo := emJSON(t, m.devolucao(fmt.Sprint("junto-", posicao), 46_70, 46_70, true))
			requisicao := httptest.NewRequest("POST", fmt.Sprintf("/api/painel/pedidos/%d/reembolsos", m.numero), strings.NewReader(corpo))
			for _, guardado := range m.ana.cookies {
				requisicao.AddCookie(guardado)
			}
			gravador := httptest.NewRecorder()
			m.rotas.ServeHTTP(gravador, requisicao)
			respostas <- gravador.Code
		})
	}
	espera.Wait()
	close(respostas)
	feitos := 0
	for status := range respostas {
		if status == 200 {
			feitos++
		} else if status != 409 {
			t.Errorf("respondeu %d", status)
		}
	}
	if feitos != 1 {
		t.Errorf("%d devoluções", feitos)
	}
	m.esperar(m.codigo, pedido.Reembolsado, 3)
}

func TestDinheiroSemPedido(t *testing.T) {
	m, contexto := abrirMesa(t), context.Background()
	lista := func(situacao, texto string) []pedido.LinhaNoPainel {
		t.Helper()
		var pagina component.PaginaDePedidos
		m.ana.pedir("GET", "/api/painel/pedidos?situacao="+situacao+"&q="+texto, nil, 200, &pagina)
		return pagina.Pedidos
	}
	// Pagou o Pix depois do prazo, e a peça já era de outra pessoa.
	atrasado := m.comprar()
	m.pagar(atrasado, pedido.Pix, false)
	aviso, assinatura, erro := m.provedor.ConfirmarPendente(contexto, atrasado)
	if erro != nil {
		t.Fatal(erro)
	}
	if _, erro := m.banco.Exec("UPDATE pedido SET situacao = 'cancelado' WHERE codigo = ?", atrasado); erro != nil {
		t.Fatal(erro)
	}
	if _, erro := m.banco.Exec("UPDATE estoque SET saldo = 2 WHERE sku = ?", m.sku); erro != nil {
		t.Fatal(erro)
	}
	if _, erro := m.banco.Exec("UPDATE estoque_reserva SET pedido = 'outro'"); erro != nil {
		t.Fatal(erro)
	}
	m.avisar(aviso, assinatura, 204)
	m.numero = m.esperar(atrasado, pedido.Cancelado, 0).Numero
	m.chegaram("recebemos a sua compra", "vamos devolver um pagamento")
	var inicio component.InicioDoPainel
	m.ana.pedir("GET", "/api/painel/inicio", nil, 200, &inicio)
	if len(inicio.ADevolver) != 1 || inicio.ADevolver[0].ADevolver != 46_70 || len(lista("a-devolver", "")) != 1 {
		t.Fatalf("%+v", inicio.ADevolver)
	}
	m.ver()
	m.reembolsar("atrasado", 46_70, 46_70, true, 422)
	m.reembolsar("atrasado", 46_70, 46_70, false, 200)
	m.esperar(atrasado, pedido.Cancelado, 0)
	m.chegaram("devolvemos R$ 46,70")

	// Pagou duas vezes.
	if _, erro := m.banco.Exec("DELETE FROM estoque_reserva"); erro != nil {
		t.Fatal(erro)
	}
	m.codigo = m.comprar()
	primeiro, assinatura1, erro1 := m.provedor.Pagar(contexto, m.codigo, pedido.Cartao, false)
	segundo, assinatura2, erro2 := m.provedor.Pagar(contexto, m.codigo, pedido.Saldo, false)
	if erro1 != nil || erro2 != nil {
		t.Fatal(erro1, erro2)
	}
	if len(lista("a-devolver", "")) != 0 {
		t.Error("ainda não entrou nada")
	}
	m.avisar(primeiro, assinatura1, 204)
	if len(lista("a-devolver", "")) != 0 {
		t.Error("um pagamento só não sobra")
	}
	m.avisar(segundo, assinatura2, 204)
	if sobra := lista("a-devolver", ""); len(sobra) != 1 || sobra[0].ADevolver != 46_70 {
		t.Fatalf("%+v", sobra)
	}
	m.numero++
	m.ver()
	m.reembolsar("dobro", 46_70, 46_70, false, 200)
	m.esperar(m.codigo, pedido.Pago, 0)
	if len(lista("a-devolver", "")) != 0 || m.visto.Proximo != "separar" {
		t.Errorf("%+v", m.visto)
	}
	m.chegaram("recebemos a sua compra", "pagamento confirmado", "devolvemos R$ 46,70")
}

func TestListaDePedidos(t *testing.T) {
	m := abrirMesa(t)
	if _, erro := m.banco.Exec("UPDATE estoque SET saldo = 100 WHERE sku = ?", m.sku); erro != nil {
		t.Fatal(erro)
	}
	var primeiro, ultimo int
	for posicao := range pedidosNaLista {
		var feito pedido.ResumoPedido
		corpo := compraDeTeste(m.sku, fmt.Sprint("lista", posicao))
		if posicao == 0 {
			corpo["comprador"].(map[string]any)["nome"] = "Zélia 100% Silva"
		}
		pedir(t, m.rotas, "POST", "/api/pedidos", emJSON(t, corpo), 200, &feito)
		if posicao == 0 {
			primeiro = feito.Numero
		}
		ultimo = feito.Numero
	}
	ver := func(busca string) component.PaginaDePedidos {
		t.Helper()
		var pagina component.PaginaDePedidos
		m.ana.pedir("GET", "/api/painel/pedidos?"+busca, nil, 200, &pagina)
		return pagina
	}
	pagina := ver("")
	if len(pagina.Pedidos) != 30 || !pagina.TemMais || pagina.Pedidos[0].Numero != ultimo || pagina.Pedidos[0].Pecas != 2 {
		t.Fatalf("%d, %v", len(pagina.Pedidos), pagina.TemMais)
	}
	resto := ver(fmt.Sprintf("antes=%d", pagina.Pedidos[29].Numero))
	if len(resto.Pedidos) != pedidosNaLista-30 || resto.TemMais || resto.Pedidos[len(resto.Pedidos)-1].Numero != primeiro {
		t.Errorf("%+v", resto)
	}
	for busca, esperado := range map[string]int{
		fmt.Sprintf("q=%d", primeiro): 1, "q=zelia": 1, "q=100%25": 1, "q=_%25_": 0, "q=123.456.789-09": 30, "q=maria@exemplo": 30, "q=x'%20OR%201=1": 0,
		"situacao=pago": 0, "situacao=aguardando-pagamento&q=zelia": 1, "situacao=inventada": 0,
	} {
		if achados := len(ver(busca).Pedidos); achados != esperado {
			t.Errorf("%s: %d, esperava %d", busca, achados, esperado)
		}
	}
}

const pedidosNaLista = 32

func TestContaExcluidaComReembolso(t *testing.T) {
	m, contexto := abrirMesa(t), context.Background()
	m.vender()
	maria := abrirNavegador(t, m.rotas)
	maria.entrar("maria@exemplo.com")
	if erro := m.opcoes.Conta.Exclusao.Excluir(contexto, idDaCliente(t, m, "maria@exemplo.com")); erro != nil {
		t.Fatal(erro)
	}
	m.reembolsar("a", 46_70, 46_70, true, 200)
	m.chegaram("recebemos a sua compra", "pagamento confirmado", "devolvemos o seu dinheiro")
	m.agora = m.agora.Add(time.Hour)
	if erro := m.opcoes.Conta.Exclusao.EsquecerPedidos(contexto); erro != nil {
		t.Fatal(erro)
	}
	if m.ver(); m.visto.Comprador.Email != "" || m.visto.Comprador.Telefone != "" || m.visto.Comprador.CPF == "" {
		t.Errorf("%+v", m.visto.Comprador)
	}
}

func idDaCliente(t *testing.T, m *mesa, email string) string {
	t.Helper()
	var id string
	if erro := m.banco.QueryRow("SELECT id FROM cliente WHERE email = ?", email).Scan(&id); erro != nil {
		t.Fatal(erro)
	}
	return id
}
