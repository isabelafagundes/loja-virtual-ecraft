// Package estoque controla o saldo de cada variação e o que está reservado.
package estoque

import (
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"ecraft/backend/domain"
)

type (
	EstoqueInsuficiente  struct{ domain.FalhaDominio }
	EstoqueInvalido      struct{ domain.FalhaDominio }
	EstoqueNaoEncontrado struct{ domain.FalhaDominio }
	ReservaNaoEncontrada struct{ domain.FalhaDominio }
	// EstoqueMudou avisa que houve venda ou ajuste enquanto a pessoa contava.
	EstoqueMudou struct{ domain.FalhaDominio }
)

func NovoEstoqueNaoEncontrado() EstoqueNaoEncontrado {
	return EstoqueNaoEncontrado{domain.NovaFalhaDominio(domain.NaoEncontrado, "ESTOQUE_NAO_ENCONTRADO", "Não achamos o estoque dessa opção.")}
}

func insuficiente(disponivel int) error {
	mensagem := "Esta opção acabou de esgotar."
	if disponivel > 0 {
		mensagem = fmt.Sprintf("Só temos mais %d em estoque.", disponivel)
	}
	return EstoqueInsuficiente{domain.NovaFalhaDominio(domain.Conflito, "ESTOQUE_INSUFICIENTE", mensagem)}
}

func invalido(mensagem string) error {
	return EstoqueInvalido{domain.NovaFalhaDominio(domain.DadoInvalido, "ESTOQUE_INVALIDO", mensagem)}
}

// Pega um número digitado errado.
const saldoMaximo = 1_000_000

type Dados struct {
	SKU string `json:"sku"`
	// Saldo é o que existe na prateleira, incluindo o que está reservado.
	Saldo    int       `json:"saldo"`
	Reservas []Reserva `json:"reservas"`
	// Movimentacoes traz só as novas: o histórico antigo não é carregado para vender.
	Movimentacoes []Movimentacao `json:"movimentacoes"`
}

type Reserva struct {
	domain.Entidade `json:"-"`
	Pedido          string    `json:"pedido"`
	Quantidade      int       `json:"quantidade"`
	VenceEm         time.Time `json:"venceEm"`
}

type Movimentacao struct {
	domain.ObjetoDeValor `json:"-"`
	Em                   time.Time `json:"em"`
	SaldoAnterior        int       `json:"saldoAnterior"`
	SaldoNovo            int       `json:"saldoNovo"`
	Motivo               string    `json:"motivo"`
	Responsavel          string    `json:"responsavel"`
}

type Estoque struct {
	domain.Agregado
	dados Dados
}

func CriarEstoque(sku string) (*Estoque, error) {
	if sku = strings.TrimSpace(sku); sku == "" {
		return nil, invalido("O estoque precisa do código da opção (SKU).")
	}
	return &Estoque{dados: Dados{SKU: sku}}, nil
}

func CarregarEstoque(dados Dados) *Estoque { return &Estoque{dados: copiar(dados)} }

func (estoque *Estoque) Dados() Dados { return copiar(estoque.dados) }

func copiar(dados Dados) Dados {
	dados.Reservas = slices.Clone(dados.Reservas)
	dados.Movimentacoes = slices.Clone(dados.Movimentacoes)
	return dados
}

func (estoque *Estoque) reservado() int {
	total := 0
	for _, reserva := range estoque.dados.Reservas {
		total += reserva.Quantidade
	}
	return total
}

// Disponivel conta como ocupada até a reserva vencida: ela só volta quando o
// pedido é cancelado, para um pagamento em cima da hora não ficar sem a peça.
func (estoque *Estoque) Disponivel() int { return estoque.dados.Saldo - estoque.reservado() }

// Reservar o mesmo pedido outra vez não tem efeito.
func (estoque *Estoque) Reservar(pedido string, quantidade int, venceEm time.Time) error {
	if pedido == "" || quantidade < 1 {
		return invalido("A reserva precisa de um pedido e de pelo menos uma unidade.")
	}
	if estoque.posicaoDaReserva(pedido) >= 0 {
		return nil
	}
	if disponivel := estoque.Disponivel(); quantidade > disponivel {
		return insuficiente(disponivel)
	}
	estoque.dados.Reservas = append(estoque.dados.Reservas, Reserva{Pedido: pedido, Quantidade: quantidade, VenceEm: venceEm.UTC()})
	return nil
}

