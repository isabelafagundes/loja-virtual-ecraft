import { cleanup, screen, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { Falha } from '../../../domain/falha'
import { ContaMockService } from '../../../infrastructure/service/mock/conta-mock.service'
import { PainelMockService } from '../../../infrastructure/service/mock/painel-mock.service'
import { VitrineMockService } from '../../../infrastructure/service/mock/vitrine-mock.service'
import { abrir } from './abrir.apoio'

const campo = (nome: RegExp) => screen.findByRole<HTMLInputElement>('textbox', { name: nome })
const enviar = () => userEvent.click(screen.getByRole('button', { name: 'Enviar mensagem' }))

beforeEach(() => { localStorage.clear(); sessionStorage.clear(); Element.prototype.scrollIntoView = vi.fn() })
afterEach(cleanup)

describe('ajuda', () => {
  it('mostra os assuntos, avisa os rascunhos e vai direto ao assunto do endereço', async () => {
    abrir('/ajuda#privacidade')
    const privacidade = await screen.findByRole('region', { name: 'Privacidade' })
    expect(document.activeElement).toBe(privacidade)
    expect(within(privacidade).getByText(/Este texto é um rascunho/)).toBeTruthy()
    expect(within(screen.getByRole('region', { name: 'Como comprar' })).queryByText(/rascunho/)).toBeNull()
    expect(within(screen.getByRole('region', { name: 'Como comprar' })).getAllByRole('listitem')).toHaveLength(2)
    expect(screen.getAllByText('(a definir)')).toHaveLength(3)
    await userEvent.click(within(screen.getByRole('navigation', { name: 'Assuntos' })).getByRole('link', { name: 'Falar com a gente' }))
    expect(document.activeElement?.id).toBe('contato')
  })

  it('sem os textos, ainda dá para falar com a gente', async () => {
    const vitrineService = new VitrineMockService()
    vitrineService.obterAjuda = () => Promise.reject(new Falha('FALHA_INTERNA', 'Algo deu errado.'))
    abrir('/ajuda', { vitrineService })
    expect(await screen.findByRole('button', { name: 'Enviar mensagem' })).toBeTruthy()
  })
})

describe('falar com a gente', () => {
  it('confere, manda o número só quando faz sentido e confirma', async () => {
    const vitrineService = new VitrineMockService()
    abrir('/ajuda', { vitrineService })
    await userEvent.type(await campo(/Seu nome/), 'Maria Exemplo')
    await enviar()
    expect(document.activeElement).toBe(await campo(/Seu e-mail/))
    expect(screen.getByText('Escolha o assunto.')).toBeTruthy()
    await userEvent.type(await campo(/Seu e-mail/), 'maria@exemplo.com')
    await userEvent.selectOptions(screen.getByRole('combobox', { name: 'Assunto' }), 'troca')
    await userEvent.type(await campo(/Número do pedido/), '1001')
    await userEvent.type(await campo(/Sua mensagem/), 'Quero trocar')
    await enviar()
    expect(await screen.findByText('Recebemos a sua mensagem. A resposta vai para maria@exemplo.com.')).toBeTruthy()
    expect(vitrineService.mensagens).toEqual([{ nome: 'Maria Exemplo', email: 'maria@exemplo.com', telefone: '', assunto: 'troca', pedido: 1001, texto: 'Quero trocar', site: '' }])
    await userEvent.click(screen.getByRole('button', { name: 'Escrever outra mensagem' }))
    expect((await campo(/Sua mensagem/)).value).toBe('')
  })

  it('mostra o aviso do limite sem perder o que foi escrito', async () => {
    const vitrineService = new VitrineMockService()
    vitrineService.enviarMensagem = () => Promise.reject(new Falha('MUITAS_TENTATIVAS', 'Espere 1 hora para mandar outra.'))
    abrir('/ajuda', { vitrineService, contaService: ContaMockService.comAna() })
    await vi.waitFor(async () => { expect((await campo(/Seu e-mail/)).value).toBe('ana@exemplo.com') })
    await userEvent.selectOptions(screen.getByRole('combobox', { name: 'Assunto' }), 'duvida')
    await userEvent.type(await campo(/Sua mensagem/), 'Oi')
    await enviar()
    expect(await screen.findByText('Espere 1 hora para mandar outra.')).toBeTruthy()
    expect((await campo(/Sua mensagem/)).value).toBe('Oi')
  })
})

describe('mensagens no painel', () => {
  it('avisa no início, mostra só como texto, marca e exclui', async () => {
    const painelService = new PainelMockService()
    abrir('/painel', { painelService, contaService: ContaMockService.comAna() })
    await userEvent.click(await screen.findByRole('link', { name: '1 mensagem espera resposta' }))
    expect(await screen.findByText(/<b>Obrigada<\/b>/)).toBeTruthy()
    expect(screen.getByRole('link', { name: 'maria@exemplo.com' }).getAttribute('href')).toBe('mailto:maria@exemplo.com?subject=eCraft%3A%20Troca%2C%20devolu%C3%A7%C3%A3o%20ou%20cancelamento')
    await userEvent.click(screen.getByRole('button', { name: /Marcar como respondida/ }))
    expect(await screen.findByText(/Respondida por Ana Exemplo/)).toBeTruthy()
    await userEvent.click(screen.getByRole('button', { name: /^Excluir/ }))
    await userEvent.click(screen.getByRole('button', { name: 'Sim, excluir' }))
    expect(await screen.findByText('Nenhuma mensagem ainda.')).toBeTruthy()
  })
})
