import { cleanup, screen, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, beforeEach, describe, expect, it } from 'vitest'
import { ContaMockService } from '../../../infrastructure/service/mock/conta-mock.service'
import { PainelMockService } from '../../../infrastructure/service/mock/painel-mock.service'
import { abrir } from '../loja/abrir.apoio'

const campo = (nome: string | RegExp) => screen.findByRole<HTMLInputElement>('textbox', { name: nome })
const salvar = () => userEvent.click(screen.getByRole('button', { name: 'Salvar a quantidade' }))

function painel(endereco: string) {
  const painelService = new PainelMockService()
  return { painelService, ...abrir(endereco, { contaService: ContaMockService.comAna(), painelService }) }
}

beforeEach(() => { localStorage.clear(); sessionStorage.clear() })
afterEach(cleanup)

describe('estoque no painel', () => {
  it('filtra o que está acabando e leva ao ajuste', async () => {
    const { router } = painel('/painel/estoque')
    await screen.findByText(/^3 itens/)
    await userEvent.click(screen.getByRole('checkbox', { name: 'Só o que está acabando' }))
    await userEvent.click(screen.getByRole('button', { name: 'Procurar' }))
    await screen.findByText(/^2 itens/)
    expect(router.state.location.search).toBe('?baixo=1')
    await userEvent.click(screen.getByRole('link', { name: /Flores do Campo/ }))
    expect(await screen.findByRole('heading', { level: 1, name: /Flores do Campo/ })).toBeTruthy()
  })

  it('ajusta com motivo e mostra no histórico', async () => {
    painel('/painel/estoque/SKU-1')
    await userEvent.type(await campo(/Quantos tem/), '1')
    await salvar()
    expect(screen.getByText('Já são 1. Escreva a quantidade nova.')).toBeTruthy()
    await userEvent.type(await campo(/Quantos tem/), '2')
    await userEvent.selectOptions(screen.getByRole('combobox', { name: 'Motivo' }), 'Outro motivo')
    await salvar()
    expect(screen.getByText('Conte o motivo.')).toBeTruthy()
    await userEvent.type(await campo('Qual foi o motivo'), 'Achei numa caixa')
    await salvar()
    expect(await screen.findByText('Pronto! Agora são 12 na prateleira.')).toBeTruthy()
    const [, primeira] = screen.getAllByRole('row')
    if (!primeira) throw new Error('sem histórico')
    expect(within(primeira).getByText('de 1 para 12')).toBeTruthy()
    expect(within(primeira).getByText('Achei numa caixa')).toBeTruthy()
    expect(within(primeira).getByText('Ana Exemplo')).toBeTruthy()
  })

  it('se houve venda no meio, mostra o número novo e guarda o que foi digitado', async () => {
    const { painelService } = painel('/painel/estoque/SKU-1')
    const quantidade = await campo(/Quantos tem/)
    await painelService.ajustarEstoque('SKU-1', 1, 7, 'Venda')
    await userEvent.type(quantidade, '20')
    await salvar()
    expect(await screen.findByText(/O estoque mudou/)).toBeTruthy()
    expect(await screen.findByText('de 1 para 7')).toBeTruthy()
    expect(quantidade.value).toBe('20')
    await salvar()
    expect(await screen.findByText('Pronto! Agora são 20 na prateleira.')).toBeTruthy()
  })
})
