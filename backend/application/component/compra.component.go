package component

import (
	"context"
	"crypto/rand"
	"errors"
	"time"

	"ecraft/backend/application/service"
	"ecraft/backend/application/usecase"
	"ecraft/backend/domain"
	"ecraft/backend/domain/carrinho"
	"ecraft/backend/domain/cliente"
	"ecraft/backend/domain/frete"
	"ecraft/backend/domain/pedido"
)

type CompraComponent struct {
	Carrinho     *CarrinhoComponent
	Configuracao *usecase.ConfiguracaoUseCase
	Pedidos      *usecase.PedidoUseCase
	Fechamento   service.FechamentoPedidoService
	Cep          service.CepService
	Limite       service.LimiteService
	// PedidosPorVisitante vale para cada endereço de internet, a cada hora. Por dia, o triplo.
	PedidosPorVisitante int
	Agora               func() time.Time
	// Simulado mostra os botões da demonstração na página do pedido.
	Simulado bool
}

// PedidosPorHora sobra para uma casa e impede que alguém prenda o estoque com pedidos que não vai pagar.
const PedidosPorHora = 10

// NovaCompra é o que o navegador manda no fim dos 3 passos.
type NovaCompra struct {
	carrinho.Dados
	Chave     string           `json:"chave"`
	Servico   string           `json:"servico"`
	Comprador pedido.Comprador `json:"comprador"`
	Destino   pedido.Endereco  `json:"destino"`
	// TotalVisto só serve para recusar se algo mudou desde a revisão. O valor cobrado é o do catálogo.
	TotalVisto domain.Dinheiro `json:"totalVistoCentavos"`
}

// CompraMudou pede para a cliente conferir de novo antes de pagar.
type CompraMudou struct{ domain.FalhaDominio }

func compraMudou() error {
	return CompraMudou{domain.NovaFalhaDominio(domain.Conflito, "COMPRA_MUDOU", "Algo mudou na loja enquanto você comprava. Confira os valores de agora antes de pagar.")}
}

func (component *CompraComponent) BuscarCEP(contexto context.Context, texto string) (frete.Local, error) {
	cep, erro := frete.CriarCEP(texto)
	if erro != nil {
		return frete.Local{}, erro
	}
	return component.Cep.Buscar(contexto, cep)
}

func (component *CompraComponent) ObterPedido(contexto context.Context, codigo string) (pedido.ResumoPedido, error) {
	achado, erro := component.Pedidos.ObterPorCodigo(contexto, codigo)
	if erro != nil {
		return pedido.ResumoPedido{}, erro
	}
	// O link antigo não pode mostrar o endereço de quem excluiu a conta.
	if achado.Apagado() {
		return pedido.ResumoPedido{}, pedido.NovoPedidoNaoEncontrado()
	}
	return component.resumir(contexto, achado)
}

// Comprar cria o pedido e reserva as peças. O mesmo envio, repetido, devolve o mesmo pedido.
func (component *CompraComponent) Comprar(contexto context.Context, visitante string, compra NovaCompra) (pedido.ResumoPedido, error) {
	existente, erro := component.Pedidos.ObterPorChave(contexto, compra.Chave)
	if erro == nil {
		return component.resumir(contexto, existente)
	}
	if !errors.As(erro, new(pedido.PedidoNaoEncontrado)) {
		return pedido.ResumoPedido{}, erro
	}
	// Confere os dados dela antes de gastar uma consulta de frete.
	if compra.Comprador, erro = pedido.CriarComprador(compra.Comprador); erro != nil {
		return pedido.ResumoPedido{}, erro
	}
	if compra.Destino, erro = pedido.CriarEndereco(compra.Destino); erro != nil {
		return pedido.ResumoPedido{}, erro
	}
	conta, erro := component.Carrinho.Calcular(contexto, PedidoDeCalculo{Dados: compra.Dados, CEP: compra.Destino.CEP, Servico: compra.Servico})
	if erro != nil {
		return pedido.ResumoPedido{}, erro
	}
	if conta.Entrega.Aviso != "" {
		return pedido.ResumoPedido{}, frete.FreteIndisponivel{FalhaDominio: domain.NovaFalhaDominio(domain.Indisponivel, "FRETE_INDISPONIVEL", conta.Entrega.Aviso)}
	}
	novo, erro := component.montar(contexto, compra, conta)
	if erro != nil {
		return pedido.ResumoPedido{}, erro
	}
	// Só conta o pedido que ia mesmo reservar peças: errar um campo ou repetir o envio não gasta o limite.
	if !component.Limite.Permitir("pedido "+visitante, component.PedidosPorVisitante, time.Hour) || !component.Limite.Permitir("pedidos do dia "+visitante, 3*component.PedidosPorVisitante, 24*time.Hour) {
		return pedido.ResumoPedido{}, cliente.NovoMuitasTentativas("Foram muitos pedidos seguidos. Espere um pouco para fazer outro ou fale com a gente.")
	}
	gravado, erro := component.Fechamento.Fechar(contexto, novo)
	if erro != nil {
		return pedido.ResumoPedido{}, erro
	}
	return component.resumir(contexto, gravado)
}

func (component *CompraComponent) montar(contexto context.Context, compra NovaCompra, conta carrinho.ResumoCarrinho) (*pedido.Pedido, error) {
	regras, erro := component.Configuracao.Obter(contexto)
	if erro != nil {
		return nil, erro
	}
	dados := pedido.Dados{Codigo: rand.Text(), Chave: compra.Chave, Comprador: compra.Comprador, Destino: compra.Destino, ParcelasMaximas: conta.Parcelamento.Vezes, DiasParaPostar: regras.Dados().DiasParaPostar}
	for _, item := range conta.Itens {
		if item.Situacao != carrinho.Normal {
			return nil, compraMudou()
		}
		dados.Itens = append(dados.Itens, pedido.Item{ProdutoID: item.ProdutoID, SKU: item.SKU, Endereco: item.Endereco, Nome: item.Nome,
			RotuloOpcao: item.RotuloOpcao, Opcao: item.Opcao, Foto: item.Foto, Preco: item.Preco, Quantidade: item.Quantidade})
	}
	if len(dados.Itens) > 0 && (compra.Servico == "" || conta.Entrega.Escolhida != compra.Servico || conta.Total != compra.TotalVisto) {
		return nil, compraMudou()
	}
	for _, opcao := range conta.Entrega.Opcoes {
		if opcao.ID == conta.Entrega.Escolhida {
			dados.Entrega = pedido.Entrega{Servico: opcao.ID, Nome: opcao.Nome, Valor: opcao.Valor, DiasMinimos: opcao.DiasMinimos, DiasMaximos: opcao.DiasMaximos}
		}
	}
	// O Pix tem o menor prazo. Se ela gerar um boleto, a reserva aumenta.
	return pedido.CriarPedido(dados, component.Agora(), regras.Dados().ReservaPix)
}

func (component *CompraComponent) resumir(contexto context.Context, achado *pedido.Pedido) (pedido.ResumoPedido, error) {
	regras, erro := component.Configuracao.Obter(contexto)
	if erro != nil {
		return pedido.ResumoPedido{}, erro
	}
	resumo := achado.Resumir(component.Agora())
	resumo.Simulado, resumo.Formas = component.Simulado, formasDe(regras)
	return resumo, nil
}
