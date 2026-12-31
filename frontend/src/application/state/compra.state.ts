import type { Comprador, Destino } from '../../domain/compra'
import { Guardado } from './guardado'
import { State } from './state'

export interface Rascunho {
  comprador: Comprador
  destino: Destino
  /** O último CEP que já preencheu o endereço, para não apagar o que ela corrigiu. */
  cepBuscado: string
  /** A chave do envio e o conteúdo a que ela pertence. */
  chave: string
  assinatura: string
  /** Código do pedido feito nesta aba, para ela achar se voltar à compra. */
  ultimoPedido: string
}

const VAZIO: Rascunho = {
  comprador: { nome: '', email: '', telefone: '', cpf: '' },
  destino: { rua: '', numero: '', complemento: '', bairro: '', cidade: '', estado: '' },
  cepBuscado: '', chave: '', assinatura: '', ultimoPedido: '',
}

/** O que ela já preencheu. Some quando a aba fecha, porque tem CPF e endereço. */
export class CompraState extends State<Rascunho> {
  private readonly guardado: Guardado
  private readonly novaChave: () => string

  constructor(armazenamento: () => Storage, novaChave: () => string) {
    const guardado = new Guardado(armazenamento, 'ecraft-compra')
    super(interpretar(guardado.ler()))
    this.guardado = guardado
    this.novaChave = novaChave
  }

  preencherComprador(mudanca: Partial<Comprador>): void { this.gravar({ comprador: { ...this.atual().comprador, ...mudanca } }) }

  preencherDestino(mudanca: Partial<Destino>, cepBuscado = this.atual().cepBuscado): void {
    this.gravar({ destino: { ...this.atual().destino, ...mudanca }, cepBuscado })
  }

  /** Usa o que está guardado na conta, sem trocar o que ela já escreveu. */
  completarComprador(daConta: Pick<Comprador, 'nome' | 'email' | 'telefone'>): void {
    const { nome, email, telefone, cpf } = this.atual().comprador
    this.preencherComprador({ nome: nome || daConta.nome, email: email || daConta.email, telefone: telefone || daConta.telefone, cpf })
  }

  esquecer(): void { this.gravar(VAZIO) }

  /** O mesmo conteúdo usa sempre a mesma chave: apertar duas vezes não cria dois pedidos. */
  chavePara(conteudo: unknown): string {
    const assinatura = JSON.stringify(conteudo)
    if (this.atual().assinatura !== assinatura) this.gravar({ assinatura, chave: this.novaChave() })
    return this.atual().chave
  }

  /** Pedido feito: os dados pessoais saem do navegador. */
  concluir(codigo: string): void { this.gravar({ ...VAZIO, ultimoPedido: codigo }) }

  private gravar(mudanca: Partial<Rascunho>): void {
    const novo = { ...this.atual(), ...mudanca }
    this.guardado.gravar(JSON.stringify(novo))
    this.mudar(novo)
  }
}

/** Só entra texto nos campos que existem. */
function interpretar(texto: string | null): Rascunho {
  try {
    const salvo = JSON.parse(texto ?? '{}') as Partial<Record<keyof Rascunho, unknown>>
    const { comprador, destino, ...resto } = VAZIO
    return { comprador: completar(comprador, salvo.comprador), destino: completar(destino, salvo.destino), ...completar(resto, salvo) }
  } catch {
    return VAZIO
  }
}

const completar = <Campos extends object>(vazio: Campos, salvo: unknown): Campos =>
  Object.fromEntries(Object.keys(vazio).map((campo) => {
    const valor = (salvo as Record<string, unknown> | null | undefined)?.[campo]
    return [campo, typeof valor === 'string' ? valor : '']
  })) as Campos
