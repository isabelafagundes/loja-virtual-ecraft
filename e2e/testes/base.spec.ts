import { conferirAcesso, expect, test } from './apoio'

test('a loja abre e conversa com a API', async ({ page }) => {
  await page.goto('/')
  await expect(page).toHaveTitle(/eCraft/)
  await expect(page.getByText(/Frete grátis a partir de R\$\s100/)).toBeVisible()
  await expect(page.getByRole('banner').getByRole('img', { name: 'eCraft, página inicial' })).toBeVisible()
  const fontes = await page.evaluate(async () => {
    await document.fonts.ready
    return [...document.fonts].filter((fonte) => fonte.status === 'loaded').map((fonte) => fonte.family.replaceAll('"', ''))
  })
  expect(fontes).toEqual(expect.arrayContaining(['Gabarito Variable', 'Atkinson Hyperlegible Next Variable']))
})

test('o texto aumenta e continua maior depois de recarregar', async ({ page }) => {
  await page.goto('/')
  const tamanho = () => page.evaluate(() => parseFloat(getComputedStyle(document.documentElement).fontSize))
  expect(await tamanho()).toBeCloseTo(17, 1)
  await page.getByRole('button', { name: 'Aumentar letra' }).click()
  await page.getByRole('button', { name: 'Aumentar letra' }).click()
  expect(await tamanho()).toBeCloseTo(22.1, 1)
  await page.reload()
  await expect(page.getByText(/Frete grátis/)).toBeVisible()
  expect(await tamanho()).toBeCloseTo(22.1, 1)
})

test.describe('página inexistente', () => {
  test.use({ inexistente: true })

  test('avisa e leva ao início', async ({ page }) => {
    const resposta = await page.goto('/pagina/que-nao-existe')
    expect(resposta?.status()).toBe(404)
    await expect(page.getByRole('heading', { name: 'Não achamos esta página' })).toBeVisible()
    await page.getByRole('link', { name: 'Ir para o início' }).click()
    await expect(page).toHaveURL('/')
  })

  test('acessibilidade e tamanho dos botões', async ({ page }) => {
    await page.goto('/nao-existe')
    await page.getByRole('heading', { level: 1 }).waitFor()
    await conferirAcesso(page)
  })
})

test('acessibilidade e tamanho dos botões na home', async ({ page }) => {
  await page.goto('/')
  await page.getByRole('heading', { level: 1 }).waitFor()
  await conferirAcesso(page)
})
