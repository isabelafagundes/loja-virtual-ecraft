import type { Contexto, Filtros, Listagem } from '../../../domain/listagem'
import { Falha } from '../../../domain/falha'
import type { NovaMensagem } from '../../../domain/mensagem'
import type { DetalheProduto, Home, Moldura, ResumoProduto, VitrineService, ParteDaAjuda } from '../../../domain/vitrine'
import { banners, contato, departamentos, produtos, vantagens, detalhe } from './catalogo'

export class VitrineMockService implements VitrineService {
  mensagens: NovaMensagem[] = []

  obterAjuda(): Promise<ParteDaAjuda[]> {
    return Promise.resolve([
      { id: 'comprar', titulo: 'Como comprar', corpo: '1. Ache o produto: use a busca.\n2. Pague: com Pix.', provisorio: false },
      { id: 'acompanhar', titulo: 'Como acompanhar meu pedido', corpo: 'Mandamos um e-mail.', provisorio: false },
      { id: 'duvidas', titulo: 'Dúvidas frequentes', corpo: '? Preciso criar conta?\nNão.', provisorio: false },
      { id: 'privacidade', titulo: 'Privacidade', corpo: 'Rascunho.', provisorio: true },
    ])
  }

  enviarMensagem(mensagem: NovaMensagem): Promise<void> {
    this.mensagens.push(mensagem)
    return Promise.resolve()
  }

  obterMoldura(): Promise<Moldura> {
    return Promise.resolve({ departamentos, vantagens, contato })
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
