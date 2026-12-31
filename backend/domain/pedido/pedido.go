// Package pedido acompanha a compra, do fechamento à entrega.
package pedido

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"ecraft/backend/domain"
	"ecraft/backend/domain/estoque"
	"ecraft/backend/domain/produto"
)

type Situacao string

const (
	AguardandoPagamento Situacao = "aguardando-pagamento"
	Pago                Situacao = "pago"
	EmSeparacao         Situacao = "em-separacao"
	Enviado             Situacao = "enviado"
	Entregue            Situacao = "entregue"
	Cancelado           Situacao = "cancelado"
	Reembolsado         Situacao = "reembolsado"
)

// Vendidas são as situações em que a peça saiu mesmo da loja.
var Vendidas = []Situacao{Pago, EmSeparacao, Enviado, Entregue}

// De cancelado para pago só acontece quando o dinheiro chega depois do prazo e ainda há a peça.
var transicoes = map[Situacao][]Situacao{
	AguardandoPagamento: {Pago, Cancelado},
	Pago:                {EmSeparacao, Reembolsado},
	EmSeparacao:         {Enviado, Reembolsado},
	Enviado:             {Entregue, Reembolsado},
	Entregue:            {Reembolsado},
	Cancelado:           {Pago},
}

// Loja é a responsável pelo que acontece sozinho.
const Loja = "loja"

type (
	PedidoInvalido      struct{ domain.FalhaDominio }
	PedidoNaoEncontrado struct{ domain.FalhaDominio }
	MudancaProibida     struct{ domain.FalhaDominio }
	// SemEstoque diz qual produto acabou enquanto a cliente fechava a compra.
	SemEstoque struct{ domain.FalhaDominio }
)

func NovoPedidoNaoEncontrado() PedidoNaoEncontrado {
	return PedidoNaoEncontrado{domain.NovaFalhaDominio(domain.NaoEncontrado, "PEDIDO_NAO_ENCONTRADO", "Não achamos esse pedido. Confira o link que mandamos por e-mail.")}
}

func invalido(mensagem string) error {
	return PedidoInvalido{domain.NovaFalhaDominio(domain.DadoInvalido, "PEDIDO_INVALIDO", mensagem)}
}

// Item guarda o nome e o preço do momento da compra: mudar o catálogo não muda o pedido.
type Item struct {
	domain.Entidade `json:"-"`
	ProdutoID       string
	SKU             string
	Endereco        string
	Nome            string
	RotuloOpcao     string
	Opcao           string
	Foto            produto.Foto
	Preco           domain.Dinheiro
	Quantidade      int
}

func (item Item) Total() domain.Dinheiro { return item.Preco.Vezes(item.Quantidade) }

type Entrega struct {
	domain.ObjetoDeValor `json:"-"`
	Servico              string
	Nome                 string
	Valor                domain.Dinheiro
	// Os dias já contam a postagem.
	DiasMinimos int
	DiasMaximos int
	Rastreio    string
}

type Mudanca struct {
	domain.ObjetoDeValor `json:"-"`
	Situacao             Situacao
	Em                   time.Time
	Responsavel          string
	Observacao           string
}

type Dados struct {
	// Numero é curto e vem do banco. É ele que a família usa.
	Numero int
	// Codigo é longo e aleatório: quem tem o link vê o pedido.
	Codigo string
	// Chave vem do navegador e é a mesma se a cliente apertar o botão duas vezes.
	Chave           string
	Situacao        Situacao
	CriadoEm        time.Time
	VenceEm         time.Time
	Comprador       Comprador
	Destino         Endereco
	Entrega         Entrega
	Itens           []Item
	ParcelasMaximas int
	Historico       []Mudanca
	Pagamentos      []Pagamento
	// Esquecer quer dizer que ela excluiu a conta.
	Esquecer bool
}

type Pedido struct {
	domain.Agregado
	dados Dados
}

const (
	letrasMinimasNoCodigo = 24
	letrasMinimasNaChave  = 16
	letrasMaximasNaChave  = 64
)

// CriarPedido recebe os itens já com o preço do catálogo. O número só existe depois de gravar.
func CriarPedido(dados Dados, agora time.Time, reserva time.Duration) (*Pedido, error) {
	var erro error
	if dados.Comprador, erro = CriarComprador(dados.Comprador); erro != nil {
		return nil, erro
	}
	if dados.Destino, erro = CriarEndereco(dados.Destino); erro != nil {
		return nil, erro
	}
	switch {
	case len(dados.Codigo) < letrasMinimasNoCodigo:
		return nil, invalido("O pedido precisa de um código de acompanhamento longo.")
	case len(dados.Chave) < letrasMinimasNaChave || len(dados.Chave) > letrasMaximasNaChave:
		return nil, invalido("Não entendemos o envio. Volte ao carrinho e tente de novo.")
	case len(dados.Itens) == 0:
		return nil, invalido("Seu carrinho está vazio.")
	case dados.Entrega.Servico == "" || dados.Entrega.Valor < 0:
		return nil, invalido("Escolha como quer receber.")
	case dados.ParcelasMaximas < 1 || reserva <= 0:
		return nil, invalido("Faltam as regras de pagamento do pedido.")
	}
	for _, item := range dados.Itens {
		if item.SKU == "" || item.Nome == "" || item.Quantidade < 1 || item.Preco <= 0 {
			return nil, invalido("Há um item errado no pedido.")
		}
	}
	dados.Numero, dados.Situacao, dados.CriadoEm, dados.VenceEm = 0, AguardandoPagamento, agora.UTC(), agora.UTC().Add(reserva)
	dados.Entrega.Rastreio, dados.Pagamentos = "", nil
	dados.Historico = []Mudanca{{Situacao: AguardandoPagamento, Em: agora.UTC(), Responsavel: Loja}}
	return CarregarPedido(dados), nil
}

