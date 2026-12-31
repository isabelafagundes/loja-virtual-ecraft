import { expect, test } from './apoio'

const ativo = '.slide.ativo .hero-titulo'

test.describe('com movimento', () => {
  test.use({ contextOptions: { reducedMotion: 'no-preference' } })
  test('o banner troca sozinho e para no Pausar', async ({ page }) => {
    await page.clock.install()
    await page.goto('/')
    await expect(page.locator(ativo)).toContainText('Stencils feitos por nós')
    await page.clock.runFor(8500)
    await expect(page.locator(ativo)).toContainText('Para cada traço')
    await page.getByRole('button', { name: 'Pausar' }).click()
    await page.mouse.move(5, 700)
    await page.getByRole('button', { name: 'Continuar' }).blur()
    await page.clock.runFor(30_000)
    await expect(page.locator(ativo)).toContainText('Para cada traço')
    await page.getByRole('button', { name: 'Próximo destaque' }).click()
    await expect(page.locator(ativo)).toContainText('Sua ideia')
  })
})

test.describe('com menos movimento', () => {
  test.use({ contextOptions: { reducedMotion: 'reduce' } })
  test('o banner começa parado', async ({ page }) => {
    await page.clock.install()
    await page.goto('/')
    await expect(page.getByRole('button', { name: 'Continuar' })).toBeVisible()
    await page.clock.runFor(30_000)
    await expect(page.locator(ativo)).toContainText('Stencils feitos por nós')
  })
})

test('os cartões levam ao lugar certo', async ({ page }) => {
  for (const [regiao, link, destino] of [
    ['Destaques da loja', 'Ver os stencils', '/departamento/stencils'],
    ['Compre por departamento', 'Canetas de tecido', '/departamento/canetas'],
    ['Compre por departamento', 'Saldão', '/saldao'],
    ['Novidades', 'Ver todas as novidades', '/novidades'],
    ['Mais vendidos', /Coração Mãe/, '/produto/coracao-mae'],
    ['Comprar é simples', 'Ver o passo a passo', '/ajuda#comprar'],
  ] as const) {
    await page.goto('/')
    await page.getByRole('region', { name: regiao }).getByRole('link', { name: link }).click()
    await expect(page).toHaveURL(destino)
  }
})

test('as fotos carregam e o topo não cobre o banner', async ({ page }) => {
  await page.goto('/')
  await expect(page.getByRole('region', { name: 'Mais vendidos' })).toBeAttached()
  for (const foto of await page.locator('main img:not(.reflexo)').all()) {
    await foto.scrollIntoViewIfNeeded()
    await expect.poll(() => foto.evaluate((img: HTMLImageElement) => img.naturalWidth)).toBeGreaterThan(0)
  }
  await page.evaluate(() => { scrollTo(0, 0) })
  await expect(page.locator('.topo:not(.rolou)')).toBeVisible()
  const topo = await page.locator('.topo').boundingBox()
  const texto = await page.locator('.slide.ativo .hero-texto').boundingBox()
  expect(texto?.y).toBeGreaterThan((topo?.y ?? 0) + (topo?.height ?? 0))
})
