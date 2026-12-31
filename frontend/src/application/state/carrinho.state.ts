import { type CarrinhoGuardado, ITENS_MAXIMOS, type ItemGuardado, mesmoSku } from '../../domain/carrinho'
import type { ItemDaConta } from '../../domain/conta'
import { Guardado } from './guardado'
import { State } from './state'

const VAZIO: CarrinhoGuardado = { itens: [], cep: '', servico: '' }
const QUANTIDADE_MAXIMA = 999

/** "cheio": já há produtos diferentes demais. Senão, quantas peças entraram. */
export type Adicionado = 'cheio' | number

/** O carrinho da visitante, guardado no navegador dela. */
export class CarrinhoState extends State<CarrinhoGuardado> {
  private readonly guardado: Guardado

  constructor(armazenamento: () => Storage) {
    const guardado = new Guardado(armazenamento, 'ecraft-carrinho')
    super(interpretar(guardado.ler()) ?? VAZIO)
    this.guardado = guardado
  }

  /** Outra aba pode ter mudado o carrinho. */
  reler(): void {
    const salvo = interpretar(this.guardado.ler())
    if (salvo && JSON.stringify(salvo) !== JSON.stringify(this.atual())) this.mudar(salvo)
  }

  /** Coloca até o que há em estoque, contando o que já estava no carrinho. */
  adicionar(sku: string, quantidade: number, disponivel: number, precoVistoCentavos: number): Adicionado {
    this.reler()
    const { itens } = this.atual()
    const atual = itens.find((item) => mesmoSku(item.sku, sku))
    if (!atual && itens.length >= ITENS_MAXIMOS) return 'cheio'
    const tinha = atual?.quantidade ?? 0
    const entram = Math.max(0, Math.min(quantidade, Math.min(disponivel, QUANTIDADE_MAXIMA) - tinha))
    if (entram === 0) return 0
    const novo = { sku, quantidade: tinha + entram, precoVistoCentavos }
    this.gravar({ itens: atual ? itens.map((item) => (item === atual ? novo : item)) : [...itens, novo] })
    return entram
  }

  mudarQuantidade(sku: string, quantidade: number): void {
    this.reler()
    if (quantidade < 1 || quantidade > QUANTIDADE_MAXIMA) return
    this.gravar({ itens: this.atual().itens.map((item) => (mesmoSku(item.sku, sku) ? { ...item, quantidade } : item)) })
  }

  /** Devolve o que saiu e de onde, para dar para desfazer. */
  remover(sku: string): { item: ItemGuardado; posicao: number } | undefined {
    this.reler()
    const { itens } = this.atual()
    const posicao = itens.findIndex((item) => mesmoSku(item.sku, sku))
    const item = itens[posicao]
    if (!item) return undefined
    this.gravar({ itens: itens.toSpliced(posicao, 1) })
    return { item, posicao }
  }

  devolver({ item, posicao }: { item: ItemGuardado; posicao: number }): void {
    this.reler()
    const { itens } = this.atual()
    // Ela pode ter colocado o mesmo produto de novo em outra aba.
    if (itens.some(({ sku }) => mesmoSku(sku, item.sku))) return
    this.gravar({ itens: itens.toSpliced(posicao, 0, item) })
  }

  /** A cliente viu o aviso: o preço e a quantidade de agora passam a valer. */
  aceitarMudancas(calculados: { sku: string; quantidade: number; precoCentavos: number }[]): void {
    this.reler()
    this.gravar({
      itens: this.atual().itens.map((item) => {
        const agora = calculados.find(({ sku }) => mesmoSku(sku, item.sku))
        return agora && agora.quantidade > 0 ? { ...item, quantidade: Math.min(item.quantidade, agora.quantidade), precoVistoCentavos: agora.precoCentavos } : item
      }),
    })
  }

  /** Troca os itens pelos da conta. O preço que ela já viu aqui continua valendo para os avisos. */
  adotar(daConta: ItemDaConta[]): void {
    this.reler()
    const { itens } = this.atual()
    this.gravar({ itens: daConta.map(({ sku, quantidade }) => ({ sku, quantidade, precoVistoCentavos: itens.find((item) => mesmoSku(item.sku, sku))?.precoVistoCentavos ?? 0 })) })
  }

  informarCep(cep: string): void { this.reler(); this.gravar({ cep }) }

  escolherServico(servico: string): void { this.reler(); this.gravar({ servico }) }

  /** O pedido foi feito. O CEP continua, para a próxima compra. */
  esvaziar(): void { this.gravar({ itens: [], servico: '' }) }

  private gravar(mudanca: Partial<CarrinhoGuardado>): void {
    const novo = { ...this.atual(), ...mudanca }
    this.guardado.gravar(JSON.stringify(novo))
    this.mudar(novo)
  }
}

export const contarPecas = ({ itens }: CarrinhoGuardado): number => itens.reduce((soma, { quantidade }) => soma + quantidade, 0)

/** O que está no navegador pode ser antigo ou ter sido mexido: só entra o que faz sentido. */
function interpretar(texto: string | null): CarrinhoGuardado | undefined {
  if (!texto) return undefined
  try {
    const { itens, cep, servico } = JSON.parse(texto) as Record<string, unknown>
    if (!Array.isArray(itens)) return undefined
    return { itens: itens.filter(ehItem).slice(0, ITENS_MAXIMOS), cep: typeof cep === 'string' ? cep : '', servico: typeof servico === 'string' ? servico : '' }
  } catch {
    return undefined
  }
}

function ehItem(valor: unknown): valor is ItemGuardado {
  const item = valor as Partial<ItemGuardado> | null
  return typeof item?.sku === 'string' && item.sku !== '' && Number.isInteger(item.quantidade) && Number.isInteger(item.precoVistoCentavos)
    && Number(item.quantidade) >= 1 && Number(item.quantidade) <= QUANTIDADE_MAXIMA
}
