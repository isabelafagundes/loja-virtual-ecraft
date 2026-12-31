import { conferirAcesso, expect, test } from './apoio'
import { emailNovo, entrarPorLink } from './conta.apoio'
import { abrirPainel } from './painel.apoio'

const titulo = (page: import('@playwright/test').Page) => page.getByRole('heading', { level: 1 })

test('a administradora entra, cadastra outra pessoa e as telas são acessíveis', async ({ page, browser }) => {
  await abrirPainel(page)
  await expect(page.getByRole('heading', { name: /^Estoque baixo/ })).toBeVisible()
  await conferirAcesso(page)

  await page.getByRole('link', { name: 'Pessoas' }).click()
  const bia = emailNovo('bia')
  await page.getByRole('textbox', { name: 'Nome' }).fill('Bia')
  await page.getByRole('textbox', { name: 'E-mail' }).fill(bia)
  await page.getByRole('button', { name: 'Adicionar' }).click()
  await expect(page.getByText(`Bia já pode entrar com ${bia}.`)).toBeVisible()
  await conferirAcesso(page)

  const outro = await browser.newContext({ locale: 'pt-BR' })
  const tela = await outro.newPage()
  await tela.goto('/painel')
  await entrarPorLink(tela, bia)
  await expect(titulo(tela)).toHaveText('O que fazer hoje')
  await outro.close()

  const linha = page.getByRole('listitem').filter({ hasText: bia })
  await linha.getByRole('button', { name: 'Tirar Bia' }).click()
  await linha.getByRole('button', { name: 'Sim, tirar Bia' }).click()
  await expect(linha).toHaveCount(0)
})

test('a cliente é barrada, na tela e no servidor', async ({ page }) => {
  await page.goto('/painel')
  await entrarPorLink(page, emailNovo())
  await expect(titulo(page)).toHaveText('Esta área é só da família')
  expect((await page.request.get('/api/painel/inicio')).status()).toBe(403)
})

test('o código do painel não vai para quem só compra', async ({ page }) => {
  const baixados: string[] = []
  page.on('request', (pedido) => { baixados.push(pedido.url()) })
  await page.goto('/')
  await expect(titulo(page)).toBeVisible()
  expect(baixados.filter((endereco) => endereco.includes('PainelDaLoja'))).toEqual([])
})
