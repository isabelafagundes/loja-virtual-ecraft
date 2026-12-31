import { type ItemDaConta, type Sessao, VISITANTE } from '../../domain/conta'
import { Falha } from '../../domain/falha'
import { Guardado } from './guardado'
import { State } from './state'

export interface QuemUsa extends Omit<Sessao, 'carrinho'> { carregando: boolean }

/** Outra aba entrou ou saiu da conta quando esta chave muda. */
export const CHAVE_DA_CONTA = 'ecraft-conta-carrinho'

const assinar = (itens: ItemDaConta[]): string => JSON.stringify(itens.map(({ sku, quantidade }) => [sku, quantidade]))

/** Quem está usando a loja e qual carrinho o servidor já conhece. A sessão em si fica num cookie que a página não lê. */
export class SessaoState extends State<QuemUsa> {
  private readonly conhecido: Guardado
  private vez = 0

  constructor(armazenamento: () => Storage) {
    super({ ...VISITANTE, carregando: true })
    this.conhecido = new Guardado(armazenamento, CHAVE_DA_CONTA)
  }

  /** Devolve uma função que diz se nada mais novo aconteceu enquanto o servidor respondia. */
  comecar(): () => boolean {
    const minha = ++this.vez
    return () => minha === this.vez
  }

  receber({ entrou, nome, email, favoritos, administra }: Sessao): void {
    this.vez++
    if (!entrou && this.conhecido.ler()) this.conhecido.gravar('')
    this.mudar({ entrou, nome, email, favoritos, administra, carregando: false })
  }

  /** A sessão acabou no servidor? Então ela volta a ser visitante. */
  perdeu(motivo: unknown): boolean {
    const perdeu = motivo instanceof Falha && motivo.codigo === 'PRECISA_ENTRAR'
    if (perdeu) this.receber(VISITANTE)
    return perdeu
  }

  renomear(nome: string): void { this.mudar({ ...this.atual(), nome }) }

  favoritar(endereco: string, guardar: boolean): void {
    const outros = this.atual().favoritos.filter((guardado) => guardado !== endereco)
    this.mudar({ ...this.atual(), favoritos: guardar ? [...outros, endereco] : outros })
  }

  /** O servidor não respondeu: a loja segue como visitante, sem esquecer o carrinho. */
  desistir(): void { if (this.atual().carregando) this.mudar({ ...this.atual(), carregando: false }) }

  /** Mudanças feitas aqui que ainda não chegaram ao servidor, mesmo de antes de a página fechar. */
  faltaEnviar(itens: ItemDaConta[]): boolean { return this.conhecido.ler() !== assinar(itens) }

  /** Neste navegador ela já tinha entrado antes. */
  jaConhece(): boolean { return !!this.conhecido.ler() }

  enviado(itens: ItemDaConta[]): void { this.conhecido.gravar(assinar(itens)) }
}
