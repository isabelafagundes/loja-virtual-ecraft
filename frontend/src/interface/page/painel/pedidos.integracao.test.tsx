import { cleanup, screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, beforeEach, describe, expect, it } from 'vitest'
import type { PedidoDoPainel } from '../../../domain/pedido-do-painel'
import { ContaMockService } from '../../../infrastructure/service/mock/conta-mock.service'
import { PainelMockService } from '../../../infrastructure/service/mock/painel-mock.service'
import { abrir } from '../loja/abrir.apoio'

const botao = (nome: string | RegExp) => screen.findByRole('button', { name: nome })
const apertar = async (nome: string | RegExp) => { await userEvent.click(await botao(nome)) }
const campo = (nome: string | RegExp) => screen.findByRole<HTMLInputElement>('textbox', { name: nome })
const linhaDe = (titulo: string) => within(screen.getByRole('table', { name: titulo }))

function painel(endereco: string, mudanca: Partial<PedidoDoPainel> = {}) {
  const painelService = new PainelMockService()
  painelService.pedidos = painelService.pedidos.map((pedido) => ({ ...pedido, ...mudanca }))
  return { painelService, ...abrir(endereco, { contaService: ContaMockService.comAna(), painelService }) }
}

beforeEach(() => { localStorage.clear(); sessionStorage.clear() })
afterEach(cleanup)

