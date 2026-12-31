/** O que mostrar à cliente, seja qual for o erro. */
export const mensagemDe = (motivo: unknown): string => (motivo instanceof Falha ? motivo.message : 'Algo deu errado do nosso lado. Tente de novo em instantes.')

/** Falha com mensagem pronta para mostrar à cliente. */
export class Falha extends Error {
  readonly codigo: string
  /** O campo do formulário que o servidor recusou. */
  readonly campo: string

  constructor(codigo: string, mensagem: string, campo = '') {
    super(mensagem)
    this.name = 'Falha'
    this.codigo = codigo
    this.campo = campo
  }
}
