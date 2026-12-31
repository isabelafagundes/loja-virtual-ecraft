// @vitest-environment node
import { describe, expect, it } from 'vitest'
import { Cor } from './cor'
import { cores } from './cores'
import { variaveisDoTema } from './tema'

describe('tema', () => {
  it('gera as variáveis usadas no CSS', () => {
    expect(variaveisDoTema(0)).toMatchObject({
      '--azul': 'oklch(0.45 0.18 262)', '--e1': '0.25rem', '--e9': '6rem', '--texto-base': '17px', '--zoom': '1',
    })
    expect(variaveisDoTema(2)['--zoom']).toBe('1.3')
  })
})

describe('contraste', () => {
  it('segue a conta da WCAG', () => {
    expect(new Cor(1, 0, 0).contraste(new Cor(0, 0, 0))).toBeCloseTo(21, 1)
    expect(cores.azul.contraste(cores.azul)).toBe(1)
  })

  it.each([
    ['tinta', 'papel', 7], ['tinta', 'branco', 7], ['tinta-2', 'papel', 4.5], ['tinta', 'ambar', 7],
    ['azul', 'papel', 4.5], ['branco', 'azul', 4.5], ['branco', 'azul-escuro', 7],
    ['azul-escuro', 'azul-100', 4.5], ['verde', 'branco', 4.5], ['erro', 'branco', 4.5],
  ] as const)('%s sobre %s tem ao menos %d', (texto, fundo, minimo) => {
    expect(cores[texto].contraste(cores[fundo])).toBeGreaterThanOrEqual(minimo)
  })
})
