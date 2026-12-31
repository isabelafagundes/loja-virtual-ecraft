import { cleanup, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { Falha } from '../../../domain/falha'
import { ContaMockService } from '../../../infrastructure/service/mock/conta-mock.service'
import { PainelMockService } from '../../../infrastructure/service/mock/painel-mock.service'
import { abrir } from '../loja/abrir.apoio'

const titulo = (nome: string) => screen.findByRole('heading', { level: 1, name: nome })

beforeEach(() => { localStorage.clear(); sessionStorage.clear() })
afterEach(cleanup)

describe('acesso ao painel', () => {
  it('manda a visitante entrar e a traz de volta', async () => {
    const { router } = abrir('/painel/pessoas')
    await titulo('Entrar na sua conta')
    expect(router.state.location.search).toBe('?volta=%2Fpainel%2Fpessoas')
  })

  it('barra a cliente sem chamar o servidor', async () => {
    const painelService = new PainelMockService()
    const buscar = vi.spyOn(painelService, 'obterInicio')
    abrir('/painel', { contaService: ContaMockService.comMaria(), painelService })
    await titulo('Esta área é só da família')
    expect(buscar).not.toHaveBeenCalled()
  })

  it('a conta de quem é da família leva ao painel', async () => {
    abrir('/conta', { contaService: ContaMockService.comAna() })
    await userEvent.click(await screen.findByRole('link', { name: 'Abrir o painel da loja' }))
    await titulo('O que fazer hoje')
    expect(await screen.findByRole('heading', { name: 'Pedidos para separar (1)' })).toBeTruthy()
    expect(screen.getByRole('heading', { name: 'Estoque baixo (2)' })).toBeTruthy()
  })

  it('pede para entrar de novo quando a entrada venceu', async () => {
    const painelService = new PainelMockService()
    vi.spyOn(painelService, 'obterInicio').mockRejectedValue(new Falha('PRECISA_ENTRAR', 'Entre de novo.'))
    abrir('/painel', { contaService: ContaMockService.comAna(), painelService })
    await titulo('Entrar na sua conta')
  })

  it('adiciona e tira uma pessoa, com confirmação', async () => {
    abrir('/painel/pessoas', { contaService: ContaMockService.comAna() })
    await userEvent.type(await screen.findByRole('textbox', { name: 'Nome' }), 'Bia')
    await userEvent.click(screen.getByRole('button', { name: 'Adicionar' }))
    expect(document.activeElement).toBe(screen.getByRole('textbox', { name: 'E-mail' }))
    await userEvent.type(screen.getByRole('textbox', { name: 'E-mail' }), 'bia@exemplo.com')
    await userEvent.click(screen.getByRole('button', { name: 'Adicionar' }))
    expect(await screen.findByText('Bia já pode entrar com bia@exemplo.com.')).toBeTruthy()
    // Ninguém tira a si mesmo.
    expect(screen.queryByRole('button', { name: 'Tirar Ana Exemplo' })).toBeNull()
    await userEvent.click(await screen.findByRole('button', { name: 'Tirar Bia' }))
    await userEvent.click(screen.getByRole('button', { name: 'Sim, tirar Bia' }))
    await waitFor(() => { expect(screen.queryByText('bia@exemplo.com')).toBeNull() })
  })
})
