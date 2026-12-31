import type { Erros } from './compra'
import type { DadosDoProduto, ProdutoDoPainel, Variacao } from './painel'

/** Uma opção como a pessoa digita: preço em reais e medidas em centímetros. */
export interface OpcaoDigitada {
  chave: number
  /** Já foi salva: o código não muda mais e a quantidade fica na tela de estoque. */
  salva: boolean
  sku: string
  opcao: string
  preco: string
  peso: string
  largura: string
  altura: string
  comprimento: string
  quantidade: string
  principal: boolean
}
export type CampoDaOpcao = Exclude<keyof OpcaoDigitada, 'chave' | 'salva' | 'principal'>

export type Cadastro = Omit<DadosDoProduto, 'variacoes'> & { opcoes: OpcaoDigitada[] }

export const campoDaOpcao = (chave: number, campo: CampoDaOpcao): string => `opcao-${chave}-${campo}`

const emTexto = (valor: number, casas: number): string => (valor / 10 ** casas).toFixed(casas).replace('.', ',')
const medidaEmTexto = (milimetros: number): string => (milimetros ? emTexto(milimetros, 1).replace(',0', '') : '')

/** "1.234,5" vira 123450 com duas casas. Devolve nulo se não der para entender. */
export function lerNumero(texto: string, casas: number): number | null {
  const limpo = texto.replace(/R\$|\s/g, '')
  const partes = /^(\d{1,3}(?:\.\d{3})+|\d+)(?:,(\d+))?$/.exec(limpo) ?? /^(\d+)\.(\d{1,2})$/.exec(limpo)
  if (!partes) return null
  const [, inteiros = '', decimais = ''] = partes
  return decimais.length > casas ? null : Number(inteiros.replaceAll('.', '') + decimais.padEnd(casas, '0'))
}

const lerOpcional = (texto: string, casas: number): number | null => (texto.trim() ? lerNumero(texto, casas) : 0)

export function abrirCadastro({ produto: { variacoes, ...dados } }: ProdutoDoPainel): Cadastro {
  return {
    ...dados,
    opcoes: variacoes.map(({ sku, opcao, precoCentavos, pesoGramas, larguraMm, alturaMm, comprimentoMm, principal }, chave) => ({
      chave, salva: dados.id !== '', sku, opcao, principal, quantidade: '',
      preco: precoCentavos ? emTexto(precoCentavos, 2) : '', peso: pesoGramas ? String(pesoGramas) : '',
      largura: medidaEmTexto(larguraMm), altura: medidaEmTexto(alturaMm), comprimento: medidaEmTexto(comprimentoMm),
    })),
  }
}

export const produtoVazio: ProdutoDoPainel = {
  produto: {
    id: '', codigo: '', endereco: '', nome: '', descricao: '', marca: '', departamentos: [], subdepartamentos: [], rotuloOpcao: '', fotos: [], caracteristicas: [],
    saldao: false, situacao: 'rascunho', versao: 0,
    variacoes: [{ sku: '', opcao: '', precoCentavos: 0, pesoGramas: 0, larguraMm: 0, alturaMm: 0, comprimentoMm: 0, principal: true }],
  },
  pendencias: [], disponiveis: {},
}

/** A nova opção repete peso e medidas da última, que quase sempre são parecidos. */
export function acrescentarOpcao(opcoes: OpcaoDigitada[]): OpcaoDigitada[] {
  const ultima = opcoes.at(-1)
  const vazia = { peso: '', largura: '', altura: '', comprimento: '' }
  return [...opcoes, { ...vazia, ...ultima, chave: Math.max(-1, ...opcoes.map(({ chave }) => chave)) + 1, salva: false, sku: '', opcao: '', preco: '', quantidade: '', principal: !ultima }]
}

export function tirarOpcao(opcoes: OpcaoDigitada[], chave: number): OpcaoDigitada[] {
  const ficam = opcoes.filter((opcao) => opcao.chave !== chave)
  return ficam.some(({ principal }) => principal) ? ficam : ficam.map((opcao, posicao) => ({ ...opcao, principal: posicao === 0 }))
}

/** Tirar o departamento leva junto os subdepartamentos dele. */
export function marcarDepartamento(cadastro: Cadastro, id: string, marcado: boolean): Cadastro {
  return marcado
    ? { ...cadastro, departamentos: [...cadastro.departamentos, id] }
    : { ...cadastro, departamentos: cadastro.departamentos.filter((outro) => outro !== id), subdepartamentos: cadastro.subdepartamentos.filter((sub) => !sub.startsWith(`${id}/`)) }
}

export function moverItem<Item>(lista: Item[], de: number, para: number): Item[] {
  const nova = [...lista]
  const [item] = nova.splice(de, 1)
  if (item !== undefined) nova.splice(para, 0, item)
  return nova
}

/** Só o que dá para apontar no campo. As regras do cadastro estão no servidor. */
export function conferirCadastro({ nome, codigo, departamentos, rotuloOpcao, opcoes }: Cadastro): Erros<string> {
  const erros: Erros<string> = {}
  if (!nome.trim()) erros.nome = 'Escreva o nome do produto.'
  if (!codigo.trim()) erros.codigo = 'Escreva o código do produto.'
  if (!departamentos.length) erros.departamentos = 'Escolha pelo menos um departamento.'
  if (opcoes.length > 1 && !rotuloOpcao.trim()) erros.rotuloOpcao = 'Diga o que a cliente escolhe, como Cor ou Tamanho.'
  for (const opcao of opcoes) {
    const apontar = (campo: CampoDaOpcao, mensagem: string) => { erros[campoDaOpcao(opcao.chave, campo)] = mensagem }
    if (!opcao.sku.trim()) apontar('sku', 'Escreva o código desta opção.')
    if (opcoes.length > 1 && !opcao.opcao.trim()) apontar('opcao', 'Escreva o nome. Exemplo: Azul')
    if (!lerNumero(opcao.preco, 2)) apontar('preco', 'Escreva o preço. Exemplo: 24,90')
    if (lerOpcional(opcao.peso, 0) === null) apontar('peso', 'Escreva só os gramas. Exemplo: 50')
    for (const medida of ['largura', 'altura', 'comprimento'] as const) {
      if (lerOpcional(opcao[medida], 1) === null) apontar(medida, 'Escreva em centímetros. Exemplo: 20,5')
    }
    if (!opcao.salva && lerOpcional(opcao.quantidade, 0) === null) apontar('quantidade', 'Escreva um número. Exemplo: 10')
  }
  return erros
}

/** Chame depois de conferir. */
export function fecharCadastro({ opcoes, ...dados }: Cadastro): { produto: DadosDoProduto; quantidades: Record<string, number> } {
  const variacoes: Variacao[] = opcoes.map(({ sku, opcao, preco, peso, largura, altura, comprimento, principal }) => ({
    sku: sku.trim(), opcao: opcao.trim(), principal, precoCentavos: lerNumero(preco, 2) ?? 0, pesoGramas: lerOpcional(peso, 0) ?? 0,
    larguraMm: lerOpcional(largura, 1) ?? 0, alturaMm: lerOpcional(altura, 1) ?? 0, comprimentoMm: lerOpcional(comprimento, 1) ?? 0,
  }))
  const quantidades = Object.fromEntries(opcoes.filter(({ salva }) => !salva).map(({ sku, quantidade }) => [sku.trim(), lerOpcional(quantidade, 0) ?? 0]))
  const caracteristicas = dados.caracteristicas.filter(({ nome, valor }) => nome.trim() || valor.trim())
  return { produto: { ...dados, caracteristicas, variacoes }, quantidades }
}
