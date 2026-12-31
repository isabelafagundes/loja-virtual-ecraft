/**
 * Texto guardado no navegador. Ele pode bloquear a gravação:
 * a loja continua funcionando, só não lembra a escolha.
 */
export class Guardado {
  private readonly armazenamento: () => Storage
  private readonly chave: string

  constructor(armazenamento: () => Storage, chave: string) {
    this.armazenamento = armazenamento
    this.chave = chave
  }

  ler(): string | null {
    try { return this.armazenamento().getItem(this.chave) } catch { return null }
  }

  gravar(valor: string): void {
    try { this.armazenamento().setItem(this.chave, valor) } catch { /* sem gravação */ }
  }
}
