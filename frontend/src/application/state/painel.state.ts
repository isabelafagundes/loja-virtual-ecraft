import type { Administrador, DepartamentoDoPainel, EstoqueDoPainel, InicioDoPainel, LinhaDoEstoque, MensagemRecebida, ProdutoDoPainel, ProdutoNaLista } from '../../domain/painel'
import type { BannerDoPainel, DadosDeContato, Regras, Servicos, TermoBuscado, Textos, Vitrines } from '../../domain/conteudo-do-painel'
import type { PaginaDePedidos, PedidoDoPainel } from '../../domain/pedido-do-painel'
import { RecursoState } from './recurso.state'

/** Os dados de cada tela do painel. */
export class PainelState {
  readonly inicio = new RecursoState<InicioDoPainel>()
  readonly administradores = new RecursoState<Administrador[]>()
  readonly pedidos = new RecursoState<PaginaDePedidos>()
  readonly pedido = new RecursoState<PedidoDoPainel>()
  readonly produtos = new RecursoState<ProdutoNaLista[]>()
  readonly produto = new RecursoState<ProdutoDoPainel>()
  readonly estoque = new RecursoState<LinhaDoEstoque[]>()
  readonly estoqueDoSku = new RecursoState<EstoqueDoPainel>()
  readonly departamentos = new RecursoState<DepartamentoDoPainel[]>()
  readonly mensagens = new RecursoState<MensagemRecebida[]>()
  readonly banners = new RecursoState<BannerDoPainel[]>()
  readonly vitrines = new RecursoState<Vitrines>()
  readonly regras = new RecursoState<Regras>()
  readonly contato = new RecursoState<DadosDeContato>()
  readonly textos = new RecursoState<Textos>()
  readonly termos = new RecursoState<TermoBuscado[]>()
  readonly servicos = new RecursoState<Servicos>()
}
