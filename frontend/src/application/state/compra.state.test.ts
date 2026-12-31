import { beforeEach, describe, expect, it } from 'vitest'
import { CompraState } from './compra.state'

let sorteadas = 0
const novo = () => new CompraState(() => sessionStorage, () => `chave-${++sorteadas}`)

describe('CompraState', () => {
  beforeEach(() => { sessionStorage.clear(); sorteadas = 0 })

  it('lembra o que foi preenchido ao recarregar', () => {
    const compra = novo()
    compra.preencherComprador({ nome: 'Maria Exemplo' })
    compra.preencherDestino({ rua: 'Praça da Sé' }, '01001-000')
    expect(novo().atual()).toMatchObject({ comprador: { nome: 'Maria Exemplo', cpf: '' }, destino: { rua: 'Praça da Sé' }, cepBuscado: '01001-000' })
  })

  it('mantém a chave do mesmo envio e troca quando algo muda', () => {
    const compra = novo()
    const chave = compra.chavePara({ itens: 1 })
    expect(compra.chavePara({ itens: 1 })).toBe(chave)
    expect(novo().chavePara({ itens: 1 })).toBe(chave)
    expect(compra.chavePara({ itens: 2 })).not.toBe(chave)
  })

  it('ao concluir, apaga os dados pessoais', () => {
    const compra = novo()
    compra.preencherComprador({ cpf: '123.456.789-09' })
    compra.concluir('codigo')
    expect(sessionStorage.getItem('ecraft-compra')).not.toContain('123')
    expect(novo().atual().ultimoPedido).toBe('codigo')
  })

  it.each(['{', 'null', '[]', '{"comprador":5,"chave":{}}'])('ignora o que foi estragado: %s', (texto) => {
    sessionStorage.setItem('ecraft-compra', texto)
    expect(novo().atual()).toMatchObject({ comprador: { nome: '' }, destino: { rua: '' }, chave: '' })
  })
})
