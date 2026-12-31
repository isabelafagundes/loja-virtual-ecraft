import { beforeEach, describe, expect, it } from 'vitest'
import { VISITANTE } from '../../domain/conta'
import { SessaoState } from './sessao.state'

const maria = { entrou: true, nome: 'Maria', email: 'maria@exemplo.com', carrinho: [], favoritos: [], administra: false }
const itens = [{ sku: 'A', quantidade: 2 }]

describe('SessaoState', () => {
  beforeEach(() => { localStorage.clear() })

  it('lembra o carrinho que o servidor já conhece, mesmo depois de fechar a página', () => {
    const antes = new SessaoState(() => localStorage)
    expect(antes.jaConhece()).toBe(false)
    antes.enviado(itens)
    const depois = new SessaoState(() => localStorage)
    expect(depois.faltaEnviar(itens)).toBe(false)
    expect(depois.faltaEnviar([{ sku: 'A', quantidade: 3 }])).toBe(true)
  })

  it('uma resposta atrasada não desfaz a entrada', () => {
    const sessao = new SessaoState(() => localStorage)
    const aindaVale = sessao.comecar()
    sessao.receber(maria)
    expect(aindaVale()).toBe(false)
    sessao.desistir()
    expect(sessao.atual()).toMatchObject({ entrou: true, carregando: false })
  })

  it('ao sair, esquece o carrinho da conta', () => {
    const sessao = new SessaoState(() => localStorage)
    sessao.receber(maria)
    sessao.enviado(itens)
    sessao.receber(VISITANTE)
    expect(sessao.jaConhece()).toBe(false)
  })
})
