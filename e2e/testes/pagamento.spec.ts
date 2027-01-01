import { readdirSync, readFileSync } from 'node:fs'
import type { Page } from '@playwright/test'
import { conferirAcesso, expect, test } from './apoio'
import { fazerPedido } from './compra.apoio'

const titulo = (page: Page) => page.getByRole('heading', { level: 1 })

/** Os e-mails simulados que a loja gravou para um pedido. */
const PASTA = 'resultados/emails'
const emails = (numero: string): string[] => {
  try { return readdirSync(PASTA).filter((nome) => nome.startsWith(`pedido-${numero}-`) && nome.endsWith('.txt')) } catch { return [] }
}

const pagar = (page: Page) => page.getByRole('button', { name: /^Pagar R/ }).click()

test('Pix: do pagamento à entrega, sem mostrar dados pessoais', async ({ page, browser }) => {
  await fazerPedido(page, 'pincel-chato')
  await pagar(page)
  await expect(titulo(page)).toHaveText('Falta só pagar o Pix')
  await expect(page.locator('.acao .num')).toHaveCount(0)
  // Quem recebe o link vê o pedido em outro aparelho, e ele muda sozinho quando o dinheiro cai.
  const outro = await browser.newPage()
  await outro.goto(page.url())
  await expect(titulo(outro)).toHaveText('Falta só pagar o Pix')
  await page.getByRole('button', { name: 'Confirmar o pagamento' }).click()
  await expect(titulo(page)).toHaveText('Pagamento confirmado. Obrigada, Maria!')
  await expect(titulo(outro)).toHaveText('Pagamento confirmado. Obrigada, Maria!', { timeout: 10_000 })
  const texto = await outro.locator('body').innerText()
  for (const segredo of ['123.456', '12345678909', '90000-0000']) expect(texto).not.toContain(segredo)
  await outro.close()

  await page.getByRole('button', { name: 'Começar a separar' }).click()
  await expect(titulo(page)).toHaveText('Estamos separando o seu pedido')
  await page.getByRole('button', { name: 'Marcar como enviado' }).click()
  await expect(page.locator('.situacao')).toContainText(/Código de rastreio: EXEMPLO\d+BR/)
  await page.getByRole('button', { name: 'Marcar como entregue' }).click()
  await expect(titulo(page)).toHaveText('Seu pedido foi entregue')
  await expect(page.locator('.linha-tempo .feita')).toHaveCount(5)

  // Um e-mail por mudança, e o botão dele abre este pedido.
  const numero = (await page.locator('.situacao-n').innerText()).match(/\d+/)?.[0] ?? ''
  const tipos = () => emails(numero).map((nome) => nome.split('-')[2]).sort().join(' ')
  await expect.poll(tipos, { timeout: 15_000 }).toMatch(/^entregue enviado pago (pendente )?recebido$/)
  const recebido = readFileSync(`${PASTA}/${emails(numero).find((nome) => nome.includes('recebido')) ?? ''}`, 'utf8')
  expect(recebido).toContain('Para: maria@exemplo.com')
  expect(recebido).toContain(new URL(page.url()).pathname)
  expect(recebido).not.toMatch(/123\.?456/)
})

test('recusado, nova tentativa e voltar nunca marca como pago', async ({ page }) => {
  await fazerPedido(page, 'pincel-chato')
  const codigo = page.url().split('/').at(-1) ?? ''
  await page.goto(`/pedido/${codigo}?status=approved&collection_status=approved`)
  await expect(titulo(page)).toHaveText('Falta pagar o pedido')
  await page.getByRole('button', { name: 'Pagar agora' }).click()
  await page.getByRole('radio', { name: /Cartão/ }).check()
  await page.getByRole('button', { name: 'Demonstrar um pagamento recusado' }).click()
  await expect(titulo(page)).toHaveText('O pagamento não foi aprovado')
  await page.reload()
  await expect(titulo(page)).toHaveText('O pagamento não foi aprovado')
  await page.getByRole('button', { name: 'Tentar de novo' }).click()
  await page.getByRole('radio', { name: /Cartão/ }).check()
  await pagar(page)
  await expect(titulo(page)).toHaveText('Pagamento confirmado. Obrigada, Maria!')
  // Quem já pagou não consegue abrir o pagamento outra vez.
  await page.goto(`/pagamento-simulado/${codigo}`)
  await expect(titulo(page)).toHaveText('Pagamento confirmado. Obrigada, Maria!')
})

test('acesso: pagamento, boleto pendente e pedido', async ({ page }) => {
  await fazerPedido(page, 'pincel-chato')
  await conferirAcesso(page)
  await page.getByRole('radio', { name: /Boleto/ }).check()
  await pagar(page)
  await expect(titulo(page)).toHaveText('Falta só pagar o boleto')
  await conferirAcesso(page)
})

test.describe('pedido que não existe', () => {
  test.use({ inexistente: true })
  test('avisa sem dar pistas', async ({ page }) => {
    await page.goto('/pedido/1001')
    await expect(page.locator('main')).toContainText('Não achamos esse pedido')
  })
})
