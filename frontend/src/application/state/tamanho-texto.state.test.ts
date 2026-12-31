import { beforeEach, describe, expect, it, vi } from 'vitest'
import { TamanhoTextoState } from './tamanho-texto.state'

const novo = () => new TamanhoTextoState(() => localStorage)

describe('TamanhoTextoState', () => {
  beforeEach(() => { localStorage.clear() })

  it('passa pelos 3 níveis e volta ao normal', () => {
    const state = novo()
    const vistos = [state.atual()]
    for (let vez = 0; vez < 3; vez++) { state.aumentar(); vistos.push(state.atual()) }
    expect(vistos).toEqual([0, 1, 2, 0])
  })

  it('lembra a escolha', () => {
    novo().aumentar()
    expect(novo().atual()).toBe(1)
  })

  it.each(['7', '-1', '1.5', 'abc', ''])('ignora o valor salvo %j', (salvo) => {
    localStorage.setItem('ecraft-tamanho-texto', salvo)
    expect(novo().atual()).toBe(0)
  })

  it('funciona com o armazenamento bloqueado', () => {
    const state = new TamanhoTextoState(() => { throw new Error('bloqueado') })
    state.aumentar()
    expect(state.atual()).toBe(1)
  })

  it('avisa quem assinou e para de avisar depois', () => {
    const state = novo()
    const ouvinte = vi.fn()
    const parar = state.assinar(ouvinte)
    state.aumentar()
    parar()
    state.aumentar()
    expect(ouvinte).toHaveBeenCalledTimes(1)
  })
})
