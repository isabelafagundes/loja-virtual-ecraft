import { describe, expect, it } from 'vitest'
import { lerTexto } from './texto'

describe('texto da família', () => {
  it('separa parágrafos, títulos, listas, passos e perguntas', () => {
    expect(lerTexto('Olá\nde novo\n\n## Como\n1. Escolha: toque\n2) Pague\n\n- um\n- dois\nfim\n\n? Dúvida?\nResposta\nlonga')).toEqual([
      { tipo: 'paragrafo', linhas: ['Olá', 'de novo'] },
      { tipo: 'titulo', texto: 'Como' },
      { tipo: 'passos', itens: [{ titulo: 'Escolha', texto: 'toque' }, { titulo: '', texto: 'Pague' }] },
      { tipo: 'lista', itens: ['um', 'dois'] },
      { tipo: 'paragrafo', linhas: ['fim'] },
      { tipo: 'pergunta', pergunta: 'Dúvida?', linhas: ['Resposta', 'longa'] },
    ])
  })
  it('deixa código como texto e aceita vazio', () => {
    expect(lerTexto('<script>alert(1)</script>')).toEqual([{ tipo: 'paragrafo', linhas: ['<script>alert(1)</script>'] }])
    expect(lerTexto(' \n\n')).toEqual([])
  })
})
