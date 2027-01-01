import { describe, expect, it } from 'vitest'
import { conferirMensagem, type MensagemDigitada } from './mensagem'

const certa: MensagemDigitada = { nome: 'Maria Exemplo', email: 'maria@exemplo.com', telefone: '', assunto: 'duvida', pedido: '', texto: 'Oi', site: '' }

describe('mensagem de contato', () => {
  it('aceita sem telefone e sem pedido', () => { expect(conferirMensagem(certa)).toEqual({}) })
  it('aponta tudo o que falta', () => {
    expect(Object.keys(conferirMensagem({ ...certa, nome: '', email: 'x', telefone: '1', assunto: '', texto: ' ' })).sort()).toEqual(['assunto', 'email', 'nome', 'telefone', 'texto'])
  })
  it('só confere o número quando a conversa é sobre um pedido', () => {
    expect(conferirMensagem({ ...certa, assunto: 'troca', pedido: 'abc' }).pedido).toBeTruthy()
    expect(conferirMensagem({ ...certa, assunto: 'troca', pedido: ' 1001 ' })).toEqual({})
    expect(conferirMensagem({ ...certa, pedido: 'abc' })).toEqual({})
  })
})
