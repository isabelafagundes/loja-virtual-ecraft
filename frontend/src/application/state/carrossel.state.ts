import { State } from './state'

interface Carrossel {
  posicao: number
  /** A cliente apertou Pausar, ou o aparelho pede menos movimento. */
  pausado: boolean
}

export class CarrosselState extends State<Carrossel> {
  private readonly quantos: number

  constructor(quantos: number, comecaPausado: boolean) {
    super({ posicao: 0, pausado: comecaPausado || quantos < 2 })
    this.quantos = quantos
  }

  /** Depois do último volta ao primeiro, e o contrário. */
  irPara(posicao: number): void {
    this.mudar({ ...this.atual(), posicao: (posicao + this.quantos) % this.quantos })
  }

  mover(passos: number): void { this.irPara(this.atual().posicao + passos) }

  alternarPausa(): void { this.mudar({ ...this.atual(), pausado: !this.atual().pausado }) }
}