describe('pedidos no painel', () => {
  it('filtra, vai para os mais antigos e abre o pedido', async () => {
    const { painelService, router } = painel('/painel')
    const [base] = painelService.pedidos
    if (!base) throw new Error('sem pedido')
    painelService.pedidos = [1004, 1003, 1002, 1001].map((numero) => ({ ...base, numero, situacao: numero === 1003 ? 'enviado' : 'pago' }))
    await userEvent.click(await screen.findByRole('link', { name: 'Pedidos' }))
    await screen.findByRole('link', { name: '1004' })
    expect(screen.queryByRole('link', { name: '1002' })).toBeNull()
    await userEvent.click(screen.getByRole('link', { name: 'Ver mais antigos' }))
    await userEvent.click(await screen.findByRole('link', { name: 'Voltar para os mais novos' }))
    await screen.findByRole('link', { name: '1004' })
    await userEvent.selectOptions(screen.getByRole('combobox', { name: 'Situação' }), 'Enviados')
    await apertar('Procurar')
    await waitFor(() => { expect(screen.queryByRole('link', { name: '1004' })).toBeNull() })
    expect(router.state.location.search).toBe('?situacao=enviado')
    await userEvent.click(screen.getByRole('link', { name: '1003' }))
    await screen.findByRole('heading', { level: 1, name: 'Pedido 1003' })
    expect(screen.getByText('123.456.789-09')).toBeTruthy()
  })

  it('do pago ao entregue, com etiqueta e nota', async () => {
    painel('/painel/pedidos/1001')
    await apertar('Começar a separar')
    await apertar('Marcar como enviado')
    expect(screen.getByText('Escreva o código de rastreio.')).toBeTruthy()
    await apertar('Gerar a etiqueta')
    expect((await screen.findByRole('link', { name: /Imprimir a etiqueta/ })).getAttribute('href')).toBe('/api/painel/pedidos/1001/etiqueta')
    expect((await campo('Código de rastreio')).value).toBe('EXEMPLO1001BR')
    await apertar('Marcar como enviado')
    await apertar('Corrigir o rastreio')
    await userEvent.type(await campo('Código de rastreio'), '2')
    await apertar('Salvar o rastreio')
    expect(await screen.findByText('EXEMPLO1001BR2')).toBeTruthy()
    await apertar('Marcar como entregue')
    expect(await screen.findByText('Pronto! O pedido foi entregue.')).toBeTruthy()

    await userEvent.type(await campo('Número da nota'), '123')
    await apertar('Salvar o número')
    expect(await screen.findByText('Número da nota salvo.')).toBeTruthy()
    await userEvent.upload(screen.getByLabelText('Enviar o PDF'), new File(['%PDF-'], 'nota.pdf', { type: 'application/pdf' }))
    expect(await screen.findByRole('link', { name: 'Baixar o PDF da nota' })).toBeTruthy()
  })

  it('devolve uma parte e depois tudo, sempre com confirmação', async () => {
    const { painelService } = painel('/painel/pedidos/1001')
    await apertar('Devolver dinheiro')
    await userEvent.click(screen.getByRole('radio', { name: 'Só uma parte' }))
    await apertar('Continuar')
    expect(screen.getByText('Conte o motivo.')).toBeTruthy()
    await userEvent.type(await campo('Valor em reais'), '10,00')
    await userEvent.type(await campo('Motivo'), 'Veio riscado')
    expect(screen.queryByRole('checkbox')).toBeNull()
    await apertar('Continuar')
    expect(painelService.reembolsosPedidos).toHaveLength(0)
    await apertar(/^Sim, devolver/)
    expect(await screen.findByText(/^Pronto! Devolvemos/)).toBeTruthy()
    expect(linhaDe('Devoluções').getByText('Veio riscado')).toBeTruthy()

    await apertar('Devolver dinheiro')
    await userEvent.type(await campo('Motivo'), 'Desistiu')
    expect(screen.getByRole<HTMLInputElement>('checkbox', { name: /de volta no estoque/ }).checked).toBe(true)
    await apertar('Continuar')
    expect(screen.getByText('Os produtos voltam para o estoque.')).toBeTruthy()
    await apertar(/^Sim, devolver/)
    await waitFor(() => { expect(screen.queryByRole('button', { name: 'Devolver dinheiro' })).toBeNull() })
    expect(screen.getAllByText('Reembolsado').length).toBeGreaterThan(0)
    expect(painelService.reembolsosPedidos.map(({ valorCentavos, voltamPecas }) => [valorCentavos, voltamPecas])).toEqual([[1000, false], [3670, true]])
  })

  it('repete com a mesma chave quando a conexão cai, e mostra o valor novo quando outra pessoa devolveu', async () => {
    const { painelService } = painel('/painel/pedidos/1001', { situacao: 'enviado', proximo: 'entregar' })
    await apertar('Devolver dinheiro')
    await userEvent.type(await campo('Motivo'), 'Extraviou')
    // Já saiu da loja: por padrão, não volta ao estoque.
    expect(screen.getByRole<HTMLInputElement>('checkbox').checked).toBe(false)
    const original = painelService.reembolsar.bind(painelService)
    const chaves: string[] = []
    painelService.reembolsar = (_numero, { chave }) => { chaves.push(chave); return Promise.reject(new Error('caiu')) }
    await apertar('Continuar')
    await apertar(/^Sim, devolver/)
    await screen.findByText(/Algo deu errado/)
    await apertar(/^Sim, devolver/)
    await waitFor(() => { expect(chaves).toHaveLength(2) })
    expect(chaves[0]).toBe(chaves[1])

    painelService.reembolsar = original
    await painelService.reembolsar(1001, { chave: 'outra', pagamento: 'pag-1', valorCentavos: 1000, restanteVistoCentavos: 4670, motivo: 'Bia', voltamPecas: false })
    await apertar(/^Sim, devolver/)
    expect(await screen.findByText(/mudou enquanto você olhava/)).toBeTruthy()
    expect(await botao(/36,70/)).toBeTruthy()
  })

  it.each([
    ['andando', /ainda não tivemos resposta/, 'Em andamento'],
    ['recusado', /não foi aceita/, 'Sem saldo na conta.'],
  ] as const)('conta quando a devolução fica %s', async (resposta, recado, situacao) => {
    const { painelService } = painel('/painel/pedidos/1001')
    painelService.resposta = resposta
    await apertar('Devolver dinheiro')
    await userEvent.type(await campo('Motivo'), 'Desistiu')
    await apertar('Continuar')
    await apertar(/^Sim, devolver/)
    expect(await screen.findByText(recado)).toBeTruthy()
    expect(linhaDe('Devoluções').getByText(situacao)).toBeTruthy()
  })

  it('avisa no início e no pedido que há dinheiro sobrando', async () => {
    painel('/painel', { situacao: 'cancelado', proximo: '', podeTerNota: false, aDevolverCentavos: 4670 })
    const parte = within(await screen.findByRole('region', { name: 'Dinheiro para devolver' }))
    await userEvent.click(parte.getByRole('link', { name: 'Pedido 1001' }))
    expect(await screen.findByText(/^Há .*46,70 para devolver/)).toBeTruthy()
    expect(screen.queryByRole('heading', { name: 'Nota fiscal' })).toBeNull()
    await apertar('Devolver dinheiro')
    expect(screen.queryByRole('checkbox')).toBeNull()
  })
})
