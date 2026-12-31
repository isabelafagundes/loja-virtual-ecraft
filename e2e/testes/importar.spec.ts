import { readFile } from 'node:fs/promises'
import { conferirAcesso, expect, test } from './apoio'
import { abrirPainel } from './painel.apoio'

const planilha = (conteudo: string) => ({ name: 'produtos.csv', mimeType: 'text/csv', buffer: Buffer.from(conteudo) })

test('importa, corrige, envia as fotos e publica', async ({ page }, info) => {
  const codigo = `IM-${info.project.name}-${Date.now()}`
  await abrirPainel(page, '/painel/produtos')
  await page.getByRole('link', { name: 'Importar planilha' }).click()
  await expect(page.getByRole('heading', { level: 1 })).toHaveText('Importar produtos')

  // O modelo baixado, com os códigos trocados, é a planilha da pessoa.
  const baixando = page.waitForEvent('download')
  await page.getByRole('link', { name: 'Baixar o modelo de planilha' }).click()
  const modelo = await readFile(await (await baixando).path(), 'utf8')
  const minha = modelo.replaceAll('EXEMPLO', codigo).replace('Stencil Girassol', `Girassol ${codigo}`).replace('Centro, Baby', 'Baby').replace('32,90', 'caro')
  await page.getByLabel('Escolher planilha (CSV)').setInputFiles(planilha(minha))
  await expect(page.getByText('Nada foi gravado ainda.')).toBeVisible()
  await expect(page.getByText(/Não entendemos o preço/)).toBeVisible()
  await conferirAcesso(page)
  await page.getByRole('button', { name: 'Gravar 2 linhas' }).click()
  await expect(page.getByText('As linhas certas foram gravadas.')).toBeVisible()

  // As recusadas voltam num arquivo, que é corrigido e enviado.
  const devolvendo = page.waitForEvent('download')
  await page.getByRole('button', { name: 'Baixar as linhas para corrigir' }).click()
  const devolvida = await readFile(await (await devolvendo).path(), 'utf8')
  await page.getByLabel('Escolher planilha (CSV)').setInputFiles(planilha(devolvida.replace('caro', '32,90')))
  await page.getByRole('button', { name: 'Gravar 1 linha' }).click()
  await expect(page.getByText('Pronto! Tudo foi gravado.')).toBeVisible()

  await page.getByRole('link', { name: 'Enviar as fotos' }).click()
  const foto = async (nome: string, arquivo: string) => ({ name: nome, mimeType: 'image/webp', buffer: await readFile(`../frontend/public/fotos/${arquivo}`) })
  await page.getByLabel('Escolher fotos').setInputFiles([await foto(`${codigo}-1_2.webp`, 'stencil-cisnes.webp'), await foto(`${codigo}-1.webp`, 'stencil-sol.webp'), await foto('sem-dono.webp', 'stencil-sol.webp')])
  await expect(page.getByText('2 fotos enviadas.')).toBeVisible()
  await expect(page.getByText('sem-dono.webp: nenhum produto tem este código.')).toBeVisible()
  await conferirAcesso(page)
  await page.getByRole('button', { name: 'Publicar 1 produto' }).click()
  await expect(page.getByText('1 produto está na loja.')).toBeVisible()

  await page.getByRole('link', { name: `Girassol ${codigo}` }).click()
  await page.getByRole('link', { name: 'Ver na loja' }).click()
  await expect(page.getByRole('heading', { level: 1 })).toHaveText(`Girassol ${codigo}`)
  await page.getByRole('button', { name: '30 x 30 cm' }).click()
  await expect(page.getByText('R$ 32,90').first()).toBeVisible()

  // Não deixa o produto na vitrine dos outros testes.
  await page.goBack()
  await page.getByRole('button', { name: 'Arquivar' }).click()
  await expect(page.getByText('Pronto! O produto foi arquivado.')).toBeVisible()
})
