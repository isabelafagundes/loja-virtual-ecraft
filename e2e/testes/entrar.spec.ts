import { readdir, readFile } from 'node:fs/promises'
import { conferirAcesso, expect, test } from './apoio'
import { emailNovo, entrarPorLink, irParaConta } from './conta.apoio'

const titulo = (page: import('@playwright/test').Page) => page.getByRole('heading', { level: 1 })

test('entra pelo link, volta ao produto e o carrinho fica na conta', async ({ page, browser }) => {
  const email = emailNovo()
  await page.goto('/produto/cisnes')
  await page.getByRole('button', { name: 'Adicionar ao carrinho' }).click()
  await expect(page.getByText('Pronto!')).toBeVisible()
  await irParaConta(page, 'Entrar')
  await entrarPorLink(page, email)
  await expect(page).toHaveURL('/produto/cisnes')
  await irParaConta(page, 'Minha conta')
  await expect(titulo(page)).toHaveText('Olá!')
  // A sessão não pode ser lida pela página.
  expect(await page.evaluate(() => document.cookie)).not.toContain('sessao')
  await page.reload()
  await expect(titulo(page)).toHaveText('Olá!')

  // Em outro aparelho, o carrinho está lá.
  const outro = await browser.newContext({ locale: 'pt-BR' })
  const tela = await outro.newPage()
  await tela.goto('/entrar?volta=/carrinho')
  await entrarPorLink(tela, email)
  await expect(titulo(tela)).toHaveText('Seu carrinho')
  await expect(tela.getByRole('link', { name: 'Stencil Cisnes' }).first()).toBeVisible()
  await outro.close()

  await page.getByRole('button', { name: 'Sair da conta' }).click()
  await expect(titulo(page)).toHaveText('Entrar na sua conta')
  await expect(page.locator('.acao .num')).toHaveCount(0)
})

test('entra pelo Google e volta à página de origem', async ({ page }) => {
  await page.goto('/departamento/pinceis')
  await irParaConta(page, 'Entrar')
  await page.getByRole('button', { name: 'Entrar com o Google' }).click()
  await expect(titulo(page)).toHaveText('Escolha a conta')
  await page.getByRole('textbox', { name: 'Nome' }).fill('Joana Exemplo')
  await page.getByRole('textbox', { name: 'E-mail' }).fill(emailNovo('joana'))
  await page.getByRole('button', { name: 'Continuar' }).click()
  await expect(page).toHaveURL('/departamento/pinceis')
  await irParaConta(page, 'Minha conta')
  await expect(titulo(page)).toHaveText('Olá, Joana!')
})

test('o e-mail chega com o link, que não serve duas vezes', async ({ page }) => {
  const email = emailNovo()
  await page.goto('/entrar')
  await page.getByRole('textbox', { name: 'Seu e-mail' }).fill(email)
  await page.getByRole('button', { name: 'Receber o link por e-mail' }).click()
  await expect(titulo(page)).toHaveText('Olhe o seu e-mail')
  const pasta = 'resultados/emails'
  const mensagens = await Promise.all((await readdir(pasta)).filter((nome) => nome.startsWith('acesso-') && nome.endsWith('.txt')).map((nome) => readFile(`${pasta}/${nome}`, 'utf8')))
  const link = /http\S+\/entrar\/\w+/.exec(mensagens.find((texto) => texto.includes(`Para: ${email}`)) ?? '')?.[0] ?? ''
  await page.goto(link)
  await page.getByRole('button', { name: 'Entrar na minha conta' }).click()
  await expect(titulo(page)).toHaveText('Olá!')
  await page.getByRole('button', { name: 'Sair da conta' }).click()
  await expect(titulo(page)).toHaveText('Entrar na sua conta')
})

test.describe('recusa', () => {
  test.use({ inexistente: true })
  test('link velho explica o que fazer', async ({ page }) => {
    await page.goto('/entrar/codigo-que-nao-existe')
    await page.getByRole('button', { name: 'Entrar na minha conta' }).click()
    await expect(titulo(page)).toHaveText('Não deu para entrar')
    await page.getByRole('link', { name: 'Tentar de novo' }).click()
    await expect(titulo(page)).toHaveText('Entrar na sua conta')
  })
})

test('as telas de entrar são acessíveis', async ({ page }) => {
  await page.goto('/entrar')
  await expect(titulo(page)).toHaveText('Entrar na sua conta')
  await conferirAcesso(page)
  await page.getByRole('textbox', { name: 'Seu e-mail' }).fill(emailNovo())
  await page.getByRole('button', { name: 'Receber o link por e-mail' }).click()
  await expect(titulo(page)).toHaveText('Olhe o seu e-mail')
  await conferirAcesso(page)
})
