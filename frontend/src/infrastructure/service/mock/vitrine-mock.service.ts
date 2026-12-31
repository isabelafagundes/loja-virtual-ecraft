import type { Contexto, Filtros, Listagem } from '../../../domain/listagem'
import { Falha } from '../../../domain/falha'
import type { DetalheProduto, Home, Moldura, ResumoProduto, VitrineService } from '../../../domain/vitrine'
import { banners, departamentos, produtos, vantagens, detalhe } from './catalogo'

export class VitrineMockService implements VitrineService {
  obterMoldura(): Promise<Moldura> {
    return Promise.resolve({ departamentos, vantagens })
  }

  obterHome(): Promise<Home> {
    return Promise.resolve({ banners, novidades: produtos.slice(0, 2), maisVendidos: produtos.slice(2), comoComprar: true })
  }

  listar({ secao, busca }: Contexto, { ordem, paginas }: Filtros): Promise<Listagem> {
    const termo = busca?.toLowerCase() ?? ''
    const achados = produtos.filter(({ titulo, saldao, novo }) =>
      titulo.toLowerCase().includes(termo) && (secao !== 'saldao' || saldao) && (secao !== 'novidades' || novo))
    if (ordem === 'menor') achados.sort((a, b) => a.precoCentavos - b.precoCentavos)
    return Promise.resolve({
      produtos: achados.slice(0, paginas * 3), total: achados.length, temMais: achados.length > paginas * 3,
      opcoes: { tipos: [{ valor: 'baby', quantidade: 2 }], marcas: [{ valor: 'eCraft', quantidade: 3 }, { valor: 'Outra', quantidade: 1 }], cores: [], tamanhos: [] },
    })
  }

  obterProduto(endereco: string): Promise<DetalheProduto> {
    return endereco === detalhe.endereco ? Promise.resolve(detalhe) : Promise.reject(new Falha('PRODUTO_NAO_ENCONTRADO', 'Não achamos esse produto.'))
  }

  sugerir(texto: string): Promise<ResumoProduto[]> {
    return Promise.resolve(produtos.filter(({ titulo }) => titulo.toLowerCase().includes(texto.trim().toLowerCase())).slice(0, 4))
  }

  obterMaisBuscados(): Promise<string[]> {
    return Promise.resolve(['flores', 'pincel'])
  }

  registrarBusca(): Promise<void> {
    return Promise.resolve()
  }
}
