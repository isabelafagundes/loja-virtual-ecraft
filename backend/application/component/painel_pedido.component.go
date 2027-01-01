package component

import (
	"context"
	"errors"

	"ecraft/backend/application/service"
	"ecraft/backend/domain"
	"ecraft/backend/domain/administrador"
	"ecraft/backend/domain/pedido"
)

const pedidosPorPagina = 30

type PaginaDePedidos struct {
	domain.ObjetoDeValor `json:"-"`
	Pedidos              []pedido.LinhaNoPainel `json:"pedidos"`
	TemMais              bool                   `json:"temMais"`
}

type EtiquetaIndisponivel struct{ domain.FalhaDominio }

func (component *PainelComponent) ObterPedidos(contexto context.Context, situacao, texto string, antesDe int) (PaginaDePedidos, error) {
	// Um a mais, só para saber se existe outra página.
	achados, erro := component.Pedidos.Buscar(contexto, pedido.CriarFiltro(situacao, texto, antesDe, pedidosPorPagina+1))
	pagina := PaginaDePedidos{Pedidos: []pedido.LinhaNoPainel{}, TemMais: len(achados) > pedidosPorPagina}
	for _, achado := range achados[:min(len(achados), pedidosPorPagina)] {
		pagina.Pedidos = append(pagina.Pedidos, achado.ResumirNaLista())
	}
	return pagina, erro
}

func (component *PainelComponent) ObterPedido(contexto context.Context, numero int) (pedido.PedidoNoPainel, error) {
	return component.resumir(component.Pedidos.ObterPorNumero(contexto, numero))
}

func (component *PainelComponent) resumir(atual *pedido.Pedido, erro error) (pedido.PedidoNoPainel, error) {
	if erro != nil {
		return pedido.PedidoNoPainel{}, erro
	}
	return atual.ResumirNoPainel(component.Agora()), nil
}

func (component *PainelComponent) mudarPedido(contexto context.Context, numero int, mudar func(*pedido.Pedido) error) (pedido.PedidoNoPainel, error) {
	achado, erro := component.Pedidos.ObterPorNumero(contexto, numero)
	if erro != nil {
		return pedido.PedidoNoPainel{}, erro
	}
	return component.resumir(component.Pagamento.Fechamento.Alterar(contexto, achado.Dados().Codigo, func(atual *pedido.Pedido, _ pedido.Prateleira) error { return mudar(atual) }))
}

func (component *PainelComponent) SepararPedido(contexto context.Context, quem *administrador.Administrador, numero int) (pedido.PedidoNoPainel, error) {
	return component.mudarPedido(contexto, numero, func(atual *pedido.Pedido) error { return atual.Separar(quem.Dados().Nome, component.Agora()) })
}

func (component *PainelComponent) EnviarPedido(contexto context.Context, quem *administrador.Administrador, numero int, rastreio string) (pedido.PedidoNoPainel, error) {
	return component.mudarPedido(contexto, numero, func(atual *pedido.Pedido) error {
		return atual.Enviar(rastreio, quem.Dados().Nome, component.Agora())
	})
}

func (component *PainelComponent) EntregarPedido(contexto context.Context, quem *administrador.Administrador, numero int) (pedido.PedidoNoPainel, error) {
	return component.mudarPedido(contexto, numero, func(atual *pedido.Pedido) error { return atual.Entregar(quem.Dados().Nome, component.Agora()) })
}

func (component *PainelComponent) CorrigirRastreio(contexto context.Context, numero int, rastreio string) (pedido.PedidoNoPainel, error) {
	return component.mudarPedido(contexto, numero, func(atual *pedido.Pedido) error { return atual.CorrigirRastreio(rastreio) })
}

