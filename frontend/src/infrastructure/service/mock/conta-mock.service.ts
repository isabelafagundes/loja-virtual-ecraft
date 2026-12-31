import { type Conta, type ContaService, type DepoisDeEntrar, type EnderecoDaConta, type Entrada, type ItemDaConta, type PedidoDaConta, type Sessao, VISITANTE } from '../../../domain/conta'
import { Falha } from '../../../domain/falha'
import type { ResumoProduto } from '../../../domain/vitrine'
import { produtos } from './catalogo'

/** Uma conta só, na memória. As regras de verdade estão no Go. */
export class ContaMockService implements ContaService {
  sessao: Sessao = VISITANTE
  pedidos: PedidoDaConta[] = []
  enderecos: EnderecoDaConta[] = []
  telefone = ''
  private depois: DepoisDeEntrar = { volta: '/conta', favorito: '' }
  private quem = { nome: '', email: '' }

  /** Já começa dentro da conta. Só para os testes. */
  static comMaria(carrinho: ItemDaConta[] = []): ContaMockService {
    const conta = new ContaMockService()
    conta.sessao = { entrou: true, nome: 'Maria Exemplo', email: 'maria@exemplo.com', carrinho, favoritos: [], administra: false }
    return conta
  }

  /** Uma pessoa da família. */
  static comAna(): ContaMockService {
    const conta = new ContaMockService()
    conta.sessao = { entrou: true, nome: 'Ana Exemplo', email: 'ana@exemplo.com', carrinho: [], favoritos: [], administra: true }
    return conta
  }

  obterSessao(): Promise<Sessao> { return Promise.resolve(this.sessao) }

  pedirLink(email: string, depois: DepoisDeEntrar): Promise<{ linkSimulado?: string }> {
    this.quem = { nome: '', email }
    this.depois = depois
    return Promise.resolve({ linkSimulado: '/entrar/codigo-certo' })
  }

  entrarPorLink(codigo: string, itens: ItemDaConta[]): Promise<Entrada> {
    return codigo === 'codigo-certo' ? this.entrar(itens) : Promise.reject(new Falha('ACESSO_RECUSADO', 'Este link não vale mais: ele serve uma vez só e por 1 hora. Peça outro, é rapidinho.'))
  }

  irParaGoogle(depois: DepoisDeEntrar): Promise<{ endereco: string }> {
    this.depois = depois
    return Promise.resolve({ endereco: '/google-simulado?state=estado' })
  }

  entrarPorGoogle(_codigo: string, _estado: string, itens: ItemDaConta[]): Promise<Entrada> { return this.entrar(itens) }

  sair(): Promise<void> {
    this.sessao = VISITANTE
    return Promise.resolve()
  }

  guardarCarrinho(carrinho: ItemDaConta[]): Promise<void> {
    this.sessao = { ...this.sessao, carrinho }
    return Promise.resolve()
  }

  simularGoogle(nome: string, email: string): Promise<{ codigo: string }> {
    this.quem = { nome, email }
    return Promise.resolve({ codigo: 'codigo-do-google' })
  }

  obterConta(): Promise<Conta> {
    const { nome, email } = this.sessao
    return Promise.resolve({ nome, email, telefone: this.telefone, enderecos: this.enderecos, pedidos: this.pedidos })
  }

  mudarDados(nome: string, telefone: string): Promise<void> {
    this.sessao = { ...this.sessao, nome }
    this.telefone = telefone.replace(/\D/g, '')
    return Promise.resolve()
  }

  guardarEndereco(endereco: EnderecoDaConta): Promise<void> {
    const guardado = { ...endereco, id: endereco.id || String(this.enderecos.length + 1), principal: endereco.principal || this.enderecos.length === 0 }
    this.enderecos = [...this.enderecos.filter(({ id }) => id !== guardado.id), guardado]
    return Promise.resolve()
  }

  excluirEndereco(id: string): Promise<void> {
    this.enderecos = this.enderecos.filter((endereco) => endereco.id !== id)
    return Promise.resolve()
  }

  obterFavoritos(): Promise<ResumoProduto[]> { return Promise.resolve(produtos.filter(({ endereco }) => this.sessao.favoritos.includes(endereco))) }

  async favoritar(endereco: string): Promise<void> {
    await this.desfavoritar(endereco)
    this.sessao = { ...this.sessao, favoritos: [...this.sessao.favoritos, endereco] }
  }

  desfavoritar(endereco: string): Promise<void> {
    this.sessao = { ...this.sessao, favoritos: this.sessao.favoritos.filter((guardado) => guardado !== endereco) }
    return Promise.resolve()
  }

  excluir(): Promise<void> { return this.sair() }

  private entrar(itens: ItemDaConta[]): Promise<Entrada> {
    this.sessao = { entrou: true, ...this.quem, carrinho: [...itens, ...this.sessao.carrinho.filter(({ sku }) => !itens.some((item) => item.sku === sku))], favoritos: this.depois.favorito ? [this.depois.favorito] : [], administra: this.quem.email === 'ana@exemplo.com' }
    return Promise.resolve({ volta: this.depois.volta || '/conta', sessao: this.sessao })
  }
}
