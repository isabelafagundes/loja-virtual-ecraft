import { cleanup, screen, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { Falha } from '../../../domain/falha'
import { VitrineMockService } from '../../../infrastructure/service/mock/vitrine-mock.service'
import { abrir } from './abrir.apoio'

const vazia = { produtos: [], total: 0, temMais: false, opcoes: { tipos: [], marcas: [], cores: [], tamanhos: [] } }

describe('listagem', () => {
  beforeEach(() => { localStorage.clear() })
  afterEach(cleanup)

  it('lê os filtros do endereço, junta com os novos e volta à primeira página', async () => {
    const vitrineService = new VitrineMockService()
    const listar = vi.spyOn(vitrineService, 'listar')
    const { router } = abrir('/departamento/stencils/baby?preco=20-50&paginas=2', { vitrineService })
    expect(await screen.findByRole('heading', { level: 1, name: 'Baby' })).toBeTruthy()
    expect(listar).toHaveBeenCalledWith({ departamento: 'stencils', sub: 'baby' }, expect.objectContaining({ preco: '20-50', paginas: 2 }))
    await userEvent.click(await screen.findByRole('button', { name: /^Outra/ }))
    await userEvent.selectOptions(screen.getByRole('combobox', { name: 'Ordenar por' }), 'Menor preço')
    expect(router.state.location.search).toBe('?preco=20-50&marca=Outra&ordem=menor')
    expect(listar).toHaveBeenLastCalledWith({ departamento: 'stencils', sub: 'baby' }, { preco: '20-50', marca: 'Outra', cor: '', tamanho: '', ordem: 'menor', paginas: 1 })
    // Trocar o tipo mantém o preço e a ordem.
    const tipos = screen.getByRole('navigation', { name: 'Tipo' })
    expect(within(tipos).getByRole('link', { name: 'Todos' }).getAttribute('href')).toBe('/departamento/stencils?preco=20-50&marca=Outra&ordem=menor')
  })

  it('mostra os selos e abre mais produtos', async () => {
    const { router } = abrir('/produtos')
    expect(await screen.findByText('4 produtos')).toBeTruthy()
    expect(screen.getByText('Novo')).toBeTruthy()
    expect(document.querySelectorAll('article')).toHaveLength(3)
    await userEvent.click(screen.getByRole('button', { name: 'Ver mais produtos' }))
    expect(await screen.findByText('Sem estoque')).toBeTruthy()
    expect(router.state.location.search).toBe('?paginas=2')
    expect(screen.queryByRole('button', { name: 'Ver mais produtos' })).toBeNull()
  })

  it('filtro sem resultado oferece limpar e mantém a ordem', async () => {
    const vitrineService = new VitrineMockService()
    vi.spyOn(vitrineService, 'listar').mockResolvedValueOnce(vazia)
    const { router } = abrir('/saldao?preco=50-&ordem=maior', { vitrineService })
    await userEvent.click(await screen.findByRole('button', { name: 'Limpar filtros' }))
    expect(await screen.findByText('1 produto')).toBeTruthy()
    expect(router.state.location.search).toBe('?ordem=maior')
  })

  it('busca sem resultado sugere departamentos e os mais buscados', async () => {
    abrir('/busca?q=zzz')
    expect(await screen.findByRole('heading', { level: 1, name: 'Não achamos nada para “zzz”' })).toBeTruthy()
    const conteudo = within(screen.getByRole('main'))
    expect((await conteudo.findByRole('link', { name: 'Stencils' })).getAttribute('href')).toBe('/departamento/stencils')
    expect((await conteudo.findByRole('link', { name: 'pincel' })).getAttribute('href')).toBe('/busca?q=pincel')
  })

  it('busca vazia não lista a loja inteira', async () => {
    const vitrineService = new VitrineMockService()
    const listar = vi.spyOn(vitrineService, 'listar')
    abrir('/busca?q=', { vitrineService })
    expect(await screen.findByRole('heading', { name: 'O que você procura?' })).toBeTruthy()
    expect(listar).not.toHaveBeenCalled()
  })

  it('departamento que não existe explica e oferece um caminho', async () => {
    const vitrineService = new VitrineMockService()
    vi.spyOn(vitrineService, 'listar').mockRejectedValue(new Falha('DEPARTAMENTO_NAO_ENCONTRADO', 'Não achamos esse departamento.'))
    abrir('/departamento/x', { vitrineService })
    expect(await screen.findByRole('link', { name: 'Ver produtos' })).toBeTruthy()
    expect(screen.queryByRole('button', { name: 'Tentar de novo' })).toBeNull()
  })

  it('troca de página leva o foco ao conteúdo', async () => {
    abrir('/produtos')
    await userEvent.click(await within(await screen.findByRole('navigation', { name: 'Departamentos' })).findByRole('link', { name: 'Stencils' }))
    expect(await screen.findByRole('heading', { level: 1, name: 'Stencils' })).toBeTruthy()
    expect(document.activeElement?.id).toBe('conteudo')
  })
})
