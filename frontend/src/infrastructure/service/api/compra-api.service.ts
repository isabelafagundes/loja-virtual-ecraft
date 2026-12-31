import type { CompraService, Local } from '../../../domain/compra'
import type { FormaDePagar, NovaCompra, Pedido } from '../../../domain/pedido'
import { chamarApi } from './http-client'

export class CompraApiService implements CompraService {
  buscarCep(cep: string): Promise<Local> {
    return chamarApi('GET', `/cep/${encodeURIComponent(cep)}`)
  }

  comprar(compra: NovaCompra): Promise<Pedido> {
    return chamarApi('POST', '/pedidos', compra)
  }

  obterPedido(codigo: string): Promise<Pedido> {
    return chamarApi('GET', `/pedidos/${encodeURIComponent(codigo)}`)
  }

  iniciarPagamento(codigo: string): Promise<{ endereco: string }> {
    return chamarApi('POST', `/pedidos/${encodeURIComponent(codigo)}/pagamento`)
  }

  simularPagamento(codigo: string, forma: FormaDePagar, recusar: boolean): Promise<void> {
    return chamarApi('POST', `/simulacao/${encodeURIComponent(codigo)}/pagar`, { forma, recusar })
  }

  simularAvanco(codigo: string): Promise<void> {
    return chamarApi('POST', `/simulacao/${encodeURIComponent(codigo)}/avancar`)
  }
}
