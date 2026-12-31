import { Falha } from '../../domain/falha'
import { State } from './state'

export type Recurso<Dado> =
  /** anterior: o que já aparecia, quando só os filtros mudaram. */
  | { situacao: 'carregando'; anterior?: Dado }
  | { situacao: 'pronto'; dado: Dado }
  | { situacao: 'falhou'; falha: Falha }

interface Guarda<Dado> { chave: string | null; grupo: string | null; recurso: Recurso<Dado> }

const CARREGANDO = { situacao: 'carregando' } as const
const DESCONHECIDA = new Falha('FALHA_INTERNA', 'Algo deu errado do nosso lado. Tente de novo em instantes.')

/**
 * Dado que vem da API. A chave diz de qual página ele é: ao voltar para a mesma página,
 * ele aparece na hora e é atualizado por trás.
 */
export class RecursoState<Dado> extends State<Guarda<Dado>> {
  private pedido = 0

  constructor() {
    super({ chave: null, grupo: null, recurso: CARREGANDO })
  }

  /** Chaves do mesmo grupo são a mesma página com outros filtros. */
  para(chave: string, grupo = chave): Recurso<Dado> {
    const atual = this.atual()
    if (atual.chave === chave) return atual.recurso
    if (atual.grupo !== grupo) return CARREGANDO
    if (atual.recurso.situacao === 'pronto') return { situacao: 'carregando', anterior: atual.recurso.dado }
    return atual.recurso.situacao === 'carregando' ? atual.recurso : CARREGANDO
  }

  /** Guarda o que o servidor devolveu ao salvar, sem buscar de novo. */
  receber(chave: string, dado: Dado): void {
    this.pedido++
    this.mudar({ chave, grupo: chave, recurso: { situacao: 'pronto', dado } })
  }

  async carregar(chave: string, buscar: () => Promise<Dado>, grupo = chave): Promise<void> {
    const pedido = ++this.pedido
    const atual = this.para(chave, grupo)
    const jaTinha = atual.situacao === 'pronto'
    if (!jaTinha) this.mudar({ chave, grupo, recurso: atual.situacao === 'falhou' ? CARREGANDO : atual })
    let recurso: Recurso<Dado>
    try {
      recurso = { situacao: 'pronto', dado: await buscar() }
    } catch (erro) {
      recurso = { situacao: 'falhou', falha: erro instanceof Falha ? erro : DESCONHECIDA }
    }
    // Uma resposta atrasada não pode trocar a página atual, nem uma queda apagar o que já aparece.
    if (pedido !== this.pedido || (jaTinha && recurso.situacao === 'falhou' && recurso.falha.codigo === 'SEM_CONEXAO')) return
    this.mudar({ chave, grupo, recurso })
  }
}
