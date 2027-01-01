package component

import (
	"cmp"
	"context"
	"slices"
	"strings"
	"time"

	"ecraft/backend/application/service"
	"ecraft/backend/application/usecase"
	"ecraft/backend/domain"
	"ecraft/backend/domain/administrador"
	"ecraft/backend/domain/estoque"
	"ecraft/backend/domain/pedido"
	"ecraft/backend/domain/produto"
)

// PainelComponent atende só a família. Quem chama já passou por QuemAdministra.
type PainelComponent struct {
	Conta           *ContaComponent
	Administradores *usecase.AdministradorUseCase
	Pedidos         *usecase.PedidoUseCase
	Vitrine         *VitrineComponent
	Cadastro        *usecase.CadastroProdutoUseCase
	Fotos           service.ArmazenamentoFotoService
	Pagamento       *PagamentoComponent
	Etiquetas       service.EtiquetaService
	Notas           service.ArmazenamentoNotaService
	Frete           service.FreteService
	Cep             service.CepService
	FilaDeEmail     service.FilaDeEmailService
	Mensagens       *usecase.MensagemUseCase
	// Simulados são os serviços que ainda não são de verdade, pelo ID.
	Simulados []string
	Agora     func() time.Time
}

// QuemAdministra recusa a visitante com PrecisaEntrar e a cliente com SemAcesso.
func (component *PainelComponent) QuemAdministra(contexto context.Context, codigo string) (*administrador.Administrador, error) {
	sessao, erro := component.Conta.Sessoes.Obter(contexto, codigo, component.Agora())
	if erro != nil {
		return nil, erro
	}
	dona, erro := component.Conta.Clientes.ObterPorID(contexto, sessao.Cliente)
	if erro != nil {
		return nil, erro
	}
	quem, erro := component.Administradores.ObterPorEmail(contexto, dona.Dados().Email)
	if erro != nil {
		return nil, erro
	}
	return quem, quem.ConferirEntrada(sessao.CriadaEm, component.Agora())
}

type InicioDoPainel struct {
	domain.ObjetoDeValor `json:"-"`
	ParaSeparar          []PedidoParaSeparar `json:"paraSeparar"`
	EstoqueBaixo         []LinhaDoEstoque    `json:"estoqueBaixo"`
	// ADevolver é o dinheiro que entrou sem um pedido para entregar.
	ADevolver []pedido.LinhaNoPainel `json:"aDevolver"`
	// Mensagens é quantas esperam resposta.
	Mensagens int `json:"mensagens"`
}

// PedidoParaSeparar já foi pago e está esperando alguém montar o pacote.
type PedidoParaSeparar struct {
	domain.ObjetoDeValor `json:"-"`
	Numero               int             `json:"numero"`
	CriadoEm             time.Time       `json:"criadoEm"`
	Nome                 string          `json:"nome"`
	Entrega              string          `json:"entrega"`
	Total                domain.Dinheiro `json:"totalCentavos"`
	Itens                []ItemASeparar  `json:"itens"`
}

type ItemASeparar struct {
	domain.ObjetoDeValor `json:"-"`
	SKU                  string `json:"sku"`
	Nome                 string `json:"nome"`
	Opcao                string `json:"opcao"`
	Quantidade           int    `json:"quantidade"`
}

type LinhaDoEstoque struct {
	domain.ObjetoDeValor `json:"-"`
	SKU                  string       `json:"sku"`
	Nome                 string       `json:"nome"`
	Opcao                string       `json:"opcao"`
	Foto                 produto.Foto `json:"foto"`
	Saldo                int          `json:"saldo"`
	Reservado            int          `json:"reservado"`
	Disponivel           int          `json:"disponivel"`
	// Baixo é o alerta. Só vale para o que está à venda.
	Baixo bool `json:"baixo"`
}

