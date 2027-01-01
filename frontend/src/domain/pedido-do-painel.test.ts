import { describe, expect, it } from 'vitest'
import { conferirDevolucao } from './pedido-do-painel'

describe('devolução digitada', () => {
  it.each([
    [{ tudo: true, valor: '', motivo: 'Desistiu' }, 4670, []],
    [{ tudo: false, valor: '10,5', motivo: 'Desistiu' }, 1050, []],
    [{ tudo: false, valor: '46,70', motivo: 'Desistiu' }, 4670, []],
    [{ tudo: false, valor: '46,71', motivo: 'Desistiu' }, 4671, ['valor']],
    [{ tudo: false, valor: '0', motivo: ' ' }, 0, ['valor', 'motivo']],
    [{ tudo: false, valor: 'dez', motivo: 'x' }, 0, ['valor']],
  ])('%o', (digitada, centavos, campos) => {
    const obtido = conferirDevolucao(digitada, 4670)
    expect(obtido.centavos).toBe(centavos)
    expect(Object.keys(obtido.erros)).toEqual(campos)
  })
})
