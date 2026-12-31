import type { ResumoProduto } from './vitrine'

/** O que está aberto. Os filtros escolhem dentro dele. */
export interface Contexto { departamento?: string; sub?: string; secao?: 'saldao' | 'novidades'; busca?: string }

export const faixasDePreco = { '0-20': 'Até R$ 20', '20-50': 'De R$ 20 a R$ 50', '50-': 'Acima de R$ 50' } as const
export const ordens = { '': 'Mais relevantes', menor: 'Menor preço', maior: 'Maior preço', novo: 'Novidades primeiro' } as const

export type FaixaDePreco = keyof typeof faixasDePreco
export type Ordem = keyof typeof ordens

export interface Filtros { preco: FaixaDePreco | ''; marca: string; cor: string; tamanho: string; ordem: Ordem; paginas: number }

export interface Opcao { valor: string; quantidade: number }
export interface Listagem {
  produtos: ResumoProduto[]
  total: number
  temMais: boolean
  opcoes: { tipos: Opcao[]; marcas: Opcao[]; cores: Opcao[]; tamanhos: Opcao[] }
}

export const semFiltros: Filtros = { preco: '', marca: '', cor: '', tamanho: '', ordem: '', paginas: 1 }

const TEXTOS = ['preco', 'marca', 'cor', 'tamanho', 'ordem'] as const
const PAGINAS_MAXIMAS = 50

/** Um endereço digitado errado vira "sem filtro", e não uma página de erro. */
export function lerFiltros(parametros: URLSearchParams): Filtros {
  const ler = (nome: string) => parametros.get(nome)?.trim() ?? ''
  const preco = ler('preco')
  const ordem = ler('ordem')
  const paginas = Number(ler('paginas'))
  return {
    preco: Object.hasOwn(faixasDePreco, preco) ? (preco as FaixaDePreco) : '',
    ordem: Object.hasOwn(ordens, ordem) ? (ordem as Ordem) : '',
    marca: ler('marca'), cor: ler('cor'), tamanho: ler('tamanho'),
    paginas: Number.isInteger(paginas) && paginas > 1 ? Math.min(paginas, PAGINAS_MAXIMAS) : 1,
  }
}

/** Só escreve o que foi escolhido, para o endereço ficar curto. */
export function escreverFiltros(filtros: Filtros): URLSearchParams {
  const parametros = new URLSearchParams()
  for (const nome of TEXTOS) if (filtros[nome]) parametros.set(nome, filtros[nome])
  if (filtros.paginas > 1) parametros.set('paginas', String(filtros.paginas))
  return parametros
}

/** A ordem não conta: ela não esconde nenhum produto. */
export const temFiltro = ({ preco, marca, cor, tamanho }: Filtros): boolean => [preco, marca, cor, tamanho].some(Boolean)

/** O que mostrar no botão "Filtrar e ordenar" do celular. */
export const descreverFiltros = ({ preco, marca, cor, tamanho }: Filtros, tipo = ''): string =>
  [tipo, preco && faixasDePreco[preco], marca, cor, tamanho].filter(Boolean).join(', ') || 'Todos'
