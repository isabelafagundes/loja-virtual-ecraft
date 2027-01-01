import type { OpcaoDeEntrega } from './carrinho'
import type { Comprador, Destino } from './compra'
import type { Foto, Parcelamento } from './vitrine'

export interface NovaCompra {
  chave: string
  itens: { sku: string; quantidade: number }[]
  servico: string
  comprador: Comprador
  destino: Destino & { cep: string }
  /** Só para o servidor recusar se o valor mudou depois da revisão. */
  totalVistoCentavos: number
}

export type SituacaoDoPedido = 'aguardando-pagamento' | 'pago' | 'em-separacao' | 'enviado' | 'entregue' | 'cancelado' | 'reembolsado'

export type SituacaoDoPagamento = 'pendente' | 'aprovado' | 'recusado' | 'cancelado' | 'devolvido'

export const FORMAS = { pix: 'Pix', cartao: 'Cartão de crédito', boleto: 'Boleto', saldo: 'Saldo do Mercado Pago' } as const
export type FormaDePagar = keyof typeof FORMAS

const NAS_FRASES: Record<FormaDePagar, string> = { pix: 'Pix', cartao: 'cartão', boleto: 'boleto', saldo: 'saldo do Mercado Pago' }

/** "Pix, cartão ou boleto" */
export const descreverFormas = (formas: FormaDePagar[]): string => {
  const frase = new Intl.ListFormat('pt-BR', { type: 'disjunction' }).format(formas.map((forma) => NAS_FRASES[forma]))
  return frase.charAt(0).toUpperCase() + frase.slice(1)
}

/** Uma linha da lista de produtos, no resumo da compra e no pedido. */
export interface ItemComprado { sku: string; nome: string; rotuloOpcao: string; opcao: string; foto: Foto; quantidade: number; totalCentavos: number }

export interface Pedido {
  numero: number
  codigo: string
  situacao: SituacaoDoPedido
  criadoEm: string
  venceEm: string
  primeiroNome: string
  email: string
  destino: Destino & { cep: string }
  entrega: OpcaoDeEntrega & { rastreio: string }
  itens: ItemComprado[]
  produtosCentavos: number
  totalCentavos: number
  /** A última tentativa, ou a que deu certo. */
  pagamento: { forma: FormaDePagar; situacao: SituacaoDoPagamento } | null
  parcelamento: Parcelamento
  podePagar: boolean
  /** O prazo acabou, mas a loja ainda vai conferir com o banco antes de cancelar. */
  vencido: boolean
  /** Dinheiro que entrou fora do prazo ou em dobro. */
  aDevolverCentavos: number
  /** O que já voltou para ela. */
  devolvidoCentavos: number
  diasParaPostar: number
  /** Mostra os botões da demonstração. */
  simulado: boolean
  /** As formas de pagamento ligadas hoje. */
  formas: FormaDePagar[]
}

const ETAPAS = ['aguardando-pagamento', 'pago', 'em-separacao', 'enviado', 'entregue'] as const
const NOMES = ['Pedido recebido', 'Pagamento confirmado', 'Em separação', 'Enviado', 'Entregue'] as const

export const nomeDaSituacao = (situacao: SituacaoDoPedido): string =>
  situacao === 'aguardando-pagamento' ? 'Aguardando pagamento' : situacao === 'cancelado' ? 'Cancelado' : situacao === 'reembolsado' ? 'Reembolsado' : NOMES[ETAPAS.indexOf(situacao)] ?? ''

export interface Etapa { nome: string; estado: 'feita' | 'atual' | 'depois' }

/** A linha do tempo. Cancelado e reembolsado não têm. */
export function montarEtapas(situacao: SituacaoDoPedido): Etapa[] {
  const atual = ETAPAS.findIndex((etapa) => etapa === situacao)
  if (atual < 0) return []
  return NOMES.map((nome, posicao) => ({ nome, estado: posicao < atual || situacao === 'entregue' ? 'feita' : posicao === atual ? 'atual' : 'depois' }))
}

/** A cliente lê sempre no horário de Brasília, onde quer que o servidor esteja. */
const FUSO = { timeZone: 'America/Sao_Paulo' } as const
export const emData = (instante: string): string => new Date(instante).toLocaleDateString('pt-BR', FUSO)
export const emHora = (instante: string): string => new Date(instante).toLocaleTimeString('pt-BR', { ...FUSO, hour: '2-digit', minute: '2-digit' })
/** "31/12/2026 às 14:30" */
export const emDataEHora = (instante: string): string => `${emData(instante)} às ${emHora(instante)}`
