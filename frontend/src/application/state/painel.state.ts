import type { Administrador, DepartamentoDoPainel, EstoqueDoPainel, InicioDoPainel, LinhaDoEstoque, ProdutoDoPainel, ProdutoNaLista } from '../../domain/painel'
import { RecursoState } from './recurso.state'

/** Os dados de cada tela do painel. */
export class PainelState {
  readonly inicio = new RecursoState<InicioDoPainel>()
  readonly administradores = new RecursoState<Administrador[]>()
  readonly produtos = new RecursoState<ProdutoNaLista[]>()
  readonly produto = new RecursoState<ProdutoDoPainel>()
  readonly estoque = new RecursoState<LinhaDoEstoque[]>()
  readonly estoqueDoSku = new RecursoState<EstoqueDoPainel>()
  readonly departamentos = new RecursoState<DepartamentoDoPainel[]>()
}
