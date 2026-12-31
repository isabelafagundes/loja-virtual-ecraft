package pedido

import (
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"ecraft/backend/domain"
	"ecraft/backend/domain/estoque"
)

var agora = time.Date(2026, 12, 27, 12, 0, 0, 0, time.UTC)

func dadosDeTeste() Dados {
	return Dados{
		Codigo: strings.Repeat("c", 26), Chave: strings.Repeat("k", 36), ParcelasMaximas: 3,
		Comprador: Comprador{Nome: "  Maria  Aparecida Exemplo ", Email: "maria@exemplo.com", CPF: "123.456.789-09", Telefone: "(11) 90000-0000"},
		Destino:   Endereco{CEP: "01001-000", Rua: "Praça da Sé", Numero: "10", Bairro: "Sé", Cidade: "São Paulo", Estado: "sp"},
		Entrega:   Entrega{Servico: "economica", Nome: "Entrega econômica", Valor: 14_90, DiasMinimos: 5, DiasMaximos: 7},
		Itens:     []Item{{SKU: "B", Nome: "Stencil", Opcao: "20 cm", Preco: 24_90, Quantidade: 2}, {SKU: "a", Nome: "Caneta", Preco: 14_90, Quantidade: 1}},
	}
}

func novoPedido(t *testing.T) *Pedido {
	t.Helper()
	novo, erro := CriarPedido(dadosDeTeste(), agora, 30*time.Minute)
	if erro != nil {
		t.Fatal(erro)
	}
	novo.Numerar(1001)
	return novo
}

func prateleira(t *testing.T, saldos map[string]int) Prateleira {
	t.Helper()
	var todos Prateleira
	for sku, saldo := range saldos {
		todos = append(todos, estoque.CarregarEstoque(estoque.Dados{SKU: sku, Saldo: saldo}))
	}
	return todos
}

func TestCriarPedido(t *testing.T) {
	novo := novoPedido(t)
	dados := novo.Dados()
	if novo.Produtos() != 64_70 || novo.Total() != 79_60 {
		t.Errorf("produtos %s, total %s", novo.Produtos(), novo.Total())
	}
	if dados.Situacao != AguardandoPagamento || !dados.VenceEm.Equal(agora.Add(30*time.Minute)) || len(dados.Historico) != 1 {
		t.Errorf("%+v", dados)
	}
	if dados.Comprador.Nome != "Maria Aparecida Exemplo" || dados.Comprador.CPF != "12345678909" || dados.Comprador.Telefone != "11900000000" || dados.Destino.CEP != "01001000" || dados.Destino.Estado != "SP" {
		t.Errorf("dados não foram arrumados: %+v %+v", dados.Comprador, dados.Destino)
	}
	if !slices.Equal(novo.SKUs(), []string{"a", "b"}) {
		t.Errorf("%v", novo.SKUs())
	}
	dados.Itens[0].Preco = 1
	if novo.Produtos() != 64_70 {
		t.Error("mudar a cópia mudou o pedido")
	}
	novo.Numerar(5)
	if novo.Dados().Numero != 1001 {
		t.Error("o número não pode mudar")
	}
}

func TestCriarPedidoRecusa(t *testing.T) {
	for nome, estragar := range map[string]func(*Dados){
		"sem itens":              func(d *Dados) { d.Itens = nil },
		"quantidade zero":        func(d *Dados) { d.Itens[0].Quantidade = 0 },
		"preço zero":             func(d *Dados) { d.Itens[0].Preco = 0 },
		"código curto":           func(d *Dados) { d.Codigo = "123" },
		"sem chave":              func(d *Dados) { d.Chave = "" },
		"chave enorme":           func(d *Dados) { d.Chave = strings.Repeat("k", 65) },
		"sem entrega":            func(d *Dados) { d.Entrega.Servico = "" },
		"entrega negativa":       func(d *Dados) { d.Entrega.Valor = -1 },
		"sem regra das parcelas": func(d *Dados) { d.ParcelasMaximas = 0 },
	} {
		dados := dadosDeTeste()
		estragar(&dados)
		if _, erro := CriarPedido(dados, agora, time.Hour); !errors.As(erro, new(PedidoInvalido)) {
			t.Errorf("%s: %v", nome, erro)
		}
	}
}

