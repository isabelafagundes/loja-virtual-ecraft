import { expect, test } from './apoio'

const foraDaTela = (html: string) => ({
  titulo: /<title>(.*?)<\/title>/.exec(html)?.[1],
  descricao: /name="description" content="(.*?)"/.exec(html)?.[1],
  foto: /property="og:image" content="(.*?)"/.exec(html)?.[1],
})

test('o HTML bruto do produto já traz título, preço e foto', async ({ request, page }) => {
  const { titulo, descricao, foto } = foraDaTela(await (await request.get('/produto/cisnes')).text())
  expect(titulo).toBe('Stencil Cisnes — eCraft')
  expect(descricao).toContain('R$ 15,90')
  expect(foto).toMatch(/\/fotos\/previa\/stencil-cisnes\.jpg$/)
  const imagem = await request.get(foto ?? '')
  expect(imagem.headers()['content-type']).toBe('image/jpeg')
  // O WhatsApp ignora fotos grandes demais.
  expect((await imagem.body()).length).toBeLessThan(300_000)
  await page.goto('/produto/cisnes')
  await expect(page.getByRole('heading', { level: 1 })).toBeVisible()
  await expect(page).toHaveTitle('Stencil Cisnes — eCraft')
})

test('o título muda ao navegar', async ({ page }) => {
  await page.goto('/')
  await expect(page).toHaveTitle('eCraft — Stencils e Pintura')
  await page.locator('.produto a').first().click()
  // Só a página do produto tem o código: antes disso, o título ainda é o do início.
  await expect(page.locator('.info-produto .cod')).toBeVisible()
  const nome = await page.getByRole('heading', { level: 1 }).textContent()
  await expect(page).toHaveTitle(`${nome ?? ''} — eCraft`)
  await page.goBack()
  await expect(page).toHaveTitle('eCraft — Stencils e Pintura')
})

test('todo endereço do mapa abre, com o mesmo título no Go e no React', async ({ request, page }) => {
  const mapa = await (await request.get('/sitemap.xml')).text()
  const caminhos = [...mapa.matchAll(/<loc>(.*?)<\/loc>/g)].map(([, endereco]) => new URL(endereco ?? '').pathname)
  expect(caminhos.length).toBeGreaterThan(20)
  const titulos = await Promise.all(caminhos.map(async (caminho) => {
    const resposta = await request.get(caminho)
    expect(resposta.status(), caminho).toBe(200)
    return foraDaTela(await resposta.text()).titulo
  }))
  for (const caminho of ['/saldao', '/novidades', '/produtos', '/departamento/stencils', '/departamento/stencils/baby']) {
    await page.goto(caminho)
    await expect(page.getByRole('heading', { level: 1 })).toBeVisible()
    await expect(page).toHaveTitle(titulos[caminhos.indexOf(caminho)] ?? '')
  }
})

test('o celular baixa a foto menor', async ({ page }, { project }) => {
  test.skip(project.name !== 'celular')
  await page.goto('/produtos')
  const foto = page.locator('.produto img').first()
  await expect(foto).toBeVisible()
  await expect.poll(() => foto.evaluate((img: HTMLImageElement) => img.currentSrc)).toContain('/fotos/pequenas/')
})
