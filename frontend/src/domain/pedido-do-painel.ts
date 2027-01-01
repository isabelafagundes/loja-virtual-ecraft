import type { OpcaoDeEntrega } from './carrinho'
import { lerNumero } from './cadastro'
import type { Comprador, Destino, Erros } from './compra'
import { emReais } from './dinheiro'
import type { FormaDePagar, ItemComprado, SituacaoDoPagamento, SituacaoDoPedido } from './pedido'

export interface PedidoNaLista {
  numero: number
  situacao: SituacaoDoPedido
  criadoEm: string
  nome: string
  pecas: number
  totalCentavos: number
  /** Dinheiro que entrou sem um pedido para entregar. */
  aDevolverCentavos: number
  devolvendo: boolean
}
export interface PaginaDePedidos { pedidos: PedidoNaLista[]; temMais: boolean }

export interface PagamentoDoPedido {
  id: string
  forma: FormaDePagar
  situacao: SituacaoDoPagamento
  valorCentavos: number
  devolvidoCentavos: number
  /** O que ainda dá para devolver. */
  restanteCentavos: number
  criadoEm: string
}

export interface Reembolso {
  id: string
  pagamento: string
  valorCentavos: number
  motivo: string
  responsavel: string
  em: string
  voltamPecas: boolean
  situacao: 'andando' | 'feito' | 'recusado'
  /** Por que não deu certo. */
  recusa: string
}

export interface PedidoDoPainel {
  numero: number
  codigo: string
  situacao: SituacaoDoPedido
  criadoEm: string
  venceEm: string
  comprador: Comprador
  destino: Destino & { cep: string }
  entrega: OpcaoDeEntrega & { rastreio: string }
  itens: ItemComprado[]
  produtosCentavos: number
  totalCentavos: number
  pagamentos: PagamentoDoPedido[]
  reembolsos: Reembolso[]
  historico: { situacao: SituacaoDoPedido; em: string; responsavel: string; observacao: string }[]
  aDevolverCentavos: number
  /** Devolver tudo isso encerra o pedido. */
  livreCentavos: number
  proximo: '' | 'separar' | 'enviar' | 'entregar'
  temEtiqueta: boolean
  podeGerarEtiqueta: boolean
  podeTerNota: boolean
  notaNumero: string
  notaTemArquivo: boolean
}

export interface NovoReembolso {
  /** A mesma em toda tentativa: o dinheiro nunca sai duas vezes com ela. */
  chave: string
  pagamento: string
  valorCentavos: number
  /** O que estava na tela. Se outra pessoa devolveu antes, o servidor recusa. */
  restanteVistoCentavos: number
  motivo: string
  voltamPecas: boolean
}

export const FILTROS_DE_PEDIDO = {
  '': 'Todos', 'a-devolver': 'Com dinheiro a devolver', pago: 'Pagos, para separar', 'em-separacao': 'Em separação', enviado: 'Enviados', entregue: 'Entregues',
  'aguardando-pagamento': 'Aguardando pagamento', cancelado: 'Cancelados', reembolsado: 'Reembolsados',
} as const

export const enderecoDaEtiqueta = (numero: number): string => `/api/painel/pedidos/${numero}/etiqueta`
export const enderecoDaNota = (numero: number): string => `/api/painel/pedidos/${numero}/nota/arquivo`

export interface DevolucaoDigitada { tudo: boolean; valor: string; motivo: string }

export function conferirDevolucao({ tudo, valor, motivo }: DevolucaoDigitada, restante: number): { centavos: number; erros: Erros<'valor' | 'motivo'> } {
  const centavos = tudo ? restante : lerNumero(valor, 2) ?? 0
  const errado = !centavos ? 'Escreva o valor. Exemplo: 24,90' : centavos > restante ? `Só dá para devolver até ${emReais(restante)}.` : ''
  return { centavos, erros: { ...(errado && { valor: errado }), ...(!motivo.trim() && { motivo: 'Conte o motivo.' }) } }
}

/** Os produtos só voltam sozinhos ao estoque quando o pedido inteiro é desfeito. */
export const podemVoltar = ({ situacao, livreCentavos }: PedidoDoPainel, centavos: number): boolean =>
  centavos === livreCentavos && ['pago', 'em-separacao', 'enviado', 'entregue'].includes(situacao)

/** Antes do envio, os produtos ainda estão na loja. */
export const aindaNaLoja = ({ situacao }: PedidoDoPainel): boolean => situacao === 'pago' || situacao === 'em-separacao'
