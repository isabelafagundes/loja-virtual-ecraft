import { describe, expect, it } from 'vitest'
import { fotosPorProduto } from './importacao'

describe('fotos pelo código', () => {
  it('junta por produto, na ordem do número, e deixa de fora as sem dono', () => {
    const foto = (nome: string, produto: string, posicao: number) => ({ nome, produto, nomeDoProduto: produto && `Nome ${produto}`, posicao })
    expect(fotosPorProduto([foto('A_10.jpg', 'a', 10), foto('B.jpg', 'b', 1), foto('x.jpg', '', 0), foto('A_2.jpg', 'a', 2), foto('A.jpg', 'a', 1)])).toEqual([
      { id: 'b', nome: 'Nome b', fotos: ['B.jpg'] },
      { id: 'a', nome: 'Nome a', fotos: ['A.jpg', 'A_2.jpg', 'A_10.jpg'] },
    ])
  })
})
