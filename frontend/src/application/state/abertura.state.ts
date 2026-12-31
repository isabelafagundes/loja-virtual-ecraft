import { State } from './state'

/** Algo que abre e fecha, como o menu e a ajuda. */
export class AberturaState extends State<boolean> {
  constructor() {
    super(false)
  }

  alternar(): void { this.mudar(!this.atual()) }
  fechar(): void { this.mudar(false) }
}
