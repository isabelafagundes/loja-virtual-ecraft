/** Entrega à pessoa um arquivo feito na hora. */
export function baixarTexto(nome: string, conteudo: string): void {
  const endereco = URL.createObjectURL(new Blob([conteudo], { type: 'text/csv;charset=utf-8' }))
  const link = document.createElement('a')
  link.href = endereco
  link.download = nome
  link.click()
  // O navegador ainda está lendo o arquivo quando o clique termina.
  setTimeout(() => { URL.revokeObjectURL(endereco) }, 10_000)
}
