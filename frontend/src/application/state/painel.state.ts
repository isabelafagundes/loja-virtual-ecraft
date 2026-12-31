import type { Administrador, DepartamentoDoPainel, InicioDoPainel, ProdutoDoPainel, ProdutoNaLista } from '../../domain/painel'
import { RecursoState } from './recurso.state'

/** Os dados de cada tela do painel. */
export class PainelState {
  readonly inicio = new RecursoState<InicioDoPainel>()
  readonly administradores = new RecursoState<Administrador[]>()
  readonly produtos = new RecursoState<ProdutoNaLista[]>()
  readonly produto = new RecursoState<ProdutoDoPainel>()
  readonly departamentos = new RecursoState<DepartamentoDoPainel[]>()
}
