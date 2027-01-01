export type Bloco =
  | { tipo: 'titulo'; texto: string }
  | { tipo: 'paragrafo'; linhas: string[] }
  | { tipo: 'lista'; itens: string[] }
  | { tipo: 'passos'; itens: { titulo: string; texto: string }[] }
  | { tipo: 'pergunta'; pergunta: string; linhas: string[] }

/** Lê o texto que a família escreve. O resultado é só texto: nada aqui vira código da página. */
export function lerTexto(corpo: string): Bloco[] {
  const blocos: Bloco[] = []
  let aberto: Bloco | null = null
  const abrir = (bloco: Bloco) => { blocos.push(bloco); aberto = bloco }
  for (const crua of corpo.split('\n')) {
    const linha = crua.trim()
    const atual = aberto as Bloco | null
    const item = /^[-•]\s+(.+)$/.exec(linha)?.[1]
    const passo = /^\d{1,2}[.)]\s+(.+)$/.exec(linha)?.[1]
    if (!linha) aberto = null
    else if (linha.startsWith('## ')) { blocos.push({ tipo: 'titulo', texto: linha.slice(3).trim() }); aberto = null }
    else if (linha.startsWith('? ')) abrir({ tipo: 'pergunta', pergunta: linha.slice(2).trim(), linhas: [] })
    else if (item !== undefined) { if (atual?.tipo === 'lista') atual.itens.push(item); else abrir({ tipo: 'lista', itens: [item] }) }
    else if (passo !== undefined) {
      const corte = passo.indexOf(': ')
      const novo = corte > 0 ? { titulo: passo.slice(0, corte), texto: passo.slice(corte + 2) } : { titulo: '', texto: passo }
      if (atual?.tipo === 'passos') atual.itens.push(novo); else abrir({ tipo: 'passos', itens: [novo] })
    }
    else if (atual?.tipo === 'pergunta' || atual?.tipo === 'paragrafo') atual.linhas.push(linha)
    else abrir({ tipo: 'paragrafo', linhas: [linha] })
  }
  return blocos
}
