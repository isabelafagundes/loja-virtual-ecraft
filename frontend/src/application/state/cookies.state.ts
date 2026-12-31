import { Guardado } from './guardado'
import { State } from './state'

/** "perguntar" mostra o aviso. Nada que não seja essencial roda antes de "todos". */
export type EscolhaDeCookies = 'perguntar' | 'todos' | 'essenciais'

export class CookiesState extends State<EscolhaDeCookies> {
  private readonly guardado: Guardado

  constructor(armazenamento: () => Storage) {
    const guardado = new Guardado(armazenamento, 'ecraft-cookies')
    const salvo = guardado.ler()
    super(salvo === 'todos' || salvo === 'essenciais' ? salvo : 'perguntar')
    this.guardado = guardado
  }

  escolher(escolha: 'todos' | 'essenciais'): void {
    this.mudar(escolha)
    this.guardado.gravar(escolha)
  }

  /** Para mudar de ideia pelo rodapé. */
  perguntarDeNovo(): void {
    this.mudar('perguntar')
  }
}
