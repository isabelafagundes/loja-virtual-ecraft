import { act, cleanup, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { contarPecas } from '../../../application/state/carrinho.state'
import { Falha } from '../../../domain/falha'
import { detalhe } from '../../../infrastructure/service/mock/catalogo'
import { ContaMockService } from '../../../infrastructure/service/mock/conta-mock.service'
import { abrir } from '../loja/abrir.apoio'

const sku = detalhe.opcoes[0]?.sku ?? ''
const titulo = (nome: string | RegExp) => screen.findByRole('heading', { level: 1, name: nome })

describe('entrar na conta', () => {
  beforeEach(() => { localStorage.clear(); sessionStorage.clear() })
  afterEach(cleanup)

  it('pelo link do e-mail, volta à página de origem com o carrinho', async () => {
    const contaService = new ContaMockService()
    const { router, modulo } = abrir('/carrinho', { contaService })
    act(() => { modulo.carrinho.adicionar(sku, 1, 9, 1000) })
    await userEvent.click((await screen.findAllByRole('link', { name: 'Entrar' }))[0] as HTMLElement)
    await titulo('Entrar na sua conta')
    await userEvent.type(screen.getByRole('textbox', { name: 'Seu e-mail' }), 'maria')
    await userEvent.click(screen.getByRole('button', { name: 'Receber o link por e-mail' }))
    expect(await screen.findByText(/Confira o e-mail/)).toBeTruthy()
    await userEvent.type(screen.getByRole('textbox', { name: 'Seu e-mail' }), '@exemplo.com')
    await userEvent.click(screen.getByRole('button', { name: 'Receber o link por e-mail' }))
    expect(document.activeElement).toBe(await titulo('Olhe o seu e-mail'))
    await userEvent.click(screen.getByRole('link', { name: 'Abrir o link do e-mail' }))
    await userEvent.click(await screen.findByRole('button', { name: 'Entrar na minha conta' }))
    await titulo('Seu carrinho')
    expect(router.state.location.pathname).toBe('/carrinho')
    expect(screen.getAllByRole('link', { name: 'Minha conta' }).length).toBeGreaterThan(0)
    expect(contaService.sessao.carrinho).toEqual([{ sku, quantidade: 1 }])
  })

  it('pelo Google, e depois sai', async () => {
    const { router, modulo } = abrir('/conta')
    await userEvent.click(await screen.findByRole('button', { name: 'Entrar com o Google' }))
    await titulo('Escolha a conta')
    await userEvent.click(screen.getByRole('button', { name: 'Continuar' }))
    await titulo('Olá, Maria!')
    act(() => { modulo.carrinho.adicionar(sku, 2, 9, 1000) })
    await userEvent.click(screen.getByRole('button', { name: 'Sair da conta' }))
    await titulo('Entrar na sua conta')
    expect(router.state.location.search).toBe('?volta=%2Fconta')
    expect(contarPecas(modulo.carrinho.atual())).toBe(0)
  })

  it('link recusado explica e oferece outro', async () => {
    abrir('/entrar/velho')
    await userEvent.click(await screen.findByRole('button', { name: 'Entrar na minha conta' }))
    await titulo('Não deu para entrar')
    expect(screen.getByRole('link', { name: 'Tentar de novo' }).getAttribute('href')).toBe('/entrar')
  })

  it('mostra quando houve tentativas demais', async () => {
    const contaService = new ContaMockService()
    vi.spyOn(contaService, 'pedirLink').mockRejectedValue(new Falha('MUITAS_TENTATIVAS', 'Espere 1 hora.'))
    abrir('/entrar', { contaService })
    await userEvent.type(await screen.findByRole('textbox', { name: 'Seu e-mail' }), 'maria@exemplo.com')
    await userEvent.click(screen.getByRole('button', { name: 'Receber o link por e-mail' }))
    expect(await screen.findByText('Espere 1 hora.')).toBeTruthy()
  })
})

describe('carrinho da conta', () => {
  beforeEach(() => { localStorage.clear() })
  afterEach(cleanup)

  it('vem do servidor ao abrir a loja e volta para ele a cada mudança', async () => {
    const contaService = ContaMockService.comMaria([{ sku, quantidade: 2 }])
    const { modulo } = abrir('/', { contaService })
    await waitFor(() => { expect(contarPecas(modulo.carrinho.atual())).toBe(2) })
    act(() => { modulo.carrinho.mudarQuantidade(sku, 3) })
    await waitFor(() => { expect(contaService.sessao.carrinho).toEqual([{ sku, quantidade: 3 }]) })
  })

  it('o que mudou aqui e não chegou ao servidor não se perde', async () => {
    const contaService = ContaMockService.comMaria([{ sku, quantidade: 2 }])
    localStorage.setItem('ecraft-conta-carrinho', JSON.stringify([[sku, 2]]))
    localStorage.setItem('ecraft-carrinho', JSON.stringify({ itens: [{ sku, quantidade: 5, precoVistoCentavos: 100 }], cep: '', servico: '' }))
    abrir('/', { contaService })
    await waitFor(() => { expect(contaService.sessao.carrinho).toEqual([{ sku, quantidade: 5 }]) })
  })

  it('servidor fora do ar deixa a loja seguir como visitante', async () => {
    const contaService = new ContaMockService()
    vi.spyOn(contaService, 'obterSessao').mockRejectedValue(new Error('fora'))
    const { modulo } = abrir('/', { contaService })
    await waitFor(() => { expect(modulo.sessao.atual()).toMatchObject({ carregando: false, entrou: false }) })
  })
})
