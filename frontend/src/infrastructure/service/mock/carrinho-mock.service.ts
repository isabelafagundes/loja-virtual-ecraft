import type { CarrinhoService, ItemCalculado, PedidoDeCalculo, ResumoCarrinho } from '../../../domain/carrinho'
import { cepCompleto } from '../../../domain/cep'
import { detalhe } from './catalogo'

/** Conta simples, só para as telas funcionarem sem o servidor. As regras de verdade estão no Go. */
export class CarrinhoMockService implements CarrinhoService {
  calcular({ itens, cep, servico }: PedidoDeCalculo): Promise<ResumoCarrinho> {
    const calculados = itens.map(({ sku, quantidade: pedida }): ItemCalculado => {
      const opcao = detalhe.opcoes.find((achada) => achada.sku === sku)
      const foto = detalhe.fotos[0] ?? { arquivo: '', descricao: '' }
      if (!opcao) return { sku, endereco: '', nome: '', rotuloOpcao: '', opcao: '', foto, precoCentavos: 0, quantidade: 0, disponivel: 0, totalCentavos: 0, situacao: 'fora-da-loja' }
      const quantidade = Math.min(pedida, opcao.disponivel)
      return {
        sku, endereco: detalhe.endereco, nome: detalhe.nome, rotuloOpcao: detalhe.rotuloOpcao, opcao: opcao.nome, foto, precoCentavos: opcao.precoCentavos,
        quantidade, disponivel: opcao.disponivel, totalCentavos: opcao.precoCentavos * quantidade,
        situacao: quantidade === 0 ? 'esgotado' : quantidade < pedida ? 'reduzido' : 'normal',
      }
    })
    const produtos = calculados.reduce((soma, item) => soma + item.totalCentavos, 0)
    const opcoes = cepCompleto(cep) && produtos > 0
      ? [
          { id: 'economica', nome: 'Entrega econômica', valorCentavos: produtos >= 10000 ? 0 : 1490, diasMinimos: 5, diasMaximos: 7 },
          { id: 'rapida', nome: 'Entrega rápida (SEDEX)', valorCentavos: 2290, diasMinimos: 3, diasMaximos: 4 },
        ]
      : []
    const escolhida = opcoes.find(({ id }) => id === servico) ?? opcoes[0]
    const total = produtos + (escolhida?.valorCentavos ?? 0)
    return Promise.resolve({
      itens: calculados, quantidade: calculados.reduce((soma, item) => soma + item.quantidade, 0), produtosCentavos: produtos,
      freteGratis: { minimoCentavos: 10000, faltaCentavos: Math.max(0, 10000 - produtos), valeNoEstado: true },
      entrega: { opcoes, escolhida: escolhida?.id ?? '', aviso: '' }, totalCentavos: total,
      parcelamento: produtos >= 10000 ? { vezes: 3, valorCentavos: Math.ceil(total / 3) } : { vezes: 1, valorCentavos: total }, diasParaPostar: 2,
    })
  }
}
