import { cleanup, screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { Falha } from '../../../domain/falha'
import { detalhe, produtos } from '../../../infrastructure/service/mock/catalogo'
import { ContaMockService } from '../../../infrastructure/service/mock/conta-mock.service'
import { abrir } from '../loja/abrir.apoio'

const titulo = (nome: string | RegExp) => screen.findByRole('heading', { level: 1, name: nome })
const clicar = async (papel: 'button' | 'link', nome: string | RegExp) => userEvent.click(await screen.findByRole(papel, { name: nome }))
const casa = { id: '1', cep: '01001000', rua: 'Praça da Sé', numero: '10', complemento: '', bairro: 'Sé', cidade: 'São Paulo', estado: 'SP', principal: true }

beforeEach(() => { localStorage.clear(); sessionStorage.clear() })
afterEach(cleanup)

describe('minha conta', () => {
  it('mostra os pedidos e avisa quando não há nenhum', async () => {
    const contaService = ContaMockService.comMaria()
    abrir('/conta', { contaService })
    await screen.findByText('Nenhum pedido ainda')
    cleanup()
    const foto = produtos[0]?.foto ?? { arquivo: '', descricao: '' }
    const pedido = { numero: 1001, codigo: 'abc', situacao: 'enviado', criadoEm: '2026-12-27T12:00:00Z', totalCentavos: 4670, pagamento: null, pecas: 2, foto } as const
    contaService.pedidos = [pedido, { ...pedido, numero: 1002, codigo: 'def', situacao: 'aguardando-pagamento', pagamento: { forma: 'cartao', situacao: 'recusado' } }]
    abrir('/conta', { contaService })
    const linha = await screen.findByRole('link', { name: /Pedido 1001/ })
    expect(linha.getAttribute('href')).toBe('/pedido/abc')
    expect(within(linha).getByText('Enviado')).toBeTruthy()
    expect(screen.getByText('Pagamento não aprovado')).toBeTruthy()
  })

  it('muda os dados e mostra o erro no campo', async () => {
    const contaService = ContaMockService.comMaria()
    abrir('/conta/dados', { contaService })
    const nome = await screen.findByRole('textbox', { name: 'Nome completo' })
    await userEvent.clear(nome)
    await userEvent.type(nome, 'Joana')
    await clicar('button', 'Salvar')
    expect(screen.getByText('Escreva seu nome e sobrenome.')).toBeTruthy()
    expect(document.activeElement).toBe(nome)
    await userEvent.type(nome, ' Exemplo')
    vi.spyOn(contaService, 'mudarDados').mockRejectedValueOnce(new Falha('DADO_ERRADO', 'Nome estranho.', 'nome'))
    await clicar('button', 'Salvar')
    expect(await screen.findByText('Nome estranho.')).toBeTruthy()
    await clicar('button', 'Salvar')
    await titulo('Olá, Joana!')
  })

  it('adiciona um endereço pelo CEP, muda e apaga', async () => {
    const contaService = ContaMockService.comMaria()
    abrir('/conta', { contaService })
    await clicar('link', 'Adicionar endereço')
    await userEvent.type(await screen.findByRole('textbox', { name: 'CEP' }), '01001000')
    const numero = screen.getByRole('textbox', { name: 'Número' })
    await waitFor(() => { expect(document.activeElement).toBe(numero) })
    await userEvent.type(numero, '10')
    await clicar('button', 'Salvar')
    await clicar('link', /^Mudar o endereço/)
    await clicar('button', 'Apagar este endereço')
    await screen.findByText(/Guarde seu endereço/)
    expect(contaService.enderecos).toEqual([])
  })

  it('só exclui depois de explicar, e limpa este navegador', async () => {
    const { modulo } = abrir('/conta', { contaService: ContaMockService.comMaria([{ sku: 'ST-1-20', quantidade: 1 }]) })
    await clicar('link', 'Excluir minha conta')
    await titulo('Excluir minha conta')
    expect(screen.getByText(/A lei nos obriga/)).toBeTruthy()
    await clicar('button', 'Excluir para sempre')
    await titulo('Sua conta foi excluída')
    expect(modulo.sessao.atual().entrou).toBe(false)
    expect(modulo.carrinho.atual().itens).toEqual([])
  })
})

describe('favoritos', () => {
  it('sem conta, entra e o produto volta favoritado', async () => {
    const { router } = abrir(`/produto/${detalhe.endereco}`)
    await clicar('button', `Favoritar: ${detalhe.nome}`)
    await screen.findByText(/Para guardar seus favoritos/)
    await clicar('button', 'Entrar com o Google')
    await clicar('button', 'Continuar')
    expect((await screen.findByRole('button', { name: `Favoritado: ${detalhe.nome}` })).getAttribute('aria-pressed')).toBe('true')
    expect(router.state.location.pathname).toBe(`/produto/${detalhe.endereco}`)
  })

  it('desfaz o coração se não deu para guardar', async () => {
    const contaService = ContaMockService.comMaria()
    vi.spyOn(contaService, 'favoritar').mockRejectedValue(new Falha('SEM_CONEXAO', 'A conexão caiu.'))
    const { modulo } = abrir(`/produto/${detalhe.endereco}`, { contaService })
    await waitFor(() => { expect(modulo.sessao.atual().entrou).toBe(true) })
    await clicar('button', `Favoritar: ${detalhe.nome}`)
    expect(await screen.findByText('A conexão caiu.')).toBeTruthy()
    expect(screen.getByRole('button', { name: `Favoritar: ${detalhe.nome}` })).toBeTruthy()
  })

  it('a página pede para entrar, mostra o vazio e a lista', async () => {
    abrir('/favoritos')
    await titulo('Entre para ver seus favoritos')
    cleanup()
    const contaService = ContaMockService.comMaria()
    abrir('/favoritos', { contaService })
    await titulo('Você ainda não tem favoritos')
    cleanup()
    await contaService.favoritar('cisnes')
    abrir('/favoritos', { contaService })
    await titulo('Seus favoritos')
    await clicar('button', /^Favoritado: Stencil Cisnes/)
    // Continua na tela, para dar tempo de voltar atrás.
    expect(await screen.findByRole('button', { name: /^Favoritar: Stencil Cisnes/ })).toBeTruthy()
    expect(contaService.sessao.favoritos).toEqual([])
  })
})

it('a compra já vem com os dados e o endereço da conta', async () => {
  const contaService = ContaMockService.comMaria([{ sku: 'ST-1-20', quantidade: 1 }])
  contaService.telefone = '11900000000'
  contaService.enderecos = [casa, { ...casa, id: '2', numero: '20', principal: false }]
  abrir('/compra', { contaService })
  await waitFor(() => { expect(screen.getByRole<HTMLInputElement>('textbox', { name: 'Celular com DDD' }).value).toBe('(11) 90000-0000') })
  await userEvent.type(screen.getByRole('textbox', { name: 'CPF' }), '12345678909')
  await clicar('button', /^Continuar/)
  await titulo('Onde vamos entregar?')
  const numero = () => screen.getByRole<HTMLInputElement>('textbox', { name: 'Número' }).value
  await waitFor(() => { expect(numero()).toBe('10') })
  await clicar('radio' as 'button', /Praça da Sé, 20/)
  expect(numero()).toBe('20')
})
