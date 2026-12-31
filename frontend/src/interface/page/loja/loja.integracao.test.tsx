import { cleanup, screen, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { VitrineMockService } from '../../../infrastructure/service/mock/vitrine-mock.service'
import { abrir } from './abrir.apoio'

describe('moldura da loja', () => {
  beforeEach(() => { localStorage.clear() })
  afterEach(cleanup)

  it('mostra na faixa os valores da configuração', async () => {
    const vitrineService = new VitrineMockService()
    const original = await vitrineService.obterMoldura()
    vi.spyOn(vitrineService, 'obterMoldura').mockResolvedValue({ ...original, vantagens: { ...original.vantagens, freteGratisMinimoCentavos: 15050, parcelasMaximas: 6 } })
    abrir('/', { vitrineService })
    expect(await screen.findByText(/Frete grátis a partir de R\$\s150,50/)).toBeTruthy()
    expect(screen.getByText('Até 6x sem juros')).toBeTruthy()
  })

  it('continua útil se a API cair', async () => {
    const vitrineService = new VitrineMockService()
    vi.spyOn(vitrineService, 'obterMoldura').mockRejectedValue(new Error('fora'))
    abrir('/nao-existe', { vitrineService })
    expect(await screen.findByRole('heading', { name: 'Não achamos esta página' })).toBeTruthy()
    expect(screen.queryByText(/Frete grátis/)).toBeNull()
  })

  it('aumenta a letra e anuncia o tamanho', async () => {
    abrir('/')
    await userEvent.click(screen.getByRole('button', { name: /Aumentar letra/ }))
    expect(document.documentElement.style.getPropertyValue('--zoom')).toBe('1.15')
    expect(screen.getByText('Tamanho da letra: grande')).toBeTruthy()
  })

  it('abre a ajuda, leva o foco e fecha com Esc', async () => {
    abrir('/')
    const botao = screen.getByRole('button', { name: /Precisa de ajuda/ })
    await userEvent.click(botao)
    expect(document.activeElement?.id).toBe('ajuda-painel')
    await userEvent.keyboard('{Escape}')
    expect(botao.getAttribute('aria-expanded')).toBe('false')
    expect(document.activeElement).toBe(botao)
  })

  it('aceita a recusa de cookies e deixa mudar pelo rodapé', async () => {
    const { modulo } = abrir('/')
    await userEvent.click(screen.getByRole('button', { name: 'Só o necessário' }))
    expect(modulo.cookies.atual()).toBe('essenciais')
    expect(screen.queryByLabelText('Aviso de cookies')).toBeNull()
    await userEvent.click(screen.getByRole('button', { name: 'Cookies' }))
    expect(screen.getByLabelText('Aviso de cookies')).toBeTruthy()
  })

  it('sugere produtos ao digitar e conta a busca enviada', async () => {
    const vitrineService = new VitrineMockService()
    const registrar = vi.spyOn(vitrineService, 'registrarBusca')
    const { router } = abrir('/', { vitrineService })
    const campo = screen.getByRole('searchbox', { name: 'Buscar produtos' })
    await userEvent.click(campo)
    expect(await screen.findByRole('link', { name: 'pincel' })).toBeTruthy()
    await userEvent.type(campo, 'cisne')
    expect((await screen.findByRole('link', { name: 'Stencil Cisnes, 20 x 20 cm' })).getAttribute('href')).toBe('/produto/cisnes')
    await userEvent.keyboard('{Enter}')
    expect(registrar).toHaveBeenCalledExactlyOnceWith('cisne')
    expect(router.state.location.pathname + router.state.location.search).toBe('/busca?q=cisne')
  })

  it('avisa quando nada tem o nome digitado', async () => {
    abrir('/')
    await userEvent.type(screen.getByRole('searchbox'), 'zzz')
    expect(await within(screen.getByRole('search')).findByText(/Nada com esse nome/)).toBeTruthy()
  })
})
