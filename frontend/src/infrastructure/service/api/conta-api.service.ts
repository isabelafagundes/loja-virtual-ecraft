import type { Conta, ContaService, DepoisDeEntrar, EnderecoDaConta, Entrada, ItemDaConta, Sessao } from '../../../domain/conta'
import type { ResumoProduto } from '../../../domain/vitrine'
import { chamarApi } from './http-client'

export class ContaApiService implements ContaService {
  obterSessao(): Promise<Sessao> { return chamarApi('GET', '/conta/sessao') }

  pedirLink(email: string, depois: DepoisDeEntrar): Promise<{ linkSimulado?: string }> { return chamarApi('POST', '/conta/link', { email, ...depois }) }

  entrarPorLink(codigo: string, itens: ItemDaConta[]): Promise<Entrada> { return chamarApi('POST', '/conta/entrar', { codigo, itens }) }

  irParaGoogle(depois: DepoisDeEntrar): Promise<{ endereco: string }> { return chamarApi('POST', '/conta/google', depois) }

  entrarPorGoogle(codigo: string, estado: string, itens: ItemDaConta[]): Promise<Entrada> {
    return chamarApi('POST', '/conta/google/entrar', { codigo, estado, itens })
  }

  sair(): Promise<void> { return chamarApi('POST', '/conta/sair') }

  guardarCarrinho(itens: ItemDaConta[]): Promise<void> { return chamarApi('PUT', '/conta/carrinho', { itens }) }

  obterConta(): Promise<Conta> { return chamarApi('GET', '/conta') }

  mudarDados(nome: string, telefone: string): Promise<void> { return chamarApi('PUT', '/conta/dados', { nome, telefone }) }

  guardarEndereco({ id, ...endereco }: EnderecoDaConta): Promise<void> {
    return id ? chamarApi('PUT', `/conta/enderecos/${encodeURIComponent(id)}`, endereco) : chamarApi('POST', '/conta/enderecos', endereco)
  }

  excluirEndereco(id: string): Promise<void> { return chamarApi('DELETE', `/conta/enderecos/${encodeURIComponent(id)}`) }

  obterFavoritos(): Promise<ResumoProduto[]> { return chamarApi('GET', '/conta/favoritos') }

  favoritar(endereco: string): Promise<void> { return chamarApi('PUT', `/conta/favoritos/${encodeURIComponent(endereco)}`) }

  desfavoritar(endereco: string): Promise<void> { return chamarApi('DELETE', `/conta/favoritos/${encodeURIComponent(endereco)}`) }

  excluir(): Promise<void> { return chamarApi('DELETE', '/conta') }

  simularGoogle(nome: string, email: string): Promise<{ codigo: string }> { return chamarApi('POST', '/simulacao/google', { nome, email }) }
}
