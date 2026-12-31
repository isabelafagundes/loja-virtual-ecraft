import { cleanup, screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { ContaMockService } from '../../../infrastructure/service/mock/conta-mock.service'
import { PainelMockService } from '../../../infrastructure/service/mock/painel-mock.service'
import { abrir } from '../loja/abrir.apoio'

const titulo = (nome: string) => screen.findByRole('heading', { level: 1, name: nome })
const campo = (nome: string) => screen.getByRole<HTMLInputElement>('textbox', { name: nome })
const apertar = async (nome: string) => { await userEvent.click(await screen.findByRole('button', { name: nome })) }
const foto = (nome: string, type = 'image/jpeg') => new File(['x'], nome, { type })

function painel(endereco: string) {
  const painelService = new PainelMockService()
  return { painelService, ...abrir(endereco, { contaService: ContaMockService.comAna(), painelService }) }
}

beforeEach(() => { localStorage.clear(); sessionStorage.clear() })
afterEach(cleanup)

describe('produtos no painel', () => {
  it('cadastra, avisa o que falta e publica', async () => {
    const { painelService, router } = painel('/painel/produtos')
    await userEvent.click(await screen.findByRole('link', { name: 'Cadastrar um produto' }))
    await titulo('Novo produto')
    await apertar('Salvar')
    expect(document.activeElement).toBe(campo('Nome'))
    expect(screen.getByText('Escolha pelo menos um departamento.')).toBeTruthy()

    await userEvent.type(campo('Nome'), 'Stencil Sol')
    await userEvent.type(campo('Código do produto'), 'ST-9')
    await userEvent.type(campo('Código (SKU)'), 'ST-9-1')
    await userEvent.type(campo('Preço (R$)'), '24,90')
    await userEvent.type(campo('Quantidade'), '8')
    await userEvent.type(campo('Largura (cm)'), '20,5')
    await userEvent.click(screen.getByRole('checkbox', { name: 'Stencils' }))
    await userEvent.click(screen.getByRole('checkbox', { name: 'Baby' }))
    await apertar('Salvar e publicar')

    // Salvou, mas não publicou: explica o motivo e continua na tela do produto.
    expect(await screen.findByText('Para publicar, falta: pelo menos uma foto.')).toBeTruthy()
    expect(router.state.location.pathname).toBe('/painel/produtos/p2')
    expect(screen.getByText('Pronto! O produto foi salvo.')).toBeTruthy()
    expect(screen.getByText('Rascunho')).toBeTruthy()
    const salvo = (await painelService.obterProduto('p2')).produto
    expect(salvo).toMatchObject({ departamentos: ['stencils'], subdepartamentos: ['stencils/baby'], variacoes: [{ precoCentavos: 2490, larguraMm: 205 }] })

    await userEvent.upload(screen.getByLabelText('Escolher fotos'), [foto('b.jpg'), foto('a.jpg')])
    await userEvent.type(await screen.findByRole('textbox', { name: 'Foto 2' }), 'Sol')
    await apertar('Subir a foto 2')
    await apertar('Salvar e publicar')
    expect(await screen.findByText('Pronto! O produto está na loja.')).toBeTruthy()
    expect((await painelService.obterProduto('p2')).produto).toMatchObject({ situacao: 'publicado', fotos: [{ arquivo: 'a.jpg', descricao: 'Sol' }, { arquivo: 'b.jpg' }] })
  })

  it('mostra a foto recusada e guarda as outras', async () => {
    painel('/painel/produtos/p1')
    await titulo('Stencil Cisnes')
    await userEvent.upload(screen.getByLabelText('Escolher fotos'), [foto('lista.pdf', 'application/pdf'), foto('a.jpg')], { applyAccept: false })
    expect(await screen.findByText(/lista\.pdf: Este arquivo não é uma foto/)).toBeTruthy()
    expect(screen.getByRole('textbox', { name: 'Foto 2' })).toBeTruthy()
  })

  it('avisa quem salva por cima de outra pessoa e não perde o que foi digitado', async () => {
    const { painelService } = painel('/painel/produtos/p1')
    await titulo('Stencil Cisnes')
    await painelService.mudarSituacao('p1', 1, 'arquivado')
    await userEvent.type(campo('Nome'), ' novo')
    await apertar('Salvar na loja')
    expect(await screen.findByText(/Outra pessoa mudou este produto/)).toBeTruthy()
    expect(campo('Nome').value).toBe('Stencil Cisnes novo')
  })

  it('duplica com códigos novos, sem salvar antes da hora', async () => {
    const { painelService } = painel('/painel/produtos/p1')
    await userEvent.click(await screen.findByRole('link', { name: 'Duplicar' }))
    await titulo('Novo produto')
    expect(campo('Código (SKU)').value).toBe('ST-1-20-2')
    expect(painelService.produtos).toHaveLength(1)
    await apertar('Salvar')
    await titulo('Stencil Cisnes (cópia)')
    expect(screen.getByText('Pronto! O produto foi salvo.')).toBeTruthy()
    expect(painelService.produtos).toHaveLength(2)
  })

  it('pergunta antes de sair sem salvar', async () => {
    const pergunta = vi.spyOn(window, 'confirm').mockReturnValueOnce(false).mockReturnValueOnce(true)
    painel('/painel/produtos/p1')
    await titulo('Stencil Cisnes')
    await userEvent.type(campo('Nome'), '!')
    await userEvent.click(screen.getByRole('link', { name: 'Pessoas' }))
    await waitFor(() => { expect(pergunta).toHaveBeenCalledTimes(1) })
    expect(campo('Nome').value).toBe('Stencil Cisnes!')
    await userEvent.click(screen.getByRole('link', { name: 'Pessoas' }))
    await titulo('Quem cuida da loja')
  })

  it('procura por situação', async () => {
    const { router } = painel('/painel/produtos')
    await screen.findByText('1 produto')
    await userEvent.selectOptions(screen.getByRole('combobox', { name: 'Situação' }), 'Arquivado')
    await apertar('Procurar')
    expect(await screen.findByText('Nenhum produto encontrado.')).toBeTruthy()
    expect(router.state.location.search).toBe('?situacao=arquivado')
  })
})

describe('departamentos no painel', () => {
  it('cria com foto e não exclui o que está em uso', async () => {
    const { painelService } = painel('/painel/departamentos')
    await userEvent.click(await screen.findByRole('link', { name: 'Criar um departamento' }))
    await titulo('Novo departamento')
    await userEvent.type(campo('Nome'), 'Tecidos')
    await apertar('Salvar')
    expect(screen.getByText('Escolha uma foto para o departamento.')).toBeTruthy()
    await userEvent.upload(screen.getByLabelText('Escolher a foto'), foto('t.jpg'))
    await screen.findByLabelText('Trocar a foto')
    await apertar('Acrescentar um subdepartamento')
    await userEvent.type(campo('Nome 1'), 'Algodão')
    await apertar('Salvar')
    const linha = await screen.findByRole('row', { name: /Tecidos/ })
    expect(within(linha).getByText('Algodão')).toBeTruthy()
    expect(painelService.departamentos.at(-1)).toMatchObject({ foto: 't.jpg', ordem: 2 })

    await userEvent.click(screen.getByRole('link', { name: 'Stencils' }))
    await titulo('Stencils')
    await apertar('Excluir o departamento')
    await apertar('Sim, excluir Stencils')
    expect(await screen.findByText(/1 produto está em Stencils/)).toBeTruthy()
  })
})
