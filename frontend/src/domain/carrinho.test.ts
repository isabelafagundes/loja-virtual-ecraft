// @vitest-environment node
import { expect, it } from 'vitest'
import { compararComVisto, descreverPrazo, type ItemCalculado, montarPedido } from './carrinho'
import { cepCompleto, formatarCep } from './cep'

it('nunca manda o preço para o servidor', () => {
  expect(montarPedido({ itens: [{ sku: 'A', quantidade: 2, precoVistoCentavos: 100 }], cep: '1', servico: 'x' })).toEqual({ itens: [{ sku: 'A', quantidade: 2 }], cep: '1', servico: 'x' })
})

it('descreve o prazo', () => {
  const opcao = { id: '', nome: '', valorCentavos: 0 }
  expect(descreverPrazo({ ...opcao, diasMinimos: 5, diasMaximos: 7 })).toBe('5 a 7 dias úteis')
  expect(descreverPrazo({ ...opcao, diasMinimos: 1, diasMaximos: 1 })).toBe('1 dia útil')
})

it('formata o CEP enquanto ela digita', () => {
  expect(['0', '01001', '010010', '01001000', '01001-0009', 'abc'].map(formatarCep)).toEqual(['0', '01001', '01001-0', '01001-000', '01001-000', ''])
  expect(cepCompleto('01001-00')).toBe(false)
  expect(cepCompleto('01001-000')).toBe(true)
})

it('conta o que mudou desde que ela escolheu', () => {
  const guardado = (sku: string) => ({ sku, quantidade: 5, precoVistoCentavos: 100 })
  const agora = (sku: string, mudanca: Partial<ItemCalculado>): ItemCalculado => ({
    sku, endereco: '', nome: 'P', rotuloOpcao: '', opcao: 'U', foto: { arquivo: '', descricao: '' }, precoCentavos: 100, quantidade: 5, disponivel: 9, totalCentavos: 0, situacao: 'normal', ...mudanca,
  })
  const mudancas = compararComVisto(['igual', 'preco', 'menos', 'esgotou', 'sumiu'].map(guardado), [
    agora('IGUAL', {}), agora('preco', { precoCentavos: 90 }), agora('menos', { situacao: 'reduzido', quantidade: 2, disponivel: 2 }), agora('esgotou', { situacao: 'esgotado', quantidade: 0, precoCentavos: 90 }),
  ])
  expect(mudancas).toEqual([
    { sku: 'preco', nome: 'P, U', precoAntesCentavos: 100, precoAgoraCentavos: 90 },
    { sku: 'menos', nome: 'P, U', precoAntesCentavos: 100, precoAgoraCentavos: 100, sobraram: 2 },
  ])
})
