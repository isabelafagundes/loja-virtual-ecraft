import { describe, expect, it } from 'vitest'
import { conferirComprador, conferirDestino, cpfVale, formatarCpf, formatarTelefone, semErros } from './compra'

const maria = { nome: 'Maria Exemplo', email: 'maria@exemplo.com', telefone: '(11) 90000-0000', cpf: '123.456.789-09' }
const casa = { rua: 'Praça da Sé', numero: '10', complemento: '', bairro: 'Sé', cidade: 'São Paulo', estado: 'sp' }

describe('dados da compra', () => {
  it('põe a pontuação enquanto ela digita', () => {
    expect(['1234', '1234567', '12345678909', '123456789091234'].map(formatarCpf)).toEqual(['123.4', '123.456.7', '123.456.789-09', '123.456.789-09'])
    expect(['1', '119', '1133334444', '11900000000'].map(formatarTelefone)).toEqual(['1', '(11) 9', '(11) 3333-4444', '(11) 90000-0000'])
  })

  it('confere os dois números finais do CPF', () => {
    expect(cpfVale('12345678909')).toBe(true)
    expect(['12345678900', '11111111111', '1234567890', ''].some(cpfVale)).toBe(false)
  })

  it('aceita os dados certos', () => {
    expect(semErros(conferirComprador(maria))).toBe(true)
    expect(semErros(conferirComprador({ ...maria, telefone: '1133334444' }))).toBe(true)
    expect(semErros(conferirDestino('01001-000', casa))).toBe(true)
  })

  it.each([
    ['nome', 'Maria '], ['nome', ''], ['email', 'maria@exemplo'], ['email', 'a@b.com,c@d.com'], ['telefone', '90000-0000'], ['telefone', '(11) 80000-0000'], ['cpf', '123'],
  ] as const)('aponta só o campo errado: %s "%s"', (campo, valor) => {
    expect(Object.keys(conferirComprador({ ...maria, [campo]: valor }))).toEqual([campo])
  })

  it.each([['rua', ' '], ['numero', ''], ['bairro', ''], ['cidade', ''], ['estado', 'XX'], ['estado', '']] as const)('endereço sem %s', (campo, valor) => {
    expect(Object.keys(conferirDestino('01001000', { ...casa, [campo]: valor }))).toEqual([campo])
  })

  it('o complemento é opcional e o CEP não', () => {
    expect(Object.keys(conferirDestino('0100', casa))).toEqual(['cep'])
  })
})