func CarregarPedido(dados Dados) *Pedido { return &Pedido{dados: copiar(dados)} }

func (pedido *Pedido) Dados() Dados { return copiar(pedido.dados) }

func copiar(dados Dados) Dados {
	dados.Itens, dados.Historico, dados.Pagamentos = slices.Clone(dados.Itens), slices.Clone(dados.Historico), slices.Clone(dados.Pagamentos)
	return dados
}

func (pedido *Pedido) Produtos() domain.Dinheiro {
	soma := domain.Dinheiro(0)
	for _, item := range pedido.dados.Itens {
		soma += item.Total()
	}
	return soma
}

func (pedido *Pedido) Total() domain.Dinheiro { return pedido.Produtos() + pedido.dados.Entrega.Valor }

// SKUs vem em ordem, para dois pedidos nunca travarem o estoque um do outro.
func (pedido *Pedido) SKUs() []string {
	var skus []string
	for _, item := range pedido.dados.Itens {
		skus = append(skus, strings.ToLower(item.SKU))
	}
	slices.Sort(skus)
	return slices.Compact(skus)
}

// Numerar é chamado uma vez só, quando o banco dá o número.
func (pedido *Pedido) Numerar(numero int) {
	if pedido.dados.Numero == 0 {
		pedido.dados.Numero = numero
	}
}

// Prateleira são os estoques dos itens do pedido, travados enquanto ele muda.
type Prateleira []*estoque.Estoque

func (prateleira Prateleira) achar(sku string) *estoque.Estoque {
	for _, item := range prateleira {
		if strings.EqualFold(item.Dados().SKU, sku) {
			return item
		}
	}
	return nil
}

func (pedido *Pedido) reserva() string { return strconv.Itoa(pedido.dados.Numero) }

// Reservar separa todas as peças. Se uma faltar, quem chamou não pode gravar nada.
func (pedido *Pedido) Reservar(prateleira Prateleira) error {
	for _, item := range pedido.dados.Itens {
		nome := item.Nome
		if item.Opcao != "" {
			nome += ", " + item.Opcao
		}
		guardado := prateleira.achar(item.SKU)
		if guardado == nil || guardado.Disponivel() <= 0 {
			return SemEstoque{domain.NovaFalhaDominio(domain.Conflito, "SEM_ESTOQUE", fmt.Sprintf("%s acabou de esgotar.", nome))}
		}
		if guardado.Disponivel() < item.Quantidade {
			return SemEstoque{domain.NovaFalhaDominio(domain.Conflito, "SEM_ESTOQUE", fmt.Sprintf("Agora só temos %d de %s.", guardado.Disponivel(), nome))}
		}
		if erro := guardado.Reservar(pedido.reserva(), item.Quantidade, pedido.dados.VenceEm); erro != nil {
			return erro
		}
	}
	return nil
}

// Cancelar devolve as peças à loja.
func (pedido *Pedido) Cancelar(prateleira Prateleira, motivo, responsavel string, agora time.Time) error {
	if erro := pedido.mudar(Cancelado, responsavel, motivo, agora); erro != nil {
		return erro
	}
	for _, item := range prateleira {
		item.Liberar(pedido.reserva())
	}
	return nil
}

// Vencido quer dizer que o prazo para pagar acabou.
func (pedido *Pedido) Vencido(agora time.Time) bool {
	return pedido.dados.Situacao == AguardandoPagamento && !agora.Before(pedido.dados.VenceEm)
}

func (pedido *Pedido) Separar(responsavel string, agora time.Time) error {
	return pedido.mudar(EmSeparacao, responsavel, "", agora)
}

func (pedido *Pedido) Enviar(rastreio, responsavel string, agora time.Time) error {
	rastreio = strings.TrimSpace(rastreio)
	if rastreio == "" || utf8.RuneCountInString(rastreio) > 60 {
		return invalido("Informe o código de rastreio, com até 60 letras.")
	}
	if erro := pedido.mudar(Enviado, responsavel, "", agora); erro != nil {
		return erro
	}
	pedido.dados.Entrega.Rastreio = rastreio
	return nil
}

func (pedido *Pedido) Entregar(responsavel string, agora time.Time) error {
	return pedido.mudar(Entregue, responsavel, "", agora)
}

func (pedido *Pedido) mudar(para Situacao, responsavel, observacao string, agora time.Time) error {
	if !slices.Contains(transicoes[pedido.dados.Situacao], para) {
		return MudancaProibida{domain.NovaFalhaDominio(domain.Conflito, "MUDANCA_PROIBIDA", fmt.Sprintf("Um pedido %s não pode passar para %s.", pedido.dados.Situacao.Nome(), para.Nome()))}
	}
	pedido.dados.Situacao = para
	pedido.dados.Historico = append(pedido.dados.Historico, Mudanca{Situacao: para, Em: agora.UTC(), Responsavel: responsavel, Observacao: observacao})
	return nil
}

func (situacao Situacao) Nome() string {
	switch situacao {
	case AguardandoPagamento:
		return "aguardando pagamento"
	case EmSeparacao:
		return "em separação"
	}
	return string(situacao)
}