func (component *PainelComponent) ObterInicio(contexto context.Context) (InicioDoPainel, error) {
	inicio := InicioDoPainel{ParaSeparar: []PedidoParaSeparar{}, EstoqueBaixo: []LinhaDoEstoque{}, ADevolver: []pedido.LinhaNoPainel{}}
	pagos, erro := component.Pedidos.ObterParaSeparar(contexto)
	if erro != nil {
		return inicio, erro
	}
	for _, pago := range pagos {
		dados := pago.Dados()
		linha := PedidoParaSeparar{Numero: dados.Numero, CriadoEm: dados.CriadoEm, Nome: dados.Comprador.Nome, Entrega: dados.Entrega.Nome, Total: pago.Total()}
		for _, item := range dados.Itens {
			linha.Itens = append(linha.Itens, ItemASeparar{SKU: item.SKU, Nome: item.Nome, Opcao: item.Opcao, Quantidade: item.Quantidade})
		}
		inicio.ParaSeparar = append(inicio.ParaSeparar, linha)
	}
	sobras, erro := component.Pedidos.Buscar(contexto, pedido.CriarFiltro("a-devolver", "", 0, pedidosPorPagina))
	if erro != nil {
		return inicio, erro
	}
	for _, sobra := range sobras {
		inicio.ADevolver = append(inicio.ADevolver, sobra.ResumirNaLista())
	}
	if inicio.Mensagens, erro = component.Mensagens.ContarSemResposta(contexto); erro != nil {
		return inicio, erro
	}
	produtos, erro := component.Vitrine.Produtos.ObterNaLoja(contexto)
	if erro != nil {
		return inicio, erro
	}
	linhas, erro := component.linhasDoEstoque(contexto, produtos)
	for _, linha := range linhas {
		if linha.Baixo {
			inicio.EstoqueBaixo = append(inicio.EstoqueBaixo, linha)
		}
	}
	// O que está mais perto de acabar vem primeiro.
	slices.SortStableFunc(inicio.EstoqueBaixo, func(a, b LinhaDoEstoque) int { return cmp.Compare(a.Disponivel, b.Disponivel) })
	return inicio, erro
}

func (component *PainelComponent) linhasDoEstoque(contexto context.Context, produtos []*produto.Produto) ([]LinhaDoEstoque, error) {
	regras, erro := component.Vitrine.Configuracao.Obter(contexto)
	if erro != nil {
		return nil, erro
	}
	var skus []string
	for _, item := range produtos {
		for _, variacao := range item.Dados().Variacoes {
			skus = append(skus, variacao.SKU)
		}
	}
	estoques, erro := component.Vitrine.Estoques.ObterVarios(contexto, skus)
	if erro != nil {
		return nil, erro
	}
	porSKU := map[string]*estoque.Estoque{}
	for _, item := range estoques {
		porSKU[strings.ToLower(item.Dados().SKU)] = item
	}
	linhas := []LinhaDoEstoque{}
	for _, item := range produtos {
		dados := item.Dados()
		for _, variacao := range dados.Variacoes {
			linha := LinhaDoEstoque{SKU: variacao.SKU, Nome: dados.Nome, Opcao: variacao.Opcao}
			if len(dados.Fotos) > 0 {
				linha.Foto = dados.Fotos[0]
			}
			// Sem linha no estoque, nada pode ser vendido: vale como zero.
			if guardado := porSKU[strings.ToLower(variacao.SKU)]; guardado != nil {
				linha.Saldo, linha.Disponivel = guardado.Dados().Saldo, guardado.Disponivel()
				linha.Reservado = linha.Saldo - linha.Disponivel
			}
			linha.Baixo = item.NaLoja() && linha.Disponivel <= regras.Dados().EstoqueBaixo
			linhas = append(linhas, linha)
		}
	}
	return linhas, nil
}

func (component *PainelComponent) ObterAdministradores(contexto context.Context) ([]administrador.Dados, error) {
	todos, erro := component.Administradores.ObterTodos(contexto)
	lista := []administrador.Dados{}
	for _, item := range todos {
		lista = append(lista, item.Dados())
	}
	return lista, erro
}

func (component *PainelComponent) CadastrarAdministrador(contexto context.Context, email, nome string) error {
	return component.Administradores.Cadastrar(contexto, email, nome, component.Agora())
}

func (component *PainelComponent) RemoverAdministrador(contexto context.Context, quem *administrador.Administrador, email string) error {
	return component.Administradores.Remover(contexto, quem, email)
}
