import type { Foto, Parcelamento } from './vitrine'

/** O navegador guarda só isto. Preço e estoque vêm sempre do servidor. */
export interface ItemGuardado {
  sku: string
  quantidade: number
  /** Só para avisar que o preço mudou. Nunca é enviado. Zero quer dizer que ela ainda não viu neste aparelho. */
  precoVistoCentavos: number
}

export interface CarrinhoGuardado { itens: ItemGuardado[]; cep: string; servico: string }

export interface PedidoDeCalculo { itens: { sku: string; quantidade: number }[]; cep: string; servico: string }

export interface ItemCalculado {
  sku: string
  endereco: string
  nome: string
  rotuloOpcao: string
  opcao: string
  foto: Foto
  precoCentavos: number
  /** A que vai ser cobrada: zero se esgotou ou saiu da loja. */
  quantidade: number
  disponivel: number
  totalCentavos: number
  situacao: 'normal' | 'reduzido' | 'esgotado' | 'fora-da-loja'
}

export interface OpcaoDeEntrega { id: string; nome: string; valorCentavos: number; diasMinimos: number; diasMaximos: number }
export interface FreteGratis { minimoCentavos: number; faltaCentavos: number; valeNoEstado: boolean }

export interface ResumoCarrinho {
  itens: ItemCalculado[]
  quantidade: number
  produtosCentavos: number
  freteGratis: FreteGratis
  entrega: { opcoes: OpcaoDeEntrega[]; escolhida: string; aviso: string }
  totalCentavos: number
  parcelamento: Parcelamento
  diasParaPostar: number
}

export interface CarrinhoService {
  calcular(pedido: PedidoDeCalculo): Promise<ResumoCarrinho>
}

export const ITENS_MAXIMOS = 50

export const montarPedido = ({ itens, cep, servico }: CarrinhoGuardado): PedidoDeCalculo =>
  ({ itens: itens.map(({ sku, quantidade }) => ({ sku, quantidade })), cep, servico })

export const mesmoSku = (um: string, outro: string): boolean => um.toLowerCase() === outro.toLowerCase()

export const descreverPrazo = ({ diasMinimos, diasMaximos }: OpcaoDeEntrega): string =>
  diasMinimos === diasMaximos ? `${diasMaximos} ${diasMaximos === 1 ? 'dia útil' : 'dias úteis'}` : `${diasMinimos} a ${diasMaximos} dias úteis`

/** O que mudou na loja desde que ela escolheu. "sobraram" só vem quando não há tudo o que ela pediu. */
export interface Mudanca { sku: string; nome: string; precoAntesCentavos: number; precoAgoraCentavos: number; sobraram?: number }

/** O que esgotou ou saiu da loja não entra: o próprio item já diz isso. */
export const compararComVisto = (guardados: ItemGuardado[], calculados: ItemCalculado[]): Mudanca[] =>
  guardados.flatMap(({ sku, precoVistoCentavos }) => {
    const agora = calculados.find((item) => mesmoSku(item.sku, sku))
    if (!agora || agora.quantidade === 0 || ((precoVistoCentavos === 0 || agora.precoCentavos === precoVistoCentavos) && agora.situacao === 'normal')) return []
    return [{
      sku, nome: `${agora.nome}, ${agora.opcao}`, precoAntesCentavos: precoVistoCentavos || agora.precoCentavos, precoAgoraCentavos: agora.precoCentavos,
      ...(agora.situacao === 'reduzido' && { sobraram: agora.disponivel }),
    }]
  })
