import type { CompraService, Local } from '../../../domain/compra'
import { Falha } from '../../../domain/falha'
import type { FormaDePagar, NovaCompra, Pedido, SituacaoDoPedido } from '../../../domain/pedido'
import { CarrinhoMockService } from './carrinho-mock.service'

/** Guarda os pedidos na memória. As regras de verdade estão no Go. */
export class CompraMockService implements CompraService {
  readonly pedidos = new Map<string, Pedido>()

  buscarCep(cep: string): Promise<Local> {
    const numeros = cep.replace(/\D/g, '')
    if (numeros === '01001000') return Promise.resolve({ rua: 'Praça da Sé', bairro: 'Sé', cidade: 'São Paulo', estado: 'SP' })
    if (numeros === '18150000') return Promise.resolve({ rua: '', bairro: '', cidade: 'Ibiúna', estado: 'SP' })
    return Promise.reject(numeros === '88888888'
      ? new Falha('CEP_FORA_DO_AR', 'Não deu para buscar o endereço agora. Pode escrever nos campos abaixo.')
      : new Falha('CEP_NAO_ENCONTRADO', 'Não achamos esse CEP. Confira os números ou escreva o endereço.'))
  }

  async comprar({ chave, itens, servico, comprador, destino }: NovaCompra): Promise<Pedido> {
    const codigo = `pedido-${chave}`
    const existente = this.pedidos.get(codigo)
    if (existente) return existente
    const conta = await new CarrinhoMockService().calcular({ itens, cep: destino.cep, servico })
    const opcao = conta.entrega.opcoes.find(({ id }) => id === conta.entrega.escolhida)
    if (!opcao) throw new Falha('FRETE_INDISPONIVEL', 'Não conseguimos calcular o frete agora.')
    const agora = Date.now()
    const pedido: Pedido = {
      numero: 1001 + this.pedidos.size, codigo, situacao: 'aguardando-pagamento', criadoEm: new Date(agora).toISOString(), venceEm: new Date(agora + 30 * 60_000).toISOString(),
      primeiroNome: comprador.nome.split(' ')[0] ?? '', email: comprador.email, destino, entrega: { ...opcao, rastreio: '' },
      itens: conta.itens, produtosCentavos: conta.produtosCentavos, totalCentavos: conta.totalCentavos,
      pagamento: null, parcelamento: conta.parcelamento, podePagar: true, vencido: false, aDevolverCentavos: 0, devolvidoCentavos: 0, diasParaPostar: 2, simulado: true, formas: ['pix', 'cartao', 'boleto', 'saldo'],
    }
    this.pedidos.set(codigo, pedido)
    return pedido
  }

  obterPedido(codigo: string): Promise<Pedido> {
    const pedido = this.pedidos.get(codigo)
    return pedido ? Promise.resolve(pedido) : Promise.reject(new Falha('PEDIDO_NAO_ENCONTRADO', 'Não achamos esse pedido. Confira o link que mandamos por e-mail.'))
  }

  iniciarPagamento(codigo: string): Promise<{ endereco: string }> {
    return Promise.resolve({ endereco: `/pagamento-simulado/${codigo}` })
  }

  async simularPagamento(codigo: string, forma: FormaDePagar, recusar: boolean): Promise<void> {
    const pedido = await this.obterPedido(codigo)
    const situacao = recusar ? 'recusado' : forma === 'pix' || forma === 'boleto' ? 'pendente' : 'aprovado'
    this.pedidos.set(codigo, { ...pedido, pagamento: { forma, situacao }, situacao: situacao === 'aprovado' ? 'pago' : pedido.situacao, podePagar: situacao !== 'aprovado' })
  }

  async simularAvanco(codigo: string): Promise<void> {
    const pedido = await this.obterPedido(codigo)
    const seguinte: Partial<Record<SituacaoDoPedido, SituacaoDoPedido>> = { 'aguardando-pagamento': 'pago', pago: 'em-separacao', 'em-separacao': 'enviado', enviado: 'entregue' }
    const situacao = seguinte[pedido.situacao] ?? pedido.situacao
    this.pedidos.set(codigo, { ...pedido, situacao, podePagar: false, entrega: { ...pedido.entrega, rastreio: situacao === 'enviado' ? `EXEMPLO${pedido.numero}BR` : pedido.entrega.rastreio } })
  }
}
