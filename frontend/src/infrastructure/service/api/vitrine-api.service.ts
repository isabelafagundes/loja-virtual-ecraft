import type { Contato, Departamento, DetalheProduto, Home, Moldura, ParteDaAjuda, ResumoProduto, Vantagens, VitrineService } from '../../../domain/vitrine'
import { type Contexto, escreverFiltros, type Filtros, type Listagem } from '../../../domain/listagem'
import type { NovaMensagem } from '../../../domain/mensagem'
import { chamarApi } from './http-client'

export class VitrineApiService implements VitrineService {
  async obterMoldura(): Promise<Moldura> {
    const [departamentos, vantagens, contato] = await Promise.all([
      chamarApi<Departamento[]>('GET', '/departamentos'), chamarApi<Vantagens>('GET', '/vantagens'), chamarApi<Contato>('GET', '/contato'),
    ])
    return { departamentos, vantagens, contato }
  }

  obterAjuda(): Promise<ParteDaAjuda[]> {
    return chamarApi('GET', '/ajuda')
  }

  enviarMensagem(mensagem: NovaMensagem): Promise<void> {
    return chamarApi('POST', '/mensagens', mensagem)
  }

  obterHome(): Promise<Home> {
    return chamarApi('GET', '/home')
  }

  listar(contexto: Contexto, filtros: Filtros): Promise<Listagem> {
    return chamarApi('GET', `/produtos?${consulta(contexto, filtros)}`)
  }

  obterProduto(endereco: string): Promise<DetalheProduto> {
    return chamarApi('GET', `/produtos/${encodeURIComponent(endereco)}`)
  }

  sugerir(texto: string): Promise<ResumoProduto[]> {
    return chamarApi('GET', `/sugestoes?${new URLSearchParams({ q: texto }).toString()}`)
  }

  obterMaisBuscados(): Promise<string[]> {
    return chamarApi('GET', '/buscas')
  }

  registrarBusca(texto: string): Promise<void> {
    return chamarApi('POST', '/buscas', { texto })
  }
}

export function consulta({ departamento, sub, secao, busca }: Contexto, filtros: Filtros): string {
  const parametros = escreverFiltros(filtros)
  if (departamento) parametros.set('departamento', departamento)
  if (sub) parametros.set('sub', sub)
  if (secao) parametros.set(secao, '1')
  if (busca) parametros.set('q', busca)
  return parametros.toString()
}
