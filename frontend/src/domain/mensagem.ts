import { conferirDadosDaConta, conferirEmail, type Erros } from './compra'

export const ASSUNTOS = { duvida: 'Dúvida', pedido: 'Meu pedido', troca: 'Troca, devolução ou cancelamento', outro: 'Outro assunto' } as const
export type AssuntoDaMensagem = keyof typeof ASSUNTOS

export interface NovaMensagem {
  nome: string
  email: string
  telefone: string
  assunto: AssuntoDaMensagem | ''
  /** Zero quando ela não informou. */
  pedido: number
  texto: string
  /** A isca: fica escondida, e só um programa preenche. */
  site: string
}

/** O número do pedido como ela digitou. */
export type MensagemDigitada = Omit<NovaMensagem, 'pedido'> & { pedido: string }

export const falaDePedido = (assunto: string): boolean => assunto === 'pedido' || assunto === 'troca'

/** Os mesmos avisos do servidor, que confere tudo de novo. */
export function conferirMensagem({ nome, email, telefone, assunto, pedido, texto }: MensagemDigitada): Erros<string> {
  const erros: Erros<string> = { ...conferirDadosDaConta(nome, telefone), ...conferirEmail(email) }
  if (!assunto) erros.assunto = 'Escolha o assunto.'
  if (falaDePedido(assunto) && !/^\d{0,9}$/.test(pedido.trim())) erros.pedido = 'Confira o número do pedido.'
  if (!texto.trim()) erros.texto = 'Escreva a sua mensagem.'
  return erros
}
