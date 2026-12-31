/** Cor em OKLCH: luminosidade (0 a 1), croma e matiz em graus. */
export class Cor {
  readonly luminosidade: number
  readonly croma: number
  readonly matiz: number

  constructor(luminosidade: number, croma: number, matiz: number) {
    this.luminosidade = luminosidade
    this.croma = croma
    this.matiz = matiz
  }

  get css(): string {
    return `oklch(${this.luminosidade} ${this.croma} ${this.matiz})`
  }

  /** Contraste da WCAG, de 1 a 21. Texto comum precisa de 4,5 ou mais. */
  contraste(outra: Cor): number {
    const [clara, escura] = [this.luminancia(), outra.luminancia()].sort((a, b) => b - a) as [number, number]
    return (clara + 0.05) / (escura + 0.05)
  }

  private luminancia(): number {
    const radianos = (this.matiz * Math.PI) / 180
    const a = this.croma * Math.cos(radianos)
    const b = this.croma * Math.sin(radianos)
    const l = (this.luminosidade + 0.3963377774 * a + 0.2158037573 * b) ** 3
    const m = (this.luminosidade - 0.1055613458 * a - 0.0638541728 * b) ** 3
    const s = (this.luminosidade - 0.0894841775 * a - 1.291485548 * b) ** 3
    const limitar = (valor: number) => Math.min(1, Math.max(0, valor))
    const vermelho = limitar(4.0767416621 * l - 3.3077115913 * m + 0.2309699292 * s)
    const verde = limitar(-1.2684380046 * l + 2.6097574011 * m - 0.3413193965 * s)
    const azul = limitar(-0.0041960863 * l - 0.7034186147 * m + 1.707614701 * s)
    return 0.2126 * vermelho + 0.7152 * verde + 0.0722 * azul
  }
}
