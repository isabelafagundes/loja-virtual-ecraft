package pedido

import "testing"

func TestEsquecer(t *testing.T) {
	montar := func(situacao Situacao, pagamentos ...Pagamento) *Pedido {
		return CarregarPedido(Dados{
			Situacao: situacao, Comprador: Comprador{Nome: "Maria Exemplo", Email: "maria@exemplo.com", CPF: "12345678909", Telefone: "11900000000"},
			Destino: Endereco{Rua: "Praça da Sé"}, Itens: []Item{{SKU: "A", Nome: "A", Preco: 10_00, Quantidade: 1}}, Pagamentos: pagamentos,
		})
	}
	pagou := Pagamento{ID: "1", Situacao: Aprovado, Valor: 10_00}
	for _, espera := range []*Pedido{montar(AguardandoPagamento), montar(Pago, pagou), montar(EmSeparacao, pagou), montar(Enviado, pagou), montar(Cancelado, pagou), montar(Entregue, pagou, Pagamento{ID: "2", Situacao: Aprovado, Valor: 10_00})} {
		if espera.Esquecer() || espera.Apagado() {
			t.Errorf("a loja ainda precisa dela: %+v", espera.Dados())
		}
	}
	for _, venda := range []*Pedido{montar(Entregue, pagou), montar(Reembolsado, Pagamento{ID: "1", Situacao: PagamentoDevolvido, Valor: 10_00})} {
		quem := venda
		if !quem.Esquecer() || !quem.Apagado() {
			t.Error("não esqueceu")
		}
		if dados := quem.Dados(); dados.Comprador != (Comprador{Nome: "Maria Exemplo", CPF: "12345678909"}) || dados.Destino.Rua == "" {
			t.Errorf("a lei pede os dados da venda: %+v", dados)
		}
		if _, manda := quem.Escrever(AvisoDeEmail{Tipo: EmailEntregue}, ""); manda {
			t.Error("ainda manda e-mail")
		}
	}
	nunca := montar(Cancelado, Pagamento{ID: "1", Situacao: Recusado, Valor: 10_00})
	if !nunca.Esquecer() || nunca.Dados().Comprador != (Comprador{}) || nunca.Dados().Destino != (Endereco{}) {
		t.Errorf("sobrou dado: %+v", nunca.Dados())
	}
	// O boleto pago depois disso não reabre um pedido sem endereço: o dinheiro volta.
	if erro := nunca.ReceberPagamento(Pagamento{ID: "2", Forma: Boleto, Situacao: Aprovado, Valor: 10_00}, nil, Prazos{}, agora); erro != nil || nunca.Dados().Situacao != Cancelado || nunca.ADevolver() != 10_00 {
		t.Errorf("%v %+v", erro, nunca.Dados())
	}
}
