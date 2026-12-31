import { expect, sobraLateral, test } from './apoio'

const menor = ({ viewport }: { viewport: { width: number } | null }) => (viewport?.width ?? 0) < 900

test('o menu leva ao departamento', async ({ page, viewport }) => {
  await page.goto('/')
  const departamentos = page.getByRole('navigation', { name: 'Departamentos' })
  if (menor({ viewport })) {
    await expect(departamentos).toBeHidden()
    await page.getByRole('button', { name: 'Menu' }).click()
  }
  await departamentos.getByRole('link', { name: 'Pincéis' }).click()
  await expect(page).toHaveURL('/departamento/pinceis')
  if (menor({ viewport })) await expect(departamentos).toBeHidden()
  else await expect(departamentos.getByRole('link', { name: 'Pincéis' })).toHaveAttribute('aria-current', 'page')
})

test('o topo encolhe ao rolar e o menu abre e fecha com o teclado', async ({ page }) => {
  await page.goto('/conta')
  await page.getByRole('heading', { level: 1 }).waitFor()
  await page.mouse.wheel(0, 500)
  const menu = page.getByRole('button', { name: 'Menu' })
  await expect(page.locator('.topo.rolou')).toBeVisible()
  const antes = await page.evaluate(() => scrollY)
  await menu.focus()
  await page.keyboard.press('Enter')
  await expect(page.getByRole('navigation', { name: 'Departamentos' })).toBeVisible()
  expect(await page.evaluate(() => scrollY), 'focar o menu não rola a página').toBe(antes)
  await page.keyboard.press('Escape')
  await expect(menu).toHaveAttribute('aria-expanded', 'false')
})

test('a busca sugere produtos, sem acento, e abre pelo teclado', async ({ page }) => {
  await page.goto('/')
  await page.getByRole('searchbox').fill('pinceis')
  const sugestao = page.getByRole('search').getByRole('link', { name: /Kit 3 pincéis/ })
  await expect(sugestao).toBeVisible()
  await expect.poll(() => sugestao.locator('img').evaluate((img: HTMLImageElement) => img.naturalWidth)).toBeGreaterThan(0)
  await page.keyboard.press('Escape')
  await expect(sugestao).toBeHidden()
  await expect(page.getByRole('searchbox')).toBeFocused()
  await page.keyboard.press('Enter')
  await expect(page).toHaveURL('/busca?q=pinceis')
  await expect(page.getByRole('searchbox')).toHaveValue('pinceis')
})

test('a ajuda abre, fecha com Esc e leva ao assunto', async ({ page }) => {
  await page.goto('/conta')
  const botao = page.getByRole('button', { name: /ajuda/i })
  await botao.click()
  const painel = page.getByRole('dialog', { name: 'Como podemos ajudar?' })
  await expect(painel).toBeFocused()
  await page.keyboard.press('Escape')
  await expect(painel).toBeHidden()
  await expect(botao).toBeFocused()
  await botao.click()
  await painel.getByRole('link', { name: 'Como pagar com Pix' }).click()
  await expect(page).toHaveURL('/ajuda#pix')
  await expect(painel).toBeHidden()
})

test.describe('aviso de cookies', () => {
  test.use({ cookies: 'perguntar' })
  test('dá para recusar, não cobre a ajuda e lembra a escolha', async ({ page }) => {
    await page.goto('/')
    const aviso = page.getByRole('region', { name: 'Aviso de cookies' })
    await page.getByRole('button', { name: /ajuda/i }).click()
    await page.keyboard.press('Escape')
    await aviso.getByRole('button', { name: 'Só o necessário' }).click()
    await expect(aviso).toBeHidden()
    await page.reload()
    await expect(page.getByText(/Frete grátis/)).toBeVisible()
    await expect(aviso).toBeHidden()
  })
})

test('sem rolagem lateral de 360 a 1920px, com a busca usável', async ({ page }) => {
  await page.goto('/conta')
  await page.getByRole('heading', { level: 1 }).waitFor()
  for (const largura of [360, 600, 896, 912, 1024, 1200, 1440, 1920]) {
    await page.setViewportSize({ width: largura, height: 800 })
    for (const rolagem of [0, 500]) {
      await page.evaluate((y) => { scrollTo(0, y) }, rolagem)
      expect(await sobraLateral(page), `largura ${largura}`).toBeLessThanOrEqual(0)
      expect((await page.getByRole('searchbox').boundingBox())?.width, `busca em ${largura}`).toBeGreaterThan(170)
    }
  }
})

test('outro endereço começa no topo, e recarregar mantém o lugar', async ({ page }) => {
  await page.goto('/produto/flores-do-campo')
  await page.locator('.combina').waitFor()
  await page.evaluate(() => { scrollTo(0, 700) })
  await page.goto('/produto/orquideas')
  await page.locator('.combina').waitFor()
  expect(await page.evaluate(() => scrollY)).toBe(0)
  await page.evaluate(() => { scrollTo(0, 500) })
  await page.reload()
  await expect.poll(() => page.evaluate(() => scrollY)).toBeGreaterThan(400)
})
