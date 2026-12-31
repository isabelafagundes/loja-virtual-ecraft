import { beforeEach, describe, expect, it, vi } from 'vitest'
import { Falha } from '../../domain/falha'
import { AberturaState } from './abertura.state'
import { CookiesState } from './cookies.state'
import { RecursoState } from './recurso.state'

describe('AberturaState', () => {
  it('abre, fecha e não avisa à toa', () => {
    const state = new AberturaState()
    const ouvinte = vi.fn()
    state.assinar(ouvinte)
    state.fechar()
    expect(ouvinte).not.toHaveBeenCalled()
    state.alternar()
    expect(state.atual()).toBe(true)
    state.alternar()
    expect(state.atual()).toBe(false)
  })
})

describe('CookiesState', () => {
  beforeEach(() => { localStorage.clear() })
  const novo = () => new CookiesState(() => localStorage)

  it('pergunta uma vez, lembra a recusa e deixa mudar de ideia', () => {
    const state = novo()
    expect(state.atual()).toBe('perguntar')
    state.escolher('essenciais')
    expect(novo().atual()).toBe('essenciais')
    state.perguntarDeNovo()
    expect(state.atual()).toBe('perguntar')
    expect(novo().atual()).toBe('essenciais')
  })

  it('ignora um valor estranho', () => {
    localStorage.setItem('ecraft-cookies', 'sim')
    expect(novo().atual()).toBe('perguntar')
  })
})

describe('RecursoState', () => {
  const pronto = (dado: string) => ({ situacao: 'pronto', dado })

  it('passa de carregando para pronto', async () => {
    const state = new RecursoState<string>()
    const espera = state.carregar('a', () => Promise.resolve('A'))
    expect(state.para('a').situacao).toBe('carregando')
    await espera
    expect(state.para('a')).toEqual(pronto('A'))
    expect(state.para('b').situacao).toBe('carregando')
  })

  it('ignora a resposta atrasada da página anterior', async () => {
    const state = new RecursoState<string>()
    let soltar: (dado: string) => void = () => {}
    const lenta = state.carregar('a', () => new Promise((resolver) => { soltar = resolver }))
    await state.carregar('b', () => Promise.resolve('B'))
    soltar('A')
    await lenta
    expect(state.para('b')).toEqual(pronto('B'))
  })

  it('mantém o que já aparece enquanto atualiza e se a conexão cair', async () => {
    const state = new RecursoState<string>()
    await state.carregar('a', () => Promise.resolve('A'))
    const espera = state.carregar('a', () => Promise.reject(new Falha('SEM_CONEXAO', 'x')))
    expect(state.para('a')).toEqual(pronto('A'))
    await espera
    expect(state.para('a')).toEqual(pronto('A'))
  })

  it('troca o que aparece quando a página deixou de existir', async () => {
    const state = new RecursoState<string>()
    await state.carregar('a', () => Promise.resolve('A'))
    await state.carregar('a', () => Promise.reject(new Falha('PRODUTO_NAO_ENCONTRADO', 'x')))
    expect(state.para('a').situacao).toBe('falhou')
  })

  it('continua mostrando a lista enquanto só o filtro muda', async () => {
    const state = new RecursoState<string>()
    await state.carregar('a?preco=1', () => Promise.resolve('A1'), 'a')
    expect(state.para('a?preco=2', 'a')).toEqual({ situacao: 'carregando', anterior: 'A1' })
    expect(state.para('b', 'b')).toEqual({ situacao: 'carregando' })
    const espera = state.carregar('a?preco=2', () => Promise.resolve('A2'), 'a')
    expect(state.para('a?preco=2', 'a')).toEqual({ situacao: 'carregando', anterior: 'A1' })
    await espera
    expect(state.para('a?preco=2', 'a')).toEqual(pronto('A2'))
  })

  it('tentar de novo depois de uma falha volta a carregar', async () => {
    const state = new RecursoState<string>()
    await state.carregar('a', () => Promise.reject(new Falha('SEM_CONEXAO', 'x')))
    const espera = state.carregar('a', () => Promise.resolve('A'))
    expect(state.para('a').situacao).toBe('carregando')
    await espera
    expect(state.para('a')).toEqual(pronto('A'))
  })

  it('esconde um erro inesperado', async () => {
    const state = new RecursoState<string>()
    await state.carregar('a', () => Promise.reject(new TypeError('interno')))
    expect(state.para('a')).toMatchObject({ falha: { codigo: 'FALHA_INTERNA' } })
  })
})
