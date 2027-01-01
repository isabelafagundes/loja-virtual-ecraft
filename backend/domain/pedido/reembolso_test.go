package pedido

import (
	"strings"
	"testing"

	"ecraft/backend/domain"
)

// pago devolve um pedido de R$ 79,60 pago no Pix, com a loja sem nenhuma peça sobrando.
func pago(t *testing.T) (*Pedido, Prateleira) {
	t.Helper()
	atual, estoques := reservado(t, map[string]int{"A": 1, "B": 2})
	receber(t, atual, estoques, tentativa("1", Pix, Aprovado))
	return atual, estoques
}

func devolucao(numero, pagamento string, valor domain.Dinheiro) Reembolso {
	return Reembolso{ID: "chave-da-devolucao-" + numero, Pagamento: pagamento, Valor: valor, Motivo: "Desistiu", Responsavel: "Ana"}
}

func pedirReembolso(t *testing.T, atual *Pedido, novo Reembolso, visto domain.Dinheiro) {
	t.Helper()
	if erro := atual.PedirReembolso(novo, visto, agora); erro != nil {
		t.Fatal(erro)
	}
}

func confirmar(t *testing.T, atual *Pedido, estoques Prateleira, id string, pagamento Pagamento) {
	t.Helper()
	if erro := atual.ConfirmarReembolso(id, pagamento, estoques, agora); erro != nil {
		t.Fatal(erro)
	}
}

func TestReembolsoNuncaPassaDoPago(t *testing.T) {
	atual, estoques := pago(t)
	for _, caso := range []struct {
		valor, visto domain.Dinheiro
		aceita       bool
	}{{79_61, 79_60, false}, {0, 79_60, false}, {-1, 79_60, false}, {10_00, 79_61, false}, {30_00, 79_60, true}, {49_61, 49_60, false}, {49_60, 79_60, false}, {49_60, 49_60, true}, {1, 0, false}} {
		numero := caso.valor.Decimal() + "-" + caso.visto.Decimal()
		if erro := atual.PedirReembolso(devolucao(numero, "1", caso.valor), caso.visto, agora); (erro == nil) != caso.aceita {
			t.Errorf("%+v: %v", caso, erro)
		}
	}
	if andando := atual.ReembolsosAndando(); len(andando) != 2 || atual.livre() != 0 {
		t.Fatalf("%+v", andando)
	}
	// Uma recusa devolve o valor à conta. Uma confirmação repetida ou fora de ordem não conta de novo.
	feito, recusado := atual.Dados().Reembolsos[0], atual.Dados().Reembolsos[1]
	atual.RecusarReembolso(recusado.ID, "Sem saldo")
	resposta := tentativa("1", Pix, Aprovado)
	resposta.Devolvido = 30_00
	for range 2 {
		confirmar(t, atual, estoques, feito.ID, resposta)
	}
	atual.RecusarReembolso(feito.ID, "atrasada")
	receber(t, atual, estoques, tentativa("1", Pix, Aprovado))
	pagamento := atual.Dados().Pagamentos[0]
	if atual.Restante(pagamento) != 49_60 || pagamento.Devolvido != 30_00 || atual.Dados().Situacao != Pago || atual.ADevolver() != 0 || atual.Dados().Reembolsos[0].Situacao != ReembolsoFeito {
		t.Errorf("%+v", atual.Dados())
	}
}

func TestReembolsoRepetido(t *testing.T) {
	atual, _ := pago(t)
	pedirReembolso(t, atual, devolucao("a", "1", 10_00), 79_60)
	pedirReembolso(t, atual, devolucao("a", "1", 10_00), 79_60)
	if atual.PedirReembolso(devolucao("a", "1", 20_00), 69_60, agora) == nil || len(atual.Dados().Reembolsos) != 1 {
		t.Error("a mesma chave não serve para outro valor")
	}
}

func TestReembolsoInvalido(t *testing.T) {
	atual, _ := pago(t)
	for nome, estragar := range map[string]func(*Reembolso){
		"sem motivo":            func(r *Reembolso) { r.Motivo = "  " },
		"motivo enorme":         func(r *Reembolso) { r.Motivo = strings.Repeat("é", 201) },
		"sem responsável":       func(r *Reembolso) { r.Responsavel = "" },
		"outro pagamento":       func(r *Reembolso) { r.Pagamento = "2" },
		"chave curta":           func(r *Reembolso) { r.ID = "a" },
		"peças com valor menor": func(r *Reembolso) { r.VoltamPecas = true },
	} {
		novo := devolucao("a", "1", 10_00)
		estragar(&novo)
		if atual.PedirReembolso(novo, 79_60, agora) == nil {
			t.Error("aceitou", nome)
		}
	}
}

func TestReembolsoTotal(t *testing.T) {
	for _, voltam := range []bool{true, false} {
		atual, estoques := pago(t)
		novo := devolucao("a", "1", 79_60)
		novo.VoltamPecas = voltam
		pedirReembolso(t, atual, novo, 79_60)
		// Enquanto o dinheiro está saindo, o pacote não pode sair também.
		if atual.Separar("Bia", agora) == nil || atual.ProximoPasso() != "" || atual.Dados().Situacao != Pago {
			t.Error("deixou separar")
		}
		confirmar(t, atual, estoques, novo.ID, tentativa("1", Pix, PagamentoDevolvido))
		dados, ultima := atual.Dados(), atual.Dados().Historico[2]
		if dados.Situacao != Reembolsado || ultima.Responsavel != "Ana" || ultima.Observacao != "Desistiu" || dados.Pagamentos[0].Situacao != PagamentoDevolvido || atual.livre() != 0 {
			t.Errorf("%+v", dados)
		}
		esperado := map[bool]int{true: 2, false: 0}[voltam]
		if saldo := estoques.achar("B").Dados().Saldo; saldo != esperado {
			t.Errorf("voltam %v: saldo %d", voltam, saldo)
		}
	}
}

