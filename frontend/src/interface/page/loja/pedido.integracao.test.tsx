import { act, cleanup, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { Pedido } from '../../../domain/pedido'
import { detalhe } from '../../../infrastructure/service/mock/catalogo'
import { CompraMockService } from '../../../infrastructure/service/mock/compra-mock.service'
import { abrir } from './abrir.apoio'

const sku = detalhe.opcoes.find(({ disponivel }) => disponivel > 1)?.sku ?? ''

async function comPedido(mudanca: Partial<Pedido> = {}) {
  const compraService = new CompraMockService()
  const pedido = await compraService.comprar({
    chave: 'teste', itens: [{ sku, quantidade: 1 }], servico: 'economica', totalVistoCentavos: 0,
    comprador: { nome: 'Maria Exemplo', email: 'maria@exemplo.com', telefone: '', cpf: '' },
    destino: { cep: '01001000', rua: 'Praça da Sé', numero: '10', complemento: '', bairro: 'Sé', cidade: 'São Paulo', estado: 'SP' },
  })
  compraService.pedidos.set(pedido.codigo, { ...pedido, venceEm: '2026-12-27T15:30:00Z', ...mudanca })
  return { compraService, codigo: pedido.codigo }
}
const titulo = async (nome: string | RegExp) => { expect(await screen.findByRole('heading', { level: 1, name: nome })).toBeTruthy() }

describe('pagamento e acompanhamento', () => {
  beforeEach(() => { localStorage.clear(); sessionStorage.clear() })
  afterEach(() => { cleanup(); vi.useRealTimers() })

  it('do Pix à entrega', async () => {
    const { compraService, codigo } = await comPedido()
    abrir(`/pagamento-simulado/${codigo}`, { compraService })
    await userEvent.click(await screen.findByRole('button', { name: /^Pagar/ }))
    await titulo('Falta só pagar o Pix')
    // 15h30 em Londres são 12h30 em Brasília.
    expect(screen.getByText('12:30')).toBeTruthy()
    for (const [botao, seguinte] of [
      ['Confirmar o pagamento', 'Pagamento confirmado. Obrigada, Maria!'], ['Começar a separar', 'Estamos separando o seu pedido'],
      ['Marcar como enviado', 'Seu pedido está a caminho'], ['Marcar como entregue', 'Seu pedido foi entregue'],
    ] as const) {
      await userEvent.click(await screen.findByRole('button', { name: botao }))
      await titulo(seguinte)
    }
    expect(screen.queryByLabelText('Controles da demonstração')).toBeNull()
    expect(screen.getAllByText('Feito')).toHaveLength(5)
  })

  it('recusado tenta de novo com outra forma', async () => {
    const { compraService, codigo } = await comPedido()
    abrir(`/pagamento-simulado/${codigo}`, { compraService })
    await userEvent.click(await screen.findByRole('radio', { name: /Cartão/ }))
    await userEvent.click(screen.getByRole('button', { name: 'Demonstrar um pagamento recusado' }))
    await titulo('O pagamento não foi aprovado')
    await userEvent.click(screen.getByRole('button', { name: 'Tentar de novo' }))
    await titulo('Como você quer pagar?')
    await userEvent.click(screen.getByRole('radio', { name: /Saldo/ }))
    await userEvent.click(screen.getByRole('button', { name: /^Pagar/ }))
    await titulo(/^Pagamento confirmado/)
  })

  it.each([
    [{ situacao: 'cancelado', podePagar: false }, 'Este pedido foi cancelado', /nada foi cobrado/],
    [{ situacao: 'cancelado', podePagar: false, aDevolverCentavos: 3980 }, 'Este pedido foi cancelado', /Vamos devolver/],
    [{ situacao: 'cancelado', podePagar: false, devolvidoCentavos: 3980 }, 'Este pedido foi cancelado', /Já devolvemos/],
    [{ situacao: 'reembolsado', podePagar: false }, 'Devolvemos o seu dinheiro', /próxima fatura/],
    [{ vencido: true, podePagar: false }, 'O prazo para pagar acabou', /estamos conferindo/],
    [{ pagamento: { forma: 'boleto', situacao: 'pendente' } }, 'Falta só pagar o boleto', /para garantir seus produtos/],
    [{ pagamento: { forma: 'cartao', situacao: 'pendente' } }, 'Estamos conferindo o pagamento', /O banco está analisando/],
  ] satisfies [Partial<Pedido>, string, RegExp][])('%o', async (mudanca, esperado, texto) => {
    const { compraService, codigo } = await comPedido(mudanca)
    abrir(`/pedido/${codigo}`, { compraService })
    await titulo(esperado)
    expect(screen.getByText(texto)).toBeTruthy()
    expect(screen.queryByRole('button', { name: /Pagar agora|Tentar de novo/ })).toBeNull()
  })

  it('o endereço de volta não marca como pago, e quem já pagou não paga de novo', async () => {
    const { compraService, codigo } = await comPedido()
    const { router } = abrir(`/pedido/${codigo}?status=approved`, { compraService })
    await titulo('Falta pagar o pedido')
    await compraService.simularPagamento(codigo, 'cartao', false)
    await act(() => router.navigate(`/pagamento-simulado/${codigo}`))
    await waitFor(() => { expect(router.state.location.pathname).toBe(`/pedido/${codigo}`) })
  })

  it('percebe sozinha que o pagamento caiu e depois para de perguntar', async () => {
    vi.useFakeTimers({ shouldAdvanceTime: true })
    const { compraService, codigo } = await comPedido()
    await compraService.simularPagamento(codigo, 'pix', false)
    abrir(`/pedido/${codigo}`, { compraService })
    await titulo('Falta só pagar o Pix')
    await compraService.simularAvanco(codigo)
    await act(() => vi.advanceTimersByTimeAsync(5_000))
    await titulo(/^Pagamento confirmado/)
    const obter = vi.spyOn(compraService, 'obterPedido')
    await act(() => vi.advanceTimersByTimeAsync(20_000))
    expect(obter).not.toHaveBeenCalled()
  })

  it('sem serviços simulados, não mostra os controles', async () => {
    const { compraService, codigo } = await comPedido({ simulado: false, pagamento: { forma: 'pix', situacao: 'pendente' } })
    abrir(`/pedido/${codigo}`, { compraService })
    await titulo('Falta só pagar o Pix')
    expect(screen.queryByLabelText('Controles da demonstração')).toBeNull()
  })
})
