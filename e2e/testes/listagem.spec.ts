import type { Page } from '@playwright/test'
import { conferirAcesso, expect, test } from './apoio'

const nomes = (page: Page) => page.locator('main .produto h3').allTextContents()
const precos = async (page: Page) => (await page.locator('main .produto .preco').allTextContents()).map((texto) => Number(texto.replace(/\D/g, '')))

/** No celular os filtros ficam atrás de um botão, que fecha depois da escolha. */
async function filtros(page: Page) {
  const resumo = page.getByText('Filtrar e ordenar')
  if (await resumo.isVisible()) await resumo.click()
  return page.locator('.filtros')
}

test('filtra, ordena, abre um produto e volta com tudo mantido', async ({ page }) => {
  await page.goto('/departamento/stencils')
  const antes = await nomes(page).then(async () => { await page.locator('main .produto').first().waitFor(); return nomes(page) })
  await (await filtros(page)).getByRole('button', { name: 'De R$ 20 a R$ 50' }).click()
  await expect(page).toHaveURL(/preco=20-50/)
  await (await filtros(page)).getByRole('combobox', { name: 'Ordenar por' }).selectOption('menor')
  await expect(page).toHaveURL('/departamento/stencils?preco=20-50&ordem=menor')
  await expect(page.locator('.lista-carregando')).toHaveCount(0)
  await (await filtros(page)).getByRole('link', { name: /Baby|Centro|Frases/ }).first().click()
  await expect(page).toHaveURL(/\/departamento\/stencils\/\w+\?preco=20-50&ordem=menor/)
  await page.locator('.migalhas').getByRole('link', { name: 'Stencils' }).click()
  await page.goto('/departamento/stencils?preco=20-50&ordem=menor')
  await page.locator('main .produto').first().waitFor()
  const valores = await precos(page)
  expect(valores.length).toBeLessThan(antes.length)
  expect(valores).toEqual(valores.toSorted((a, b) => a - b))
  expect(valores.every((valor) => valor >= 2000 && valor < 5000)).toBe(true)

  const lista = await nomes(page)
  const ultimo = page.locator('main .produto a').last()
  await ultimo.scrollIntoViewIfNeeded()
  const rolagem = await page.evaluate(() => scrollY)
  await ultimo.click()
  await expect(page).toHaveURL(/\/produto\//)
  await page.goBack()
  await expect(page).toHaveURL('/departamento/stencils?preco=20-50&ordem=menor')
  await expect(page.locator('main .produto').first()).toBeVisible()
  expect(await nomes(page)).toEqual(lista)
  await expect.poll(async () => Math.abs(await page.evaluate(() => scrollY) - rolagem)).toBeLessThan(200)
})

test('busca sem acento, com palavra errada e com filtro sem resultado', async ({ page }) => {
  await page.goto('/')
  await page.getByRole('searchbox').fill('coracao')
  await page.keyboard.press('Enter')
  await expect(page.getByRole('heading', { level: 1 })).toHaveText('Resultados para “coracao”')
  await expect(page.locator('main .produto').first()).toContainText('Coração')
  await page.goto('/busca?q=xyzw')
  await expect(page.getByRole('heading', { level: 1 })).toHaveText('Não achamos nada para “xyzw”')
  await page.getByRole('main').getByRole('link', { name: 'Pincéis' }).click()
  await expect(page).toHaveURL('/departamento/pinceis')
  await page.goto('/departamento/canetas?preco=50-')
  await page.getByRole('button', { name: 'Limpar filtros' }).click()
  await expect(page.locator('main .produto').first()).toBeVisible()
})

test('saldão, novidades e todos mostram o que prometem', async ({ page }) => {
  await page.goto('/saldao')
  await expect(page.locator('main .produto').first()).toBeVisible()
  expect(await page.locator('main .selo--saldao').count()).toBe(await page.locator('main .produto').count())
  await page.goto('/novidades')
  await expect(page.locator('main .produto').first()).toBeVisible()
  await page.goto('/produtos')
  await expect(page.getByText('12 produtos')).toBeVisible()
})

for (const endereco of ['/departamento/stencils', '/busca?q=xyzw']) {
  test(`acessibilidade em ${endereco}`, async ({ page }) => {
    await page.goto(endereco)
    await page.locator('main .produto, main .atalhos').first().waitFor()
    if (endereco.startsWith('/dep')) await filtros(page)
    await conferirAcesso(page)
  })
}

test('no computador, os filtros rolam com a página, sem barra própria', async ({ page, viewport }) => {
  test.skip((viewport?.width ?? 0) < 900, 'no celular os filtros são um botão')
  await page.goto('/departamento/stencils')
  await page.locator('main .produto').first().waitFor()
  expect(await page.locator('.lateral').evaluate((coluna) => coluna.scrollHeight - coluna.clientHeight)).toBeLessThanOrEqual(0)
})
