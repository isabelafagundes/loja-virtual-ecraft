import { cleanup, screen, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { Falha } from '../../../domain/falha'
import { CarrinhoMockService } from '../../../infrastructure/service/mock/carrinho-mock.service'
import { abrir } from './abrir.apoio'

const abrirProduto = async (carrinhoService = new CarrinhoMockService()) => {
  const aberto = abrir('/produto/flores-do-campo', { carrinhoService })
  await screen.findByRole('heading', { level: 1, name: 'Stencil Flores do Campo' })
  return aberto
}
const adicionar = () => screen.getByRole('button', { name: /adicion(ar|ado) ao carrinho/i })

describe('página do produto', () => {
  beforeEach(() => { localStorage.clear() })
  afterEach(cleanup)

  it('trocar a opção muda preço, estoque e medidas, e a indisponível não é escolhível', async () => {
    await abrirProduto()
    const principal = within(document.querySelector<HTMLElement>('.info-produto') as HTMLElement)
    expect(principal.getByText('R$ 24,90')).toBeTruthy()
    expect(screen.queryByText(/em estoque\./)).toBeNull()
    await userEvent.click(screen.getByRole('button', { name: '15 x 15 cm' }))
    expect(principal.getByText('R$ 18,90')).toBeTruthy()
    expect(screen.getByText('Só 3 unidades em estoque.')).toBeTruthy()
    expect(document.querySelector('.medidas dd')?.textContent).toBe('15 x 15 cm')
    expect(screen.getByRole<HTMLButtonElement>('button', { name: '30 x 30 cm, indisponível' }).disabled).toBe(true)
  })

  it('troca a foto principal', async () => {
    await abrirProduto()
    await userEvent.click(screen.getByRole('button', { name: 'Foto 2: Detalhe do corte' }))
    expect(screen.getByRole('img', { name: 'Detalhe do corte' })).toBeTruthy()
  })

  it('limita ao estoque, avisa quantas entraram e atualiza o topo', async () => {
    const { modulo } = await abrirProduto()
    await userEvent.click(screen.getByRole('button', { name: '15 x 15 cm' }))
    const mais = screen.getByRole<HTMLButtonElement>('button', { name: 'Aumentar quantidade' })
    await userEvent.click(mais)
    await userEvent.click(adicionar())
    expect(screen.getByText('Pronto!')).toBeTruthy()
    expect(screen.getByRole('link', { name: /Carrinho 2 itens/ })).toBeTruthy()
    await userEvent.click(mais)
    await userEvent.click(mais)
    expect(mais.disabled).toBe(true)
    expect(document.activeElement).toBe(screen.getByRole('button', { name: 'Diminuir quantidade' }))
    await userEvent.click(adicionar())
    expect(screen.getByText('Só temos mais 1.')).toBeTruthy()
    await userEvent.click(adicionar())
    expect(screen.getByText('Você já colocou no carrinho todas as unidades que temos.')).toBeTruthy()
    expect(modulo.carrinho.atual().itens).toEqual([{ sku: 'ST-1-15', quantidade: 3, precoVistoCentavos: 1890 }])
  })

  it('calcula o frete e lembra o CEP', async () => {
    const { modulo } = await abrirProduto()
    const cep = screen.getByRole('textbox', { name: 'Seu CEP' })
    await userEvent.type(cep, '0100')
    await userEvent.click(screen.getByRole('button', { name: 'Calcular' }))
    expect(screen.getByText('Confira o CEP: ele tem 8 números.')).toBeTruthy()
    expect(document.activeElement).toBe(cep)
    await userEvent.type(cep, '1000{Enter}')
    expect(await screen.findByText('Entrega econômica')).toBeTruthy()
    expect(screen.queryByText('Confira o CEP: ele tem 8 números.')).toBeNull()
    expect(screen.getByText(/5 a 7 dias úteis/)).toBeTruthy()
    expect(modulo.carrinho.atual().cep).toBe('01001-000')
  })

  it('frete fora do ar explica, e Calcular tenta de novo', async () => {
    const carrinhoService = new CarrinhoMockService()
    vi.spyOn(carrinhoService, 'calcular').mockRejectedValueOnce(new Falha('SEM_CONEXAO', 'A conexão caiu.'))
    localStorage.setItem('ecraft-carrinho', JSON.stringify({ itens: [], cep: '01001-000', servico: '' }))
    await abrirProduto(carrinhoService)
    expect(await screen.findByText('A conexão caiu.')).toBeTruthy()
    await userEvent.click(screen.getByRole('button', { name: 'Calcular' }))
    expect(await screen.findByText('Entrega econômica')).toBeTruthy()
  })

  it('produto que não existe oferece um caminho', async () => {
    abrir('/produto/nada')
    expect(await screen.findByRole('link', { name: 'Ver produtos' })).toBeTruthy()
  })
})
