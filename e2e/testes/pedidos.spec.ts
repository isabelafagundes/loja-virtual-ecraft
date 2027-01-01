import { readdirSync, readFileSync } from 'node:fs'
import type { Page } from '@playwright/test'
import { conferirAcesso, expect, test } from './apoio'
import { fazerPedido } from './compra.apoio'
import { abrirPainel } from './painel.apoio'

const titulo = (page: Page) => page.getByRole('heading', { level: 1 })
const botao = (page: Page, nome: string | RegExp) => page.getByRole('button', { name: nome })

const PASTA = 'resultados/emails'
const email = (numero: string, tipo: string): string => {
  try {
    const nome = readdirSync(PASTA).find((arquivo) => arquivo.startsWith(`pedido-${numero}-${tipo}-`) && arquivo.endsWith('.txt'))
    return nome ? readFileSync(`${PASTA}/${nome}`, 'utf8') : ''
  } catch { return '' }
}

/** Compra, paga no cartão e abre o pedido no painel pela busca. */
async function vender(page: Page) {
  await fazerPedido(page, 'papel-termocolante')
  await page.getByRole('radio', { name: /Cartão/ }).check()
  await botao(page, /^Pagar R/).click()
  await expect(titulo(page)).toHaveText('Pagamento confirmado. Obrigada, Maria!')
  const paginaDaCliente = page.url()
  const numero = (await page.locator('.situacao-n').innerText()).match(/\d+/)?.[0] ?? ''
  await abrirPainel(page, '/painel/pedidos')
  await page.getByRole('searchbox').fill(numero)
  await botao(page, 'Procurar').click()
  await expect(page.locator('tbody tr')).toHaveCount(1)
  await page.getByRole('link', { name: numero, exact: true }).click()
  await expect(titulo(page)).toHaveText(`Pedido ${numero}`)
  return { numero, paginaDaCliente }
}

test('critério 5: do pedido pago ao entregue, com etiqueta, rastreio e nota', async ({ page }) => {
  const { numero, paginaDaCliente } = await vender(page)
  await botao(page, 'Começar a separar').click()
  await botao(page, 'Gerar a etiqueta').click()
  const imprimir = page.getByRole('link', { name: /Imprimir a etiqueta/ })
  const etiqueta = await page.request.get(await imprimir.getAttribute('href') ?? '')
  expect(etiqueta.headers()['content-type']).toBe('application/pdf')
  expect((await etiqueta.body()).subarray(0, 5).toString()).toBe('%PDF-')
  const rastreio = `EXEMPLO${numero}BR`
  await expect(page.getByRole('textbox', { name: 'Código de rastreio' })).toHaveValue(rastreio)
  await conferirAcesso(page)

  await page.getByRole('textbox', { name: 'Número da nota' }).fill('000.123')
  await botao(page, 'Salvar o número').click()
  await expect(page.getByText('Número da nota salvo.')).toBeVisible()
  await page.getByLabel('Enviar o PDF').setInputFiles({ name: 'nota.pdf', mimeType: 'application/pdf', buffer: Buffer.from('%PDF-1.4 nota') })
  const [baixado] = await Promise.all([page.waitForEvent('download'), page.getByRole('link', { name: 'Baixar o PDF da nota' }).click()])
  expect(baixado.suggestedFilename()).toBe(`nota-do-pedido-${numero}.pdf`)
  expect(readFileSync(await baixado.path(), 'utf8')).toBe('%PDF-1.4 nota')

  await botao(page, 'Marcar como enviado').click()
  await expect(page.getByText(/^Pronto! A cliente vai receber/)).toBeVisible()
  await expect.poll(() => email(numero, 'enviado'), { timeout: 15_000 }).toContain(rastreio)
  await botao(page, 'Marcar como entregue').click()
  await expect(page.getByText('Pronto! O pedido foi entregue.')).toBeVisible()
  await expect(page.locator('tbody').last().locator('tr')).toHaveCount(5)
  await page.goto(paginaDaCliente)
  await expect(titulo(page)).toHaveText('Seu pedido foi entregue')
  // Quem não é da família não abre a nota.
  await page.context().clearCookies()
  expect((await page.request.get(`/api/painel/pedidos/${numero}/nota/arquivo`)).status()).toBe(401)
})

test('critério 6: reembolso de uma parte e depois de tudo', async ({ page }) => {
  const { numero, paginaDaCliente } = await vender(page)
  await botao(page, 'Devolver dinheiro').click()
  await page.getByRole('radio', { name: 'Só uma parte' }).check()
  await page.getByRole('textbox', { name: 'Valor em reais' }).fill('5,00')
  await page.getByRole('textbox', { name: 'Motivo' }).fill('Embalagem amassada')
  await conferirAcesso(page)
  await botao(page, 'Continuar').click()
  await conferirAcesso(page)
  await botao(page, /^Sim, devolver/).click()
  await expect(page.getByText(/^Pronto! Devolvemos R\$\s5,00/)).toBeVisible()
  await expect.poll(() => email(numero, 'reembolso'), { timeout: 15_000 }).toContain('R$ 5,00')
  expect(email(numero, 'reembolso')).not.toContain('amassada')
  await page.goto(paginaDaCliente)
  await expect(page.locator('.situacao')).toContainText(/Já devolvemos R\$\s5,00/)

  await page.goto(`/painel/pedidos/${numero}`)
  await botao(page, 'Devolver dinheiro').click()
  await page.getByRole('textbox', { name: 'Motivo' }).fill('Desistiu')
  await expect(page.getByRole('checkbox', { name: /de volta no estoque/ })).toBeChecked()
  await botao(page, 'Continuar').click()
  await botao(page, /^Sim, devolver/).click()
  await expect(page.locator('.titulo-e-acao')).toContainText('Reembolsado')
  await expect(botao(page, 'Devolver dinheiro')).toHaveCount(0)
  await expect.poll(() => email(numero, 'reembolsado'), { timeout: 15_000 }).toContain('Devolvemos o seu dinheiro')
  await page.goto(paginaDaCliente)
  await expect(titulo(page)).toHaveText('Devolvemos o seu dinheiro')
})