func TestCamposErrados(t *testing.T) {
	for _, caso := range []struct {
		campo    string
		estragar func(*Dados)
	}{
		{"nome", func(d *Dados) { d.Comprador.Nome = "Maria" }},
		{"nome", func(d *Dados) { d.Comprador.Nome = "Maria " + strings.Repeat("a", 120) }},
		{"email", func(d *Dados) { d.Comprador.Email = "maria@exemplo" }},
		{"email", func(d *Dados) { d.Comprador.Email = "maria@exemplo.com\r\nBcc: x@y.com" }},
		{"email", func(d *Dados) { d.Comprador.Email = "a@b.com,c@d.com" }},
		{"cpf", func(d *Dados) { d.Comprador.CPF = "123.456.789-00" }},
		{"cpf", func(d *Dados) { d.Comprador.CPF = "111.111.111-11" }},
		{"cpf", func(d *Dados) { d.Comprador.CPF = "" }},
		{"telefone", func(d *Dados) { d.Comprador.Telefone = "90000-0000" }},
		{"telefone", func(d *Dados) { d.Comprador.Telefone = "(11) 80000-0000" }},
		{"cep", func(d *Dados) { d.Destino.CEP = "123" }},
		{"rua", func(d *Dados) { d.Destino.Rua = "  " }},
		{"numero", func(d *Dados) { d.Destino.Numero = "" }},
		{"complemento", func(d *Dados) { d.Destino.Complemento = strings.Repeat("a", 81) }},
		{"bairro", func(d *Dados) { d.Destino.Bairro = "" }},
		{"cidade", func(d *Dados) { d.Destino.Cidade = "" }},
		{"estado", func(d *Dados) { d.Destino.Estado = "XX" }},
	} {
		dados := dadosDeTeste()
		caso.estragar(&dados)
		_, erro := CriarPedido(dados, agora, time.Hour)
		var errado domain.DadoErrado
		if !errors.As(erro, &errado) || errado.Campo() != caso.campo {
			t.Errorf("%s: %v", caso.campo, erro)
		}
	}
	for _, telefone := range []string{"1133334444", "11 93333-4444"} {
		dados := dadosDeTeste()
		dados.Comprador.Telefone = telefone
		if _, erro := CriarPedido(dados, agora, time.Hour); erro != nil {
			t.Errorf("%s: %v", telefone, erro)
		}
	}
}

func TestTransicoes(t *testing.T) {
	todas := []Situacao{AguardandoPagamento, Pago, EmSeparacao, Enviado, Entregue, Cancelado, Reembolsado}
	permitidas := map[Situacao]string{
		AguardandoPagamento: "pago cancelado", Pago: "em-separacao reembolsado", EmSeparacao: "enviado reembolsado",
		Enviado: "entregue reembolsado", Entregue: "reembolsado", Cancelado: "pago", Reembolsado: "",
	}
	for _, de := range todas {
		for _, para := range todas {
			pedido := CarregarPedido(Dados{Situacao: de})
			erro := pedido.mudar(para, Loja, "", agora)
			if esperado := slices.Contains(strings.Fields(permitidas[de]), string(para)); (erro == nil) != esperado {
				t.Errorf("de %s para %s: %v", de, para, erro)
			}
			if erro != nil && (pedido.Dados().Situacao != de || len(pedido.Dados().Historico) != 0) {
				t.Errorf("de %s para %s: a recusa mudou o pedido", de, para)
			}
		}
	}
}

func TestReservarECancelar(t *testing.T) {
	novo, guardados := novoPedido(t), prateleira(t, map[string]int{"A": 1, "b": 5})
	if erro := novo.Reservar(guardados); erro != nil {
		t.Fatal(erro)
	}
	if guardados.achar("a").Disponivel() != 0 || guardados.achar("B").Disponivel() != 3 {
		t.Error("as peças não foram reservadas")
	}
	if erro := novo.Cancelar(guardados, "Prazo vencido", Loja, agora); erro != nil {
		t.Fatal(erro)
	}
	if guardados.achar("a").Disponivel() != 1 || guardados.achar("b").Disponivel() != 5 || novo.Dados().Historico[1].Observacao != "Prazo vencido" {
		t.Error("as peças não voltaram")
	}
	for esperado, saldos := range map[string]map[string]int{
		"Stencil, 20 cm acabou de esgotar.": {"A": 1}, "Agora só temos 1 de Stencil, 20 cm.": {"A": 1, "B": 1}, "Caneta acabou de esgotar.": {"A": 0, "B": 9},
	} {
		if erro := novoPedido(t).Reservar(prateleira(t, saldos)); !errors.As(erro, new(SemEstoque)) || erro.Error() != esperado {
			t.Errorf("esperava %q, veio %v", esperado, erro)
		}
	}
}

func TestVencidoEEnvio(t *testing.T) {
	novo := novoPedido(t)
	if novo.Vencido(agora.Add(30*time.Minute-1)) || !novo.Vencido(agora.Add(30*time.Minute)) {
		t.Error("o prazo acaba exatamente em 30 minutos")
	}
	pago := CarregarPedido(Dados{Situacao: Pago, VenceEm: agora})
	if pago.Vencido(agora.AddDate(1, 0, 0)) {
		t.Error("pedido pago não vence")
	}
	if erro := pago.Separar("Ana", agora); erro != nil {
		t.Fatal(erro)
	}
	if erro := pago.Enviar(" ", "Ana", agora); erro == nil || pago.Dados().Situacao != EmSeparacao {
		t.Error("o envio precisa do rastreio")
	}
	if erro := pago.Enviar(" AB1BR ", "Ana", agora); erro != nil || pago.Dados().Entrega.Rastreio != "AB1BR" {
		t.Errorf("%v %+v", erro, pago.Dados().Entrega)
	}
	if erro := pago.Entregar("Ana", agora); erro != nil {
		t.Fatal(erro)
	}
}
