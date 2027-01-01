package pedido

import "slices"

// Terminadas são as situações em que não falta mais nada a fazer.
var Terminadas = []Situacao{Entregue, Cancelado, Reembolsado}

// Esquecer apaga os dados de quem excluiu a conta. A lei manda guardar os da venda, com nome,
// CPF e endereço. De uma compra que nunca foi paga, não fica nada.
// Devolve falso enquanto a loja ainda precisa falar com ela.
func (pedido *Pedido) Esquecer() bool {
	if !slices.Contains(Terminadas, pedido.dados.Situacao) || pedido.ADevolver() > 0 || pedido.Devolvendo() {
		return false
	}
	pedido.dados.Comprador.Email, pedido.dados.Comprador.Telefone = "", ""
	houveVenda := slices.ContainsFunc(pedido.dados.Pagamentos, func(pagamento Pagamento) bool {
		return pagamento.Situacao == Aprovado || pagamento.Situacao == PagamentoDevolvido
	})
	if !houveVenda {
		pedido.dados.Comprador, pedido.dados.Destino = Comprador{}, Endereco{}
	}
	return true
}

// Apagado quer dizer que não há mais como falar com ela.
func (pedido *Pedido) Apagado() bool { return pedido.dados.Comprador.Email == "" }
