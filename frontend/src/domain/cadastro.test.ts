import { describe, expect, it } from 'vitest'
import { abrirCadastro, acrescentarOpcao, campoDaOpcao, conferirCadastro, fecharCadastro, lerNumero, marcarDepartamento, moverItem, produtoVazio, tirarOpcao } from './cadastro'

describe('cadastro de produto', () => {
  it.each([
    ['24,90', 2, 2490], ['24,9', 2, 2490], ['24', 2, 2400], ['24.90', 2, 2490], ['R$ 1.234,56', 2, 123456], ['1.234', 2, 123400], ['20,5', 1, 205], ['50', 0, 50],
    ['0,07', 2, 7], ['24,905', 2, null], ['1.23,4', 2, null], ['abc', 2, null], ['-5', 2, null], ['', 2, null], ['1,5', 0, null],
  ])('lê %s com %i casas', (texto, casas, esperado) => { expect(lerNumero(texto, casas)).toBe(esperado) })

  it('abrir e fechar não muda o produto', () => {
    const variacoes = [{ sku: 'A-1', opcao: '20', precoCentavos: 1905, pesoGramas: 50, larguraMm: 205, alturaMm: 5, comprimentoMm: 1000, principal: true }]
    const produto = { ...produtoVazio.produto, id: 'p1', variacoes }
    expect(fecharCadastro(abrirCadastro({ ...produtoVazio, produto }))).toEqual({ produto, quantidades: {} })
  })

  it('aponta cada campo que falta', () => {
    const cadastro = abrirCadastro(produtoVazio)
    expect(Object.keys(conferirCadastro(cadastro))).toEqual(['nome', 'codigo', 'departamentos', campoDaOpcao(0, 'sku'), campoDaOpcao(0, 'preco')])
    const duas = acrescentarOpcao(cadastro.opcoes)
    expect(conferirCadastro({ ...cadastro, opcoes: duas })).toMatchObject({ rotuloOpcao: expect.any(String) as string, [campoDaOpcao(1, 'opcao')]: expect.any(String) as string })
  })

  it('a nova opção repete as medidas e a escolhida nunca some', () => {
    const [primeira] = abrirCadastro(produtoVazio).opcoes
    if (!primeira) throw new Error('sem opção')
    const duas = acrescentarOpcao([{ ...primeira, sku: 'A', peso: '50', salva: true }])
    expect(duas[1]).toMatchObject({ chave: 1, sku: '', peso: '50', salva: false, principal: false })
    expect(tirarOpcao(duas, 0)).toMatchObject([{ chave: 1, principal: true }])
  })

  it('tirar o departamento tira os subdepartamentos', () => {
    const cadastro = { ...abrirCadastro(produtoVazio), departamentos: ['a', 'b'], subdepartamentos: ['a/x', 'b/y'] }
    expect(marcarDepartamento(cadastro, 'a', false)).toMatchObject({ departamentos: ['b'], subdepartamentos: ['b/y'] })
    expect(moverItem([1, 2, 3], 2, 0)).toEqual([3, 1, 2])
  })
})
