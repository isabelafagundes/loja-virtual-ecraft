import { nomeDaSituacao, type SituacaoDoPedido } from '../../../domain/pedido'

export function SeloDoPedido({ situacao }: { situacao: SituacaoDoPedido }) {
  const naVez = situacao === 'pago' || situacao === 'em-separacao'
  return <span className={naVez ? 'selo-painel selo-painel--publicado' : 'selo-painel'}>{situacao === 'pago' ? 'Pago' : nomeDaSituacao(situacao)}</span>
}
