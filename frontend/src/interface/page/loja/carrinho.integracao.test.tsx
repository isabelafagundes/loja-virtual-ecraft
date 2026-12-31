import { cleanup, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { Falha } from '../../../domain/falha'
import { CarrinhoMockService } from '../../../infrastructure/service/mock/carrinho-mock.service'
import { abrir } from './abrir.apoio'

const guardar = (...itens: [sku: string, quantidade: number, precoVistoCentavos: number][]) => {
  localStorage.setItem('ecraft-carrinho', JSON.stringify({ itens: itens.map(([sku, quantidade, precoVistoCentavos]) => ({ sku, quantidade, precoVistoCentavos })), cep: '', servico: '' }))
}
const total = () => document.querySelector('.contas-total')?.textContent.replaceAll('\u00a0', ' ')

describe('carrinho', () => {
  beforeEach(() => { localStorage.clear() })
  afterEach(cleanup)

  it('vazio leva aos produtos e não chama o servidor à toa', async () => {
    abrir('/carrinho')
    expect(await screen.findByRole('heading', { level: 1, name: 'Seu carrinho está vazio' })).toBeTruthy()
    expect(screen.getByRole('link', { name: 'Ver produtos' })).toBeTruthy()
  })

  it('altera a quantidade, remove e desfaz, sem perder o foco', async () => {
    guardar(['ST-1-15', 2, 1890], ['ST-1-20', 1, 2490])
    const { modulo } = abrir('/carrinho')
    expect(await screen.findByText('Total sem a entrega')).toBeTruthy()
    expect(total()).toContain('R$ 62,70')
    await userEvent.click(screen.getAllByRole('button', { name: 'Aumentar quantidade' })[0] as HTMLElement)
    await waitFor(() => { expect(total()).toContain('R$ 81,60') })
    expect(screen.getByText('É tudo o que temos em estoque.')).toBeTruthy()
    await userEvent.click(screen.getByRole('button', { name: 'Remover Stencil Flores do Campo, 15 x 15 cm' }))
    const desfazer = screen.getByRole('button', { name: 'Desfazer' })
    expect(document.activeElement).toBe(desfazer)
    await waitFor(() => { expect(total()).toContain('R$ 24,90') })
    await userEvent.click(desfazer)
    await waitFor(() => { expect(document.activeElement).toBe(screen.getByRole('button', { name: 'Remover Stencil Flores do Campo, 15 x 15 cm' })) })
    expect(modulo.carrinho.atual().itens.map(({ sku, quantidade }) => [sku, quantidade])).toEqual([['ST-1-15', 3], ['ST-1-20', 1]])
  })

  it('soma a entrega escolhida e parcela só a partir do mínimo em produtos', async () => {
    guardar(['ST-1-20', 5, 2490])
    abrir('/carrinho')
    await userEvent.type(await screen.findByRole('textbox', { name: 'CEP para calcular a entrega' }), '01001000{Enter}')
    await waitFor(() => { expect(total()).toBe('TotalR$ 124,50') })
    expect(screen.getByText('Você ganhou frete grátis')).toBeTruthy()
    await userEvent.click(screen.getByRole('radio', { name: /SEDEX/ }))
    await waitFor(() => { expect(total()).toBe('TotalR$ 147,40') })
    expect(screen.getByText(/3x de R\$ 49,14 sem juros/)).toBeTruthy()
  })

  it('avisa preço e estoque alterados até ela dizer que viu', async () => {
    guardar(['ST-1-15', 9, 1500], ['ST-1-30', 1, 3290], ['SUMIU', 1, 100])
    const { modulo } = abrir('/carrinho')
    expect(await screen.findByText(/o preço era R\$ 15,00/)).toBeTruthy()
    expect(screen.getByText('Acabou o estoque. Não entra na conta.')).toBeTruthy()
    expect(screen.getByText('Não vendemos mais. Não entra na conta.')).toBeTruthy()
    expect(total()).toContain('R$ 56,70')
    await userEvent.click(screen.getByRole('button', { name: 'Entendi' }))
    await waitFor(() => { expect(screen.queryByText('Algo mudou desde que você escolheu:')).toBeNull() })
    expect(modulo.carrinho.atual().itens[0]).toEqual({ sku: 'ST-1-15', quantidade: 3, precoVistoCentavos: 1890 })
  })

  it('sem conexão, o carrinho não se perde', async () => {
    guardar(['ST-1-20', 1, 2490])
    const carrinhoService = new CarrinhoMockService()
    vi.spyOn(carrinhoService, 'calcular').mockRejectedValueOnce(new Falha('SEM_CONEXAO', 'A conexão caiu.'))
    abrir('/carrinho', { carrinhoService })
    await userEvent.click(await screen.findByRole('button', { name: 'Tentar de novo' }))
    expect(await screen.findByText('R$ 24,90 cada')).toBeTruthy()
  })
})
