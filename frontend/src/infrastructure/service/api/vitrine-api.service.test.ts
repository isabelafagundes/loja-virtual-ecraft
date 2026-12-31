// @vitest-environment node
import { expect, it } from 'vitest'
import { semFiltros } from '../../../domain/listagem'
import { consulta } from './vitrine-api.service'

it('junta o que está aberto com os filtros', () => {
  expect(consulta({ departamento: 'stencils', sub: 'baby' }, { ...semFiltros, preco: '0-20', paginas: 2 })).toBe('preco=0-20&paginas=2&departamento=stencils&sub=baby')
  expect(consulta({ secao: 'saldao' }, semFiltros)).toBe('saldao=1')
  expect(consulta({ busca: 'a&b' }, semFiltros)).toBe('q=a%26b')
})
