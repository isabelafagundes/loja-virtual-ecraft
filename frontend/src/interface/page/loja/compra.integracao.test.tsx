import { act, cleanup, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { Falha } from '../../../domain/falha'
import { detalhe } from '../../../infrastructure/service/mock/catalogo'
import { abrir } from './abrir.apoio'

const opcao = detalhe.opcoes.find(({ disponivel }) => disponivel > 1)
const sku = opcao?.sku ?? ''
const campo = (nome: string | RegExp) => screen.getByRole<HTMLInputElement>('textbox', { name: nome })
const comCarrinho = (cep = '') => { localStorage.setItem('ecraft-carrinho', JSON.stringify({ itens: [{ sku, quantidade: 1, precoVistoCentavos: opcao?.precoCentavos }], cep, servico: '' })) }

async function preencherDados() {
  await screen.findByRole('heading', { name: 'Seus dados' })
  await userEvent.type(campo('Nome completo'), 'Maria Exemplo')
  await userEvent.type(campo('E-mail'), 'maria@exemplo.com')
  await userEvent.type(campo('Celular com DDD'), '11900000000')
  await userEvent.type(campo('CPF'), '12345678909')
  await userEvent.click(screen.getByRole('button', { name: 'Continuar para a entrega' }))
  await screen.findByRole('heading', { name: 'Onde vamos entregar?' })
}

async function irAteARevisao() {
  await preencherDados()
  await userEvent.type(campo('CEP'), '01001000')
  await waitFor(() => { expect(document.activeElement).toBe(campo('Número')) })
  await userEvent.type(campo('Número'), '10')
  await screen.findByRole('radio', { name: /econômica/ })
  await userEvent.click(screen.getByRole('button', { name: 'Continuar para a revisão' }))
  await screen.findByRole('heading', { name: 'Confira o seu pedido' })
}

describe('compra em 3 passos', () => {
  beforeEach(() => { localStorage.clear(); sessionStorage.clear() })
  afterEach(cleanup)

  it('vai dos dados ao pedido e esvazia o carrinho', async () => {
    comCarrinho()
    const { modulo, router } = abrir('/compra')
    await irAteARevisao()
    expect(screen.getByText(/Praça da Sé, 10/)).toBeTruthy()
    await userEvent.click(screen.getByRole('button', { name: 'Ir para o pagamento' }))
    expect(await screen.findByRole('heading', { name: 'Como você quer pagar?' })).toBeTruthy()
    expect(router.state.location.pathname).toMatch(/^\/pagamento-simulado\/pedido-/)
    await waitFor(() => { expect(modulo.carrinho.atual().itens).toEqual([]) })
    expect(sessionStorage.getItem('ecraft-compra')).not.toContain('maria')

    await act(() => router.navigate('/compra'))
    expect((await screen.findByRole('link', { name: 'Ver meu pedido' })).getAttribute('href')).toMatch(/^\/pedido\/pedido-/)
  })

  it('aponta cada campo errado e põe o foco no primeiro', async () => {
    comCarrinho()
    abrir('/compra')
    await screen.findByRole('heading', { name: 'Seus dados' })
    await userEvent.type(campo('Nome completo'), 'Maria Exemplo')
    await userEvent.type(campo('CPF'), '11111111111')
    await userEvent.click(screen.getByRole('button', { name: 'Continuar para a entrega' }))
    expect(screen.getByText('Confira o CPF: algum número parece errado.')).toBeTruthy()
    expect(campo('CPF').getAttribute('aria-invalid')).toBe('true')
    expect(campo('Nome completo').getAttribute('aria-invalid')).toBeNull()
    await waitFor(() => { expect(document.activeElement).toBe(campo('E-mail')) })
    await userEvent.type(campo('E-mail'), 'm')
    expect(campo('E-mail').getAttribute('aria-invalid')).toBeNull()
  })

  it('quem pula passos volta para o que falta', async () => {
    comCarrinho()
    const { router } = abrir('/compra/revisao')
    expect(await screen.findByRole('heading', { name: 'Seus dados' })).toBeTruthy()
    expect(router.state.location.pathname).toBe('/compra')
    await preencherDados()
    await act(() => router.navigate('/compra/revisao'))
    expect(await screen.findByRole('heading', { name: 'Onde vamos entregar?' })).toBeTruthy()
  })

  it('sem produtos, mostra o caminho para a loja', async () => {
    abrir('/compra')
    expect(await screen.findByRole('heading', { name: 'Seu carrinho está vazio' })).toBeTruthy()
    expect(screen.queryByRole('link', { name: 'Ver meu pedido' })).toBeNull()
  })

  it('usa o CEP do carrinho e deixa escrever quando o serviço cai', async () => {
    comCarrinho('01001-000')
    abrir('/compra')
    await preencherDados()
    expect(await screen.findByDisplayValue('Praça da Sé')).toBeTruthy()
    await userEvent.clear(campo('CEP'))
    await userEvent.type(campo('CEP'), '88888888')
    expect(await screen.findByText(/Não deu para buscar o endereço agora/)).toBeTruthy()
    await userEvent.clear(campo('Rua'))
    await userEvent.type(campo('Rua'), 'Rua das Flores')
    expect(campo('Rua').value).toBe('Rua das Flores')
    await userEvent.clear(campo('CEP'))
    await userEvent.type(campo('CEP'), '99999999')
    expect(await screen.findByText(/Não achamos esse CEP/)).toBeTruthy()
  })

  it('a resposta atrasada de um CEP não troca o endereço do outro', async () => {
    comCarrinho()
    const { modulo } = abrir('/compra')
    await preencherDados()
    let responder: (local: { rua: string; bairro: string; cidade: string; estado: string }) => void = () => {}
    vi.spyOn(modulo.compraService, 'buscarCep').mockImplementationOnce(() => new Promise((pronto) => { responder = pronto }))
    await userEvent.type(campo('CEP'), '18150000')
    await userEvent.clear(campo('CEP'))
    await userEvent.type(campo('CEP'), '01001000')
    await screen.findByDisplayValue('Praça da Sé')
    act(() => { responder({ rua: 'Rua velha', bairro: 'x', cidade: 'x', estado: 'SP' }) })
    expect(campo('Rua').value).toBe('Praça da Sé')
  })

  it('se algo mudou, avisa, recalcula e continua na revisão', async () => {
    comCarrinho()
    const { modulo } = abrir('/compra')
    await irAteARevisao()
    const comprar = vi.spyOn(modulo.compraService, 'comprar').mockRejectedValueOnce(new Falha('COMPRA_MUDOU', 'Algo mudou na loja enquanto você comprava.'))
    const calcular = vi.spyOn(modulo.carrinhoService, 'calcular')
    await userEvent.click(screen.getByRole('button', { name: 'Ir para o pagamento' }))
    const aviso = await screen.findByText('Algo mudou na loja enquanto você comprava.')
    await waitFor(() => { expect(document.activeElement).toBe(aviso.parentElement) })
    expect(calcular).toHaveBeenCalled()
    expect(modulo.carrinho.atual().itens).toHaveLength(1)
    // Tentar de novo manda a mesma chave: se o primeiro envio chegou, não nasce outro pedido.
    comprar.mockRejectedValueOnce(new Falha('SEM_CONEXAO', 'Sem internet.'))
    await waitFor(() => { expect(screen.getByRole<HTMLButtonElement>('button', { name: 'Ir para o pagamento' }).disabled).toBe(false) })
    await userEvent.click(screen.getByRole('button', { name: 'Ir para o pagamento' }))
    await screen.findByText('Sem internet.')
    expect(comprar.mock.calls[0]?.[0].chave).toBe(comprar.mock.calls[1]?.[0].chave)
  })

  it('se a página de pagamento não abrir, o pedido mostra como tentar de novo', async () => {
    comCarrinho()
    const { modulo } = abrir('/compra')
    await irAteARevisao()
    const iniciar = vi.spyOn(modulo.compraService, 'iniciarPagamento').mockRejectedValueOnce(new Falha('PAGAMENTO_INDISPONIVEL', 'A página de pagamento não abriu.'))
    await userEvent.click(screen.getByRole('button', { name: 'Ir para o pagamento' }))
    expect(await screen.findByRole('heading', { name: 'Falta pagar o pedido' })).toBeTruthy()
    iniciar.mockRejectedValueOnce(new Falha('PAGAMENTO_INDISPONIVEL', 'A página de pagamento não abriu.'))
    await userEvent.click(screen.getByRole('button', { name: 'Pagar agora' }))
    expect(await screen.findByText('A página de pagamento não abriu.')).toBeTruthy()
    await userEvent.click(screen.getByRole('button', { name: 'Pagar agora' }))
    expect(await screen.findByRole('heading', { name: 'Como você quer pagar?' })).toBeTruthy()
  })

  it('campo recusado pelo servidor volta para o passo certo', async () => {
    comCarrinho()
    const { modulo } = abrir('/compra')
    await irAteARevisao()
    vi.spyOn(modulo.compraService, 'comprar').mockRejectedValueOnce(new Falha('DADO_ERRADO', 'Confira o e-mail.', 'email'))
    await userEvent.click(screen.getByRole('button', { name: 'Ir para o pagamento' }))
    expect(await screen.findByText('Confira o e-mail.')).toBeTruthy()
    expect(campo('E-mail').getAttribute('aria-invalid')).toBe('true')
  })

  it('pedido que não existe', async () => {
    abrir('/pedido/nada')
    expect(await screen.findByText(/Não achamos esse pedido/)).toBeTruthy()
  })
})
