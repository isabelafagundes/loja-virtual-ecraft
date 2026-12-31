// @vitest-environment node
import { describe, expect, it } from 'vitest'
import { descreverFiltros, escreverFiltros, lerFiltros, semFiltros, temFiltro } from './listagem'

const ler = (texto: string) => lerFiltros(new URLSearchParams(texto))

describe('filtros no endereço', () => {
  it('lê e escreve sem perder nada', () => {
    const filtros = { preco: '20-50', marca: 'Marca & Cia', cor: 'Azul céu', tamanho: '20 x 20 cm', ordem: 'menor', paginas: 3 } as const
    expect(ler(escreverFiltros(filtros).toString())).toEqual(filtros)
  })

  it('sem escolha, o endereço fica limpo', () => {
    expect(escreverFiltros(semFiltros).toString()).toBe('')
    expect(ler('')).toEqual(semFiltros)
  })

  it.each(['preco=1-2', 'preco=toString', 'ordem=pior', 'ordem=constructor', 'paginas=0', 'paginas=-1', 'paginas=1.5', 'paginas=x', 'marca=%20'])('ignora %s', (texto) => {
    expect(ler(texto)).toEqual(semFiltros)
  })

  it('não passa do máximo de páginas', () => { expect(ler('paginas=999').paginas).toBe(50) })
})

it('diz se algo está escondido e descreve a escolha', () => {
  expect(temFiltro(ler('ordem=menor&paginas=2'))).toBe(false)
  expect(temFiltro(ler('cor=Rosa'))).toBe(true)
  expect(descreverFiltros(ler('preco=0-20&cor=Rosa'), 'Baby')).toBe('Baby, Até R$ 20, Rosa')
  expect(descreverFiltros(semFiltros)).toBe('Todos')
})
