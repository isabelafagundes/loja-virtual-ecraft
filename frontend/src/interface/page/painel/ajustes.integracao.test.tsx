import { cleanup, screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, beforeEach, describe, expect, it } from 'vitest'
import type { Contato } from '../../../domain/vitrine'
import { ContaMockService } from '../../../infrastructure/service/mock/conta-mock.service'
import { PainelMockService } from '../../../infrastructure/service/mock/painel-mock.service'
import { VitrineMockService } from '../../../infrastructure/service/mock/vitrine-mock.service'
import { abrir as abrirLoja } from '../loja/abrir.apoio'

function abrir(endereco: string) {
  const servico = new PainelMockService()
  return { servico, ...abrirLoja(endereco, { contaService: ContaMockService.comAna(), painelService: servico }) }
}

beforeEach(() => { localStorage.clear(); sessionStorage.clear() })
afterEach(cleanup)

describe('ajustes da loja', () => {
  it('muda as regras, mostra o erro do servidor no campo e avisa que salvou', async () => {
    const usuario = userEvent.setup()
    const { servico } = abrir('/painel/ajustes/vendas')
    const minimo = await screen.findByLabelText<HTMLInputElement>('A partir de quantos reais em produtos')
    expect(minimo.value).toBe('100,00')
    await usuario.clear(minimo)
    await usuario.click(screen.getByRole('button', { name: 'Salvar' }))
    expect(document.activeElement).toBe(minimo)
    screen.getByText('Escreva um número. Exemplo: 100,00')
    await usuario.type(minimo, '150')
    const parcelas = screen.getByLabelText('Máximo de parcelas')
    await usuario.clear(parcelas)
    await usuario.type(parcelas, '13')
    await usuario.click(screen.getByRole('button', { name: 'Salvar' }))
    await screen.findByText('O número de parcelas vai de 1 a 12.')
    expect(document.activeElement).toBe(parcelas)
    await usuario.clear(parcelas)
    await usuario.type(parcelas, '4')
    await usuario.click(screen.getByRole('checkbox', { name: 'Boleto' }))
    await usuario.selectOptions(screen.getByLabelText('Qual entrega fica grátis'), 'rapida')
    await usuario.click(screen.getByRole('radio', { name: 'Só para alguns estados' }))
    await usuario.click(screen.getByRole('button', { name: 'Salvar' }))
    screen.getByText('Marque pelo menos um estado.')
    await usuario.click(screen.getByRole('checkbox', { name: 'SP' }))
    await usuario.click(screen.getByRole('button', { name: 'Salvar' }))
    await screen.findByText('Salvo. Já vale na loja.')
    expect(servico.regras).toMatchObject({ freteGratisMinimoCentavos: 15000, parcelasMaximas: 4, freteGratisServico: 'rapida', freteGratisEstados: ['SP'], formas: ['pix', 'cartao', 'saldo'] })
  })

  it('não deixa ficar sem forma de pagamento', async () => {
    const usuario = userEvent.setup()
    abrir('/painel/ajustes/vendas')
    for (const nome of ['Pix', 'Cartão de crédito', 'Boleto', 'Saldo do Mercado Pago']) await usuario.click(await screen.findByRole('checkbox', { name: nome }))
    await usuario.click(screen.getByRole('button', { name: 'Salvar' }))
    screen.getByText('Deixe pelo menos uma forma de pagamento ligada.')
  })

  it('mostra o texto como fica na loja, e código continua sendo só texto', async () => {
    const usuario = userEvent.setup()
    const { servico } = abrir('/painel/ajustes/textos/trocas')
    const campo = await screen.findByLabelText('Texto')
    await usuario.clear(campo)
    await usuario.click(campo)
    await usuario.paste('## Prazo\n<img src=x onerror="alert(1)">\n- um\n\nGrátis: {frete-gratis}')
    const previa = screen.getByRole('region', { name: 'Como fica na loja' })
    within(previa).getByRole('heading', { name: 'Prazo' })
    expect(previa.querySelector('img')).toBeNull()
    expect(previa.textContent).toContain('<img src=x onerror="alert(1)">')
    expect(previa.textContent).toContain('Grátis: R$ 100,00')
    await usuario.click(screen.getByRole('button', { name: 'Salvar' }))
    await screen.findByText('Salvo. Já vale na loja.')
    expect(servico.textos.partes[0]?.corpo).toContain('{frete-gratis}')
  })

  it('cria um banner, muda a ordem e exclui', async () => {
    const usuario = userEvent.setup()
    const { servico } = abrir('/painel/ajustes/pagina-inicial')
    await usuario.click(await screen.findByRole('button', { name: 'Descer o banner Stencils feitos por nós' }))
    await waitFor(() => { expect(servico.banners.map(({ id }) => id)).toEqual(['b2', 'b1']) })
    screen.getByText('Começa em 01/12/2027 às 00:00')

    await usuario.click(screen.getByRole('link', { name: 'Criar um banner' }))
    await usuario.click(await screen.findByRole('button', { name: 'Salvar' }))
    screen.getByText('Escolha uma foto para o banner.')
    await usuario.upload(screen.getByLabelText('Escolher a foto'), new File(['x'], 'flor.png', { type: 'image/png' }))
    await usuario.type(await screen.findByLabelText('O que aparece na foto'), 'Flor')
    await usuario.type(screen.getByLabelText('Título'), 'Dia das mães')
    await usuario.type(screen.getByLabelText('Texto do botão'), 'Ver')
    await usuario.selectOptions(screen.getByLabelText('Para onde o botão leva'), 'outra')
    await usuario.type(screen.getByLabelText('Endereço da página'), 'outro.com')
    await usuario.click(screen.getByRole('button', { name: 'Salvar' }))
    await screen.findByText('O banner só pode levar a uma página da loja.')
    await usuario.selectOptions(screen.getByLabelText('Para onde o botão leva'), 'Saldão')
    await usuario.click(screen.getByRole('button', { name: 'Salvar' }))
    await usuario.click(await screen.findByRole('link', { name: 'Dia das mães' }))
    expect(servico.banners.at(-1)).toMatchObject({ titulo: 'Dia das mães', destino: '/saldao', ativo: true })
    await usuario.click(await screen.findByRole('button', { name: 'Excluir o banner' }))
    await usuario.click(screen.getByRole('button', { name: 'Sim, excluir o banner' }))
    await waitFor(() => { expect(servico.banners).toHaveLength(2) })
  })

  it('escolhe os produtos em destaque', async () => {
    const usuario = userEvent.setup()
    const { servico } = abrir('/painel/ajustes/pagina-inicial')
    const busca = await screen.findByRole('search', { name: 'Procurar produto para Novidades' })
    await usuario.click(within(busca).getByRole('button', { name: 'Procurar' }))
    const achados = await screen.findByRole('list', { name: 'Produtos encontrados para Novidades' })
    const primeiro = within(achados).getAllByRole('button', { name: /^Escolher/ })[0]
    if (primeiro) await usuario.click(primeiro)
    await usuario.click(screen.getByRole('checkbox', { name: 'Mostrar o quadro “Comprar é simples”' }))
    await usuario.click(screen.getByRole('button', { name: 'Salvar' }))
    await screen.findByText('Salvo. Já vale na loja.')
    expect(servico.vitrines.novidades).toHaveLength(1)
    expect(servico.vitrines.comoComprar).toBe(false)
  })

  it('esconde uma busca e mostra a situação dos serviços', async () => {
    const usuario = userEvent.setup()
    const { servico, router } = abrir('/painel/ajustes/buscas')
    await usuario.click(await screen.findByRole('button', { name: 'Esconder cisnes' }))
    await screen.findByRole('button', { name: 'Mostrar cisnes' })
    expect(servico.termos[0]?.oculto).toBe(true)
    await router.navigate('/painel/ajustes/servicos')
    await screen.findByText('Com problema. Não respondeu.')
    expect(screen.getByRole('link', { name: '1001' }).getAttribute('href')).toBe('/painel/pedidos/1001')
  })

  it('salva o contato e mostra o erro do CNPJ no campo', async () => {
    const usuario = userEvent.setup()
    const { servico } = abrir('/painel/ajustes/contato')
    const cnpj = await screen.findByLabelText('CNPJ')
    await usuario.type(cnpj, '1')
    await usuario.click(screen.getByRole('button', { name: 'Salvar' }))
    await waitFor(() => { expect(document.activeElement).toBe(cnpj) })
    await usuario.type(cnpj, '1222333000181')
    await usuario.click(screen.getByRole('button', { name: 'Salvar' }))
    await screen.findByText('Salvo. Já vale na loja.')
    expect(servico.contato.cnpj).toBe('11222333000181')
  })
})

describe('contato no rodapé', () => {
  it('sem dados diz "a definir", e com dados leva direto para a conversa', async () => {
    abrirLoja('/')
    await screen.findByText(/CNPJ: a definir/)
    await screen.findByText('Pague com: Pix, cartão, boleto ou saldo do Mercado Pago.')
  })

  it('usa o que a família preencheu', async () => {
    const vitrineService = new VitrineMockService()
    const moldura = await vitrineService.obterMoldura()
    const contato: Contato = { ...moldura.contato, whatsapp: '11900000000', whatsappFormatado: '(11) 90000-0000', cnpj: '11.222.333/0001-81' }
    vitrineService.obterMoldura = () => Promise.resolve({ ...moldura, contato, vantagens: { ...moldura.vantagens, formas: ['pix'] } })
    abrirLoja('/', { vitrineService })
    expect((await screen.findByRole('link', { name: 'WhatsApp: (11) 90000-0000' })).getAttribute('href')).toBe('https://wa.me/5511900000000')
    screen.getByText(/CNPJ: 11.222.333\/0001-81/)
    screen.getByText('Pague com: Pix.')
  })
})
