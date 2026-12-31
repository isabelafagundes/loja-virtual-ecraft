// @vitest-environment node
import { describe, expect, it, vi } from 'vitest'
import { CarrinhoState, contarPecas } from './carrinho.state'

function memoria(inicial?: string): Storage {
  const dados = new Map(inicial === undefined ? [] : [['ecraft-carrinho', inicial]])
  return { getItem: (chave: string) => dados.get(chave) ?? null, setItem: (chave: string, valor: string) => { dados.set(chave, valor) } } as unknown as Storage
}
const abrir = (armazenamento = memoria()) => new CarrinhoState(() => armazenamento)
const quantidades = (state: CarrinhoState) => state.atual().itens.map(({ sku, quantidade }) => [sku, quantidade])

describe('CarrinhoState', () => {
  it('não passa do estoque, contando o que já estava lá', () => {
    const state = abrir()
    expect(state.adicionar('A', 3, 5, 100)).toBe(3)
    expect(state.adicionar('a', 3, 5, 120)).toBe(2)
    expect(state.adicionar('A', 1, 5, 120)).toBe(0)
    expect(state.adicionar('B', 1, 0, 100)).toBe(0)
    expect(quantidades(state)).toEqual([['a', 5]])
    expect(state.atual().itens[0]?.precoVistoCentavos).toBe(120)
    expect(contarPecas(state.atual())).toBe(5)
  })

  it('recusa produtos diferentes demais, mas ainda soma nos que já estão', () => {
    const state = abrir()
    for (let numero = 0; numero < 50; numero++) state.adicionar(`P${numero}`, 1, 9, 100)
    expect(state.adicionar('OUTRO', 1, 9, 100)).toBe('cheio')
    expect(state.adicionar('P3', 1, 9, 100)).toBe(1)
  })

  it('remove e devolve no mesmo lugar', () => {
    const state = abrir()
    for (const sku of ['A', 'B', 'C']) state.adicionar(sku, 2, 9, 100)
    const removido = state.remover('B')
    expect(quantidades(state)).toEqual([['A', 2], ['C', 2]])
    if (removido) { state.devolver(removido); state.devolver(removido) }
    expect(quantidades(state)).toEqual([['A', 2], ['B', 2], ['C', 2]])
    expect(state.remover('X')).toBeUndefined()
  })

  it('muda a quantidade só dentro do possível', () => {
    const state = abrir()
    state.adicionar('A', 2, 9, 100)
    for (const errada of [0, -1, 1000]) state.mudarQuantidade('A', errada)
    expect(quantidades(state)).toEqual([['A', 2]])
    state.mudarQuantidade('A', 4)
    expect(quantidades(state)).toEqual([['A', 4]])
  })

  it('aceitar as mudanças ajusta preço e quantidade, e não mexe no esgotado', () => {
    const state = abrir()
    state.adicionar('A', 5, 9, 100)
    state.adicionar('B', 2, 9, 100)
    state.aceitarMudancas([{ sku: 'a', quantidade: 3, precoCentavos: 150 }, { sku: 'B', quantidade: 0, precoCentavos: 200 }])
    expect(state.atual().itens).toEqual([{ sku: 'A', quantidade: 3, precoVistoCentavos: 150 }, { sku: 'B', quantidade: 2, precoVistoCentavos: 100 }])
  })

  it('continua depois de recarregar e entre abas', () => {
    const armazenamento = memoria()
    const [uma, outra] = [abrir(armazenamento), abrir(armazenamento)]
    uma.adicionar('A', 1, 9, 100)
    outra.adicionar('B', 1, 9, 100)
    const avisar = vi.fn()
    uma.assinar(avisar)
    uma.reler()
    uma.reler()
    expect(avisar).toHaveBeenCalledTimes(1)
    expect(quantidades(uma)).toEqual([['A', 1], ['B', 1]])
    uma.informarCep('01001-000')
    uma.escolherServico('rapida')
    expect(abrir(armazenamento).atual()).toMatchObject({ cep: '01001-000', servico: 'rapida', itens: [{ sku: 'A' }, { sku: 'B' }] })
  })

  it('descarta o que não faz sentido', () => {
    for (const texto of ['', '{', 'null', '[]', '{"itens":3}']) expect(abrir(memoria(texto)).atual().itens).toEqual([])
    const misturado = JSON.stringify({ itens: [null, 1, { sku: 'A' }, { sku: 'B', quantidade: -1, precoVistoCentavos: 1 }, { sku: 'C', quantidade: 1, precoVistoCentavos: 1 }], cep: 5 })
    expect(abrir(memoria(misturado)).atual()).toEqual({ itens: [{ sku: 'C', quantidade: 1, precoVistoCentavos: 1 }], cep: '', servico: '' })
  })

  it('funciona mesmo se o navegador bloquear a gravação', () => {
    const state = new CarrinhoState(() => { throw new Error('bloqueado') })
    state.adicionar('A', 1, 9, 100)
    state.adicionar('B', 1, 9, 100)
    expect(contarPecas(state.atual())).toBe(2)
  })
})