func TestAvisoChegaAntesDaResposta(t *testing.T) {
	atual, estoques := pago(t)
	novo := devolucao("a", "1", 79_60)
	novo.VoltamPecas = true
	pedirReembolso(t, atual, novo, 79_60)
	receber(t, atual, estoques, tentativa("1", Pix, PagamentoDevolvido))
	antes := CarregarPedido(atual.Dados())
	confirmar(t, atual, estoques, novo.ID, tentativa("1", Pix, PagamentoDevolvido))
	if atual.Dados().Situacao != Reembolsado || atual.Dados().Historico[2].Responsavel != "Ana" || estoques.achar("B").Dados().Saldo != 2 {
		t.Errorf("%+v", atual.Dados())
	}
	if avisos := tipos(atual.EmailsDesde(antes)); avisos != "" {
		t.Errorf("segundo e-mail: %q", avisos)
	}
}

func TestReembolsoDoQueSobrou(t *testing.T) {
	atual, estoques := pago(t)
	receber(t, atual, estoques, tentativa("2", Cartao, Aprovado))
	pedirReembolso(t, atual, devolucao("a", "2", 79_60), 79_60)
	antes := CarregarPedido(atual.Dados())
	confirmar(t, atual, estoques, devolucao("a", "2", 0).ID, tentativa("2", Cartao, PagamentoDevolvido))
	if atual.Dados().Situacao != Pago || atual.ADevolver() != 0 || atual.ProximoPasso() != "separar" {
		t.Errorf("%s %s", atual.Dados().Situacao, atual.ADevolver())
	}
	if avisos := tipos(atual.EmailsDesde(antes)); avisos != "reembolso:chave-da-devolucao-a" {
		t.Error(avisos)
	}
	// O dinheiro caiu num pedido já encerrado: devolver avisa de novo.
	pedirReembolso(t, atual, devolucao("b", "1", 79_60), 79_60)
	confirmar(t, atual, estoques, devolucao("b", "1", 0).ID, tentativa("1", Pix, PagamentoDevolvido))
	receber(t, atual, estoques, tentativa("3", Boleto, Aprovado))
	if atual.Dados().Situacao != Reembolsado || atual.ADevolver() != 79_60 {
		t.Fatalf("%s %s", atual.Dados().Situacao, atual.ADevolver())
	}
	pedirReembolso(t, atual, devolucao("c", "3", 79_60), 79_60)
	if atual.Esquecer() {
		t.Error("ainda falta avisar a cliente")
	}
	antes = CarregarPedido(atual.Dados())
	confirmar(t, atual, estoques, devolucao("c", "3", 0).ID, tentativa("3", Boleto, PagamentoDevolvido))
	aviso := atual.EmailsDesde(antes)
	if tipos(aviso) != "reembolso:chave-da-devolucao-c" {
		t.Fatal(tipos(aviso))
	}
	if mensagem, vale := atual.Escrever(aviso[0], ""); !vale || !strings.Contains(mensagem.Titulo, "79,60") || strings.Contains(strings.Join(mensagem.Paragrafos, ""), "Desistiu") {
		t.Errorf("%+v", mensagem)
	}
}

func TestEtiquetaRastreioENota(t *testing.T) {
	atual, _ := pago(t)
	if atual.GuardarEtiqueta("e1", "BR1") == nil {
		t.Error("etiqueta antes de separar")
	}
	if erro := atual.Separar("Ana", agora); erro != nil {
		t.Fatal(erro)
	}
	if atual.GuardarEtiqueta("e1", " br1 ") != nil || atual.GuardarEtiqueta("e1", "BR1") != nil || atual.GuardarEtiqueta("e2", "BR2") == nil || atual.Dados().Entrega.Rastreio != "BR1" {
		t.Errorf("%+v", atual.Dados().Entrega)
	}
	if atual.CorrigirRastreio("BR2") == nil {
		t.Error("ainda não foi enviado")
	}
	if erro := atual.Enviar("BR1", "Ana", agora); erro != nil {
		t.Fatal(erro)
	}
	antes := CarregarPedido(atual.Dados())
	if atual.CorrigirRastreio("") == nil || atual.CorrigirRastreio("BR2") != nil {
		t.Error("correção")
	}
	aviso := atual.EmailsDesde(antes)
	if tipos(aviso) != "rastreio:BR2" {
		t.Fatal(tipos(aviso))
	}
	if _, vale := atual.Escrever(aviso[0], ""); !vale {
		t.Error("o aviso vale")
	}
	if erro := atual.CorrigirRastreio("BR3"); erro != nil {
		t.Fatal(erro)
	}
	if _, vale := atual.Escrever(aviso[0], ""); vale {
		t.Error("o código do aviso já não é o certo")
	}

	if atual.AnotarNota(" 12  3 ") != nil || atual.AnotarNota(strings.Repeat("1", 61)) == nil || atual.Dados().Nota.Numero != "12 3" {
		t.Errorf("%+v", atual.Dados().Nota)
	}
	if novoPedido(t).AnotarNota("1") == nil || novoPedido(t).GuardarArquivoDaNota("a.pdf") == nil {
		t.Error("pedido sem pagamento não tem nota")
	}
}