// Prorrogar muda o vencimento, por exemplo quando a cliente gera um boleto.
func (estoque *Estoque) Prorrogar(pedido string, venceEm time.Time) error {
	posicao := estoque.posicaoDaReserva(pedido)
	if posicao < 0 {
		return reservaNaoEncontrada()
	}
	estoque.dados.Reservas[posicao].VenceEm = venceEm.UTC()
	return nil
}

// Liberar devolve a peça à loja. Liberar duas vezes não tem efeito.
func (estoque *Estoque) Liberar(pedido string) {
	if posicao := estoque.posicaoDaReserva(pedido); posicao >= 0 {
		estoque.dados.Reservas = slices.Delete(estoque.dados.Reservas, posicao, posicao+1)
	}
}

// Vender troca a reserva pela saída da peça.
func (estoque *Estoque) Vender(pedido string, agora time.Time) error {
	posicao := estoque.posicaoDaReserva(pedido)
	if posicao < 0 {
		return reservaNaoEncontrada()
	}
	quantidade := estoque.dados.Reservas[posicao].Quantidade
	estoque.Liberar(pedido)
	estoque.movimentar(estoque.dados.Saldo-quantidade, "Venda do pedido "+pedido, "loja", agora)
	return nil
}

// Devolver põe de volta na prateleira as peças de uma venda desfeita.
func (estoque *Estoque) Devolver(pedido string, quantidade int, responsavel string, agora time.Time) error {
	if pedido == "" || responsavel == "" || quantidade < 1 {
		return invalido("A devolução precisa do pedido, de quem fez e da quantidade.")
	}
	estoque.movimentar(estoque.dados.Saldo+quantidade, "Volta do pedido "+pedido, responsavel, agora)
	return nil
}

// Ajustar troca o saldo contado na prateleira, que nunca fica menor que o reservado.
func (estoque *Estoque) Ajustar(saldo int, motivo, responsavel string, agora time.Time) error {
	motivo, responsavel = strings.TrimSpace(motivo), strings.TrimSpace(responsavel)
	switch reservado := estoque.reservado(); {
	case motivo == "" || responsavel == "":
		return invalido("Diga o motivo do ajuste e quem está fazendo.")
	case utf8.RuneCountInString(motivo) > 255 || utf8.RuneCountInString(responsavel) > 120:
		return invalido("O motivo pode ter até 255 letras.")
	case saldo < 0:
		return invalido("O estoque não pode ser negativo.")
	case saldo > saldoMaximo:
		return invalido("Confira a quantidade: ela está grande demais.")
	case saldo < reservado:
		return invalido(fmt.Sprintf("Há %d em pedidos esperando pagamento. O estoque não pode ficar abaixo disso.", reservado))
	case saldo != estoque.dados.Saldo:
		estoque.movimentar(saldo, motivo, responsavel, agora)
	}
	return nil
}

// Recontar é o Ajustar de quem olhou o saldo antes na tela. Se ele mudou desde então,
// gravar a contagem desfaria uma venda.
func (estoque *Estoque) Recontar(visto, saldo int, motivo, responsavel string, agora time.Time) error {
	if atual := estoque.dados.Saldo; atual != visto {
		return EstoqueMudou{domain.NovaFalhaDominio(domain.Conflito, "ESTOQUE_MUDOU", fmt.Sprintf("O estoque mudou enquanto você ajustava: agora são %d. Confira a contagem e salve de novo.", atual))}
	}
	return estoque.Ajustar(saldo, motivo, responsavel, agora)
}

func (estoque *Estoque) movimentar(saldo int, motivo, responsavel string, agora time.Time) {
	estoque.dados.Movimentacoes = append(estoque.dados.Movimentacoes, Movimentacao{
		Em: agora.UTC(), SaldoAnterior: estoque.dados.Saldo, SaldoNovo: saldo, Motivo: motivo, Responsavel: responsavel,
	})
	estoque.dados.Saldo = saldo
}

func (estoque *Estoque) posicaoDaReserva(pedido string) int {
	return slices.IndexFunc(estoque.dados.Reservas, func(reserva Reserva) bool { return reserva.Pedido == pedido })
}

func reservaNaoEncontrada() error {
	return ReservaNaoEncontrada{domain.NovaFalhaDominio(domain.NaoEncontrado, "RESERVA_NAO_ENCONTRADA", "Este pedido não tem mais peças reservadas.")}
}
