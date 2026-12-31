/** Base dos estados da loja: guarda um valor e avisa quem está olhando. */
export class State<Valor> {
  private readonly ouvintes = new Set<() => void>()
  private valor: Valor

  constructor(inicial: Valor) {
    this.valor = inicial
  }

  readonly atual = (): Valor => this.valor

  readonly assinar = (ouvinte: () => void): (() => void) => {
    this.ouvintes.add(ouvinte)
    return () => this.ouvintes.delete(ouvinte)
  }

  protected mudar(novo: Valor): void {
    if (Object.is(novo, this.valor)) return
    this.valor = novo
    this.ouvintes.forEach((ouvinte) => { ouvinte() })
  }
}
