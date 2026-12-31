import { conferirAcesso, expect, test } from './apoio'
import { abrirPainel } from './painel.apoio'

const foto = '../frontend/public/fotos/stencil-sol.webp'

test('cadastra um produto, publica e vê na loja', async ({ page }, info) => {
  const codigo = `NV-${info.project.name}-${Date.now()}`
  const nome = `Stencil Girassol ${codigo}`
  await abrirPainel(page, '/painel/produtos')
  await expect(page.getByRole('heading', { level: 1 })).toHaveText('Produtos')
  await conferirAcesso(page)
  await page.getByRole('link', { name: 'Cadastrar um produto' }).click()

  await page.getByRole('textbox', { name: 'Nome', exact: true }).fill(nome)
  await page.getByRole('textbox', { name: 'Código do produto' }).fill(codigo)
  await page.getByRole('textbox', { name: 'Código (SKU)' }).fill(`${codigo}-1`)
  await page.getByRole('textbox', { name: 'Preço (R$)' }).fill('24,90')
  await page.getByRole('textbox', { name: 'Quantidade' }).fill('8')
  await page.getByRole('checkbox', { name: 'Stencils' }).check()
  await page.getByLabel('Escolher fotos').setInputFiles(foto)
  await page.getByRole('textbox', { name: /^Foto 1/ }).fill('Girassol amarelo')
  // Sem o peso, salva mas não publica. O aviso responde 422, de propósito.
  await page.getByRole('button', { name: 'Salvar', exact: true }).click()
  await expect(page.getByText('Pronto! O produto foi salvo.')).toBeVisible()
  await expect(page.getByText(`Para publicar, falta: peso e medidas de ${codigo}-1.`)).toBeVisible()

  await page.getByRole('textbox', { name: 'Peso (g)' }).fill('60')
  for (const medida of ['Largura', 'Altura', 'Comprimento']) await page.getByRole('textbox', { name: `${medida} (cm)` }).fill('20,5')
  await conferirAcesso(page)
  await page.getByRole('button', { name: 'Salvar e publicar' }).click()
  await expect(page.getByText('Pronto! O produto está na loja.')).toBeVisible()

  await page.getByRole('link', { name: 'Ver na loja' }).click()
  await expect(page.getByRole('heading', { level: 1 })).toContainText(nome)
  await expect(page.getByText('R$ 24,90').first()).toBeVisible()
  const principal = page.getByRole('img', { name: 'Girassol amarelo' }).first()
  await expect(principal).toBeVisible()
  expect(await principal.evaluate((imagem: HTMLImageElement) => imagem.naturalWidth)).toBeGreaterThan(0)

  await page.goBack()
  await page.getByRole('button', { name: 'Arquivar' }).click()
  await expect(page.getByText('Pronto! O produto foi arquivado.')).toBeVisible()
})

test('as telas de departamento são acessíveis', async ({ page }) => {
  await abrirPainel(page, '/painel/departamentos')
  await conferirAcesso(page)
  await page.getByRole('link', { name: 'Stencils' }).click()
  await expect(page.getByRole('heading', { level: 1 })).toHaveText('Stencils')
  await conferirAcesso(page)
})
