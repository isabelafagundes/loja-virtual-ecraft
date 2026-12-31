import type { ItemGuardado } from './carrinho'
import type { Destino } from './compra'
import type { Pedido } from './pedido'
import type { Foto, ResumoProduto } from './vitrine'

/** O que o servidor guarda do carrinho: sem preço. */
export type ItemDaConta = Pick<ItemGuardado, 'sku' | 'quantidade'>

export interface Sessao {
  entrou: boolean
  nome: string
  email: string
  carrinho: ItemDaConta[]
  /** Os endereços dos produtos, para pintar os corações. */
  favoritos: string[]
  /** É da família: a conta mostra o caminho do painel. */
  administra: boolean
}

export type EnderecoDaConta = Destino & { id: string; cep: string; principal: boolean }

export type PedidoDaConta = Pick<Pedido, 'numero' | 'codigo' | 'situacao' | 'criadoEm' | 'totalCentavos' | 'pagamento'> & { pecas: number; foto: Foto }

export interface Conta { nome: string; email: string; telefone: string; enderecos: EnderecoDaConta[]; pedidos: PedidoDaConta[] }

/** O que fazer depois de entrar. */
export interface DepoisDeEntrar {
  volta: string
  /** Um produto que ela tentou favoritar sem conta. */
  favorito: string
}

export const VISITANTE: Sessao = { entrou: false, nome: '', email: '', carrinho: [], favoritos: [], administra: false }

export interface Entrada {
  /** A página em que ela estava antes de entrar. */
  volta: string
  sessao: Sessao
}

export interface ContaService {
  obterSessao(): Promise<Sessao>
  /** O link vem na resposta só na demonstração. */
  pedirLink(email: string, depois: DepoisDeEntrar): Promise<{ linkSimulado?: string }>
  entrarPorLink(codigo: string, itens: ItemDaConta[]): Promise<Entrada>
  /** Devolve a página do Google. */
  irParaGoogle(depois: DepoisDeEntrar): Promise<{ endereco: string }>
  entrarPorGoogle(codigo: string, estado: string, itens: ItemDaConta[]): Promise<Entrada>
  sair(): Promise<void>
  guardarCarrinho(itens: ItemDaConta[]): Promise<void>
  obterConta(): Promise<Conta>
  mudarDados(nome: string, telefone: string): Promise<void>
  /** Sem id, é um endereço novo. */
  guardarEndereco(endereco: EnderecoDaConta): Promise<void>
  excluirEndereco(id: string): Promise<void>
  obterFavoritos(): Promise<ResumoProduto[]>
  favoritar(endereco: string): Promise<void>
  desfavoritar(endereco: string): Promise<void>
  /** Apaga a conta de vez. */
  excluir(): Promise<void>
  /** Só na demonstração: faz o papel da página do Google. */
  simularGoogle(nome: string, email: string): Promise<{ codigo: string }>
}

export const primeiroNome = (nome: string): string => nome.split(' ')[0] ?? ''
