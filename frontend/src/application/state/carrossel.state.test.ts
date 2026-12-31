// @vitest-environment node
import { expect, it } from 'vitest'
import { CarrosselState } from './carrossel.state'

it('dá a volta nos dois sentidos', () => {
  const state = new CarrosselState(3, false)
  state.mover(-1)
  expect(state.atual().posicao).toBe(2)
  state.mover(1)
  expect(state.atual().posicao).toBe(0)
})

it('pausa, continua e guarda a posição', () => {
  const state = new CarrosselState(3, false)
  state.irPara(1)
  state.alternarPausa()
  expect(state.atual()).toEqual({ posicao: 1, pausado: true })
  state.alternarPausa()
  expect(state.atual().pausado).toBe(false)
})

it('começa parado com menos movimento ou com um banner só', () => {
  expect(new CarrosselState(3, true).atual().pausado).toBe(true)
  expect(new CarrosselState(1, false).atual().pausado).toBe(true)
})
