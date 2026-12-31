import { cleanup, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, beforeEach, describe, expect, it } from 'vitest'
import type { LinhaDaPrevia } from '../../../domain/importacao'
import { ContaMockService } from '../../../infrastructure/service/mock/conta-mock.service'
import { PainelMockService } from '../../../infrastructure/service/mock/painel-mock.service'
import { abrir } from '../loja/abrir.apoio'

const linha = (numero: number, mudancas: Partial<LinhaDaPrevia> = {}): LinhaDaPrevia => (
  { numero, codigo: `N-${numero}`, sku: `N-${numero}-1`, nome: `Molde ${numero}`, opcao: '', acao: 'criar', motivo: '', precoCentavos: 1000, saldoAtual: 0, saldo: 3, ...mudancas })

function painel(endereco: string) {
  const painelService = new PainelMockService()
  return { painelService, ...abrir(endereco, { contaService: ContaMockService.comAna(), painelService }) }
}
const escolherPlanilha = async () => { await userEvent.upload(await screen.findByLabelText('Escolher planilha (CSV)'), new File(['x'], 'produtos.csv', { type: 'text/csv' })) }

beforeEach(() => { localStorage.clear(); sessionStorage.clear() })
afterEach(cleanup)

describe('importar produtos', () => {
  it('mostra a prévia, só cria departamento com confirmação e grava', async () => {
    const { painelService } = painel('/painel/importar')
    painelService.departamentosNovos = ['Tecidos']
    painelService.linhas = [linha(2), linha(3, { acao: 'atualizar', saldoAtual: 5 }), linha(4, { acao: 'rejeitar', motivo: 'O departamento Tecidos não existe na loja.' }), linha(5, { acao: 'rejeitar', motivo: 'Escreva o preço.' })]
    await escolherPlanilha()
    expect(await screen.findByText('Prévia de produtos.csv. Nada foi gravado ainda.')).toBeTruthy()
    expect(screen.getByText('de 5 para 3')).toBeTruthy()
    // As linhas com erro vêm antes.
    expect(screen.getAllByRole('row')[1]?.textContent).toContain('O departamento Tecidos não existe')
    expect(screen.getByRole('button', { name: 'Gravar 2 linhas' })).toBeTruthy()
    await userEvent.click(screen.getByRole('checkbox', { name: 'Criar estes departamentos' }))
    await userEvent.click(await screen.findByRole('button', { name: 'Gravar 3 linhas' }))
    expect(await screen.findByText(/As linhas certas foram gravadas/)).toBeTruthy()
    expect(painelService.importacoes).toBe(1)
    expect(screen.getByRole('button', { name: 'Baixar as linhas para corrigir' })).toBeTruthy()
    expect(screen.queryByRole('button', { name: /^Gravar/ })).toBeNull()
  })

  it('se a loja mudou, mostra a prévia nova e não grava', async () => {
    const { painelService } = painel('/painel/importar')
    painelService.linhas = [linha(2, { acao: 'atualizar', saldoAtual: 5 })]
    await escolherPlanilha()
    const gravar = await screen.findByRole('button', { name: 'Gravar 1 linha' })
    painelService.linhas = [linha(2, { acao: 'atualizar', saldoAtual: 4 })]
    await userEvent.click(gravar)
    expect(await screen.findByText(/A loja mudou depois da prévia/)).toBeTruthy()
    expect(screen.getByText('de 4 para 3')).toBeTruthy()
    expect(painelService.importacoes).toBe(0)
  })

  it('mostra 50 linhas e abre o resto se a pessoa pedir', async () => {
    const { painelService } = painel('/painel/importar')
    painelService.linhas = Array.from({ length: 60 }, (_, posicao) => linha(posicao + 2))
    await escolherPlanilha()
    await userEvent.click(await screen.findByRole('button', { name: 'Mostrar todas as 60 linhas' }))
    expect(screen.getAllByRole('row')).toHaveLength(61)
  })
})

describe('fotos pelo código', () => {
  it('liga ao produto, avisa as sem dono e publica', async () => {
    const { painelService } = painel('/painel/fotos')
    const [cisnes] = painelService.produtos
    if (!cisnes) throw new Error('sem produto')
    painelService.produtos = [{ ...cisnes, produto: { ...cisnes.produto, situacao: 'rascunho', fotos: [] }, pendencias: ['pelo menos uma foto'] }]
    const foto = (nome: string, type = 'image/jpeg') => new File(['x'], nome, { type })
    await userEvent.upload(await screen.findByLabelText('Escolher fotos'), [foto('ST-1_2.jpg'), foto('ST-1.jpg'), foto('outra.jpg')])
    expect(await screen.findByText('2 fotos enviadas.')).toBeTruthy()
    expect(screen.getByText('outra.jpg: nenhum produto tem este código.')).toBeTruthy()
    expect(painelService.produtos[0]?.produto.fotos.map(({ arquivo }) => arquivo)).toEqual(['ST-1.jpg', 'ST-1_2.jpg'])
    await userEvent.click(screen.getByRole('button', { name: 'Publicar 1 produto' }))
    expect(await screen.findByText('1 produto está na loja.')).toBeTruthy()
    expect(painelService.produtos[0]?.produto.situacao).toBe('publicado')
  })
})
