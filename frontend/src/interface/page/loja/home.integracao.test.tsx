import { cleanup, screen, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { Falha } from '../../../domain/falha'
import { VitrineMockService } from '../../../infrastructure/service/mock/vitrine-mock.service'
import { abrir } from './abrir.apoio'

const vazia = { banners: [], novidades: [], maisVendidos: [], comoComprar: false }

describe('home', () => {
  beforeEach(() => { localStorage.clear() })
  afterEach(cleanup)

  it('mostra banners, departamentos, vitrines e o passo a passo', async () => {
    abrir('/')
    const novidades = await screen.findByRole('region', { name: 'Novidades' })
    expect(within(novidades).getByRole('link', { name: /Flores do Campo/ }).getAttribute('href')).toBe('/produto/flores-do-campo')
    expect(within(novidades).getByText('Saldão')).toBeTruthy()
    const vendidos = screen.getByRole('region', { name: 'Mais vendidos' })
    expect(within(vendidos).getByText(/3x de R\$\s43,30 sem juros/)).toBeTruthy()
    expect(within(vendidos).getByText('Sem estoque')).toBeTruthy()
    const departamentos = screen.getByRole('region', { name: 'Compre por departamento' })
    expect(within(departamentos).getByRole('link', { name: 'Saldão' }).getAttribute('href')).toBe('/saldao')
    expect(screen.getByRole('region', { name: 'Comprar é simples' })).toBeTruthy()
  })

  it('troca de banner sozinha e para no Pausar', async () => {
    vi.useFakeTimers({ shouldAdvanceTime: true })
    try {
      abrir('/')
      const ativo = () => screen.getByRole('button', { name: /^Destaque \d/, current: true }).getAttribute('aria-label')
      await screen.findByRole('button', { name: 'Pausar' })
      expect(ativo()).toBe('Destaque 1')
      await vi.advanceTimersByTimeAsync(8100)
      expect(ativo()).toBe('Destaque 2')
      await userEvent.click(screen.getByRole('button', { name: 'Pausar' }), { advanceTimers: vi.advanceTimersByTime })
      await vi.advanceTimersByTimeAsync(20000)
      expect(ativo()).toBe('Destaque 2')
      expect(screen.getByRole('button', { name: 'Continuar' })).toBeTruthy()
    } finally { vi.useRealTimers() }
  })

  it('esconde o que não tem conteúdo', async () => {
    const vitrineService = new VitrineMockService()
    vi.spyOn(vitrineService, 'obterHome').mockResolvedValue(vazia)
    abrir('/', { vitrineService })
    expect(await screen.findByRole('region', { name: 'Compre por departamento' })).toBeTruthy()
    expect(screen.queryByRole('region', { name: 'Novidades' })).toBeNull()
    expect(screen.queryByRole('region', { name: 'Destaques da loja' })).toBeNull()
    expect(screen.queryByText('Comprar é simples')).toBeNull()
  })

  it('avisa a falha e tenta de novo', async () => {
    const vitrineService = new VitrineMockService()
    vi.spyOn(vitrineService, 'obterHome').mockRejectedValueOnce(new Falha('SEM_CONEXAO', 'Confira a internet.'))
    abrir('/', { vitrineService })
    expect(await screen.findByText('Confira a internet.')).toBeTruthy()
    await userEvent.click(screen.getByRole('button', { name: 'Tentar de novo' }))
    expect(await screen.findByRole('region', { name: 'Novidades' })).toBeTruthy()
  })
})
