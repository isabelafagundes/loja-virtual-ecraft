import type { CarrinhoService, PedidoDeCalculo, ResumoCarrinho } from '../../../domain/carrinho'
import { chamarApi } from './http-client'

export class CarrinhoApiService implements CarrinhoService {
  calcular(pedido: PedidoDeCalculo): Promise<ResumoCarrinho> {
    return chamarApi('POST', '/carrinho', pedido)
  }
}
