import { describe, expect, it } from 'vitest'
import { abrirRegras, deCampoDeData, lerRegras, paraCampoDeData } from './conteudo-do-painel'

describe('conteúdo do painel', () => {
  it('mostra e lê datas no horário de Brasília', () => {
    expect(paraCampoDeData('2027-01-01T02:30:00Z')).toBe('2026-12-31T23:30')
    expect(deCampoDeData('2026-12-31T23:30')).toBe('2027-01-01T02:30:00.000Z')
    expect(paraCampoDeData(undefined)).toBe('')
    expect(deCampoDeData('')).toBeUndefined()
  })

  it('abre e lê as regras sem perder nada', () => {
    const numeros = { freteGratisMinimoCentavos: 123456, parcelamentoMinimoCentavos: 5, parcelasMaximas: 3, minutosDoPix: 30, diasDoBoleto: 3, diasParaPostar: 0, estoqueBaixo: 5 }
    const digitadas = abrirRegras({ ...numeros, freteGratisEstados: [], freteGratisServico: '', formas: ['pix'] })
    expect(digitadas.freteGratisMinimo).toBe('1234,56')
    expect(lerRegras(digitadas)).toEqual({ erros: {}, numeros })
  })

  it('aponta cada número que não dá para ler', () => {
    const digitadas = { freteGratisMinimo: 'cem', parcelamentoMinimo: '100', parcelasMaximas: '', reservaPix: '30', reservaBoleto: '2,5', diasParaPostar: '-1', estoqueBaixo: '5' }
    expect(Object.keys(lerRegras(digitadas).erros)).toEqual(['freteGratisMinimo', 'parcelasMaximas', 'reservaBoleto', 'diasParaPostar'])
  })
})