func (component *PainelComponent) GerarEtiqueta(contexto context.Context, numero int) (pedido.PedidoNoPainel, error) {
	achado, erro := component.Pedidos.ObterPorNumero(contexto, numero)
	if erro != nil {
		return pedido.PedidoNoPainel{}, erro
	}
	if erro := achado.ConferirSePodeGerarEtiqueta(); erro != nil {
		return pedido.PedidoNoPainel{}, erro
	}
	if achado.Dados().Entrega.Etiqueta != "" {
		return component.resumir(achado, nil)
	}
	etiqueta, erro := component.Etiquetas.Gerar(contexto, achado.Dados())
	if erro != nil {
		return pedido.PedidoNoPainel{}, semEtiqueta(erro)
	}
	return component.mudarPedido(contexto, numero, func(atual *pedido.Pedido) error { return atual.GuardarEtiqueta(etiqueta.ID, etiqueta.Rastreio) })
}

// ImprimirEtiqueta devolve o PDF.
func (component *PainelComponent) ImprimirEtiqueta(contexto context.Context, numero int) ([]byte, error) {
	achado, erro := component.Pedidos.ObterPorNumero(contexto, numero)
	if erro != nil {
		return nil, erro
	}
	if achado.Dados().Entrega.Etiqueta == "" {
		return nil, EtiquetaIndisponivel{domain.NovaFalhaDominio(domain.NaoEncontrado, "SEM_ETIQUETA", "Este pedido ainda não tem etiqueta.")}
	}
	arquivo, erro := component.Etiquetas.Imprimir(contexto, achado.Dados())
	if erro != nil {
		return nil, semEtiqueta(erro)
	}
	return arquivo, nil
}

func semEtiqueta(causa error) error {
	return errors.Join(EtiquetaIndisponivel{domain.NovaFalhaDominio(domain.Indisponivel, "ETIQUETA_INDISPONIVEL", "A transportadora não respondeu. Tente de novo em instantes ou escreva o rastreio à mão.")}, causa)
}

func (component *PainelComponent) AnotarNota(contexto context.Context, numero int, nota string) (pedido.PedidoNoPainel, error) {
	return component.mudarPedido(contexto, numero, func(atual *pedido.Pedido) error { return atual.AnotarNota(nota) })
}

func (component *PainelComponent) GuardarArquivoDaNota(contexto context.Context, numero int, conteudo []byte) (pedido.PedidoNoPainel, error) {
	achado, erro := component.Pedidos.ObterPorNumero(contexto, numero)
	if erro == nil {
		erro = achado.ConferirSeTemNota()
	}
	if erro != nil {
		return pedido.PedidoNoPainel{}, erro
	}
	arquivo, erro := component.Notas.Guardar(contexto, conteudo)
	if erro != nil {
		return pedido.PedidoNoPainel{}, erro
	}
	return component.mudarPedido(contexto, numero, func(atual *pedido.Pedido) error { return atual.GuardarArquivoDaNota(arquivo) })
}

func (component *PainelComponent) AbrirNota(contexto context.Context, numero int) ([]byte, error) {
	achado, erro := component.Pedidos.ObterPorNumero(contexto, numero)
	if erro != nil {
		return nil, erro
	}
	if achado.Dados().Nota.Arquivo == "" {
		return nil, service.NovaNotaNaoEncontrada()
	}
	return component.Notas.Abrir(contexto, achado.Dados().Nota.Arquivo)
}

// Reembolsar recebe o restante que a pessoa via na tela, para duas pessoas não devolverem a mesma coisa.
func (component *PainelComponent) Reembolsar(contexto context.Context, quem *administrador.Administrador, numero int, novo pedido.Reembolso, restanteVisto domain.Dinheiro) (pedido.PedidoNoPainel, error) {
	achado, erro := component.Pedidos.ObterPorNumero(contexto, numero)
	if erro != nil {
		return pedido.PedidoNoPainel{}, erro
	}
	novo.Responsavel = quem.Dados().Nome
	return component.resumir(component.Pagamento.Reembolsar(contexto, achado.Dados().Codigo, novo, restanteVisto))
}
