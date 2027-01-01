import { conferirAcesso, expect, test } from './apoio'
import { abrirPainel } from './painel.apoio'

test('abre a ajuda pelo botão, lê o assunto e manda uma mensagem que chega no painel', async ({ page }, { project }) => {
  const texto = `O stencil chegou trocado (${project.name})`
  await page.goto('/')
  await page.getByRole('button', { name: /ajuda/i }).click()
  await page.getByRole('link', { name: 'Falar com a gente' }).first().click()
  await expect(page).toHaveURL('/ajuda#contato')
  const contato = page.getByRole('region', { name: 'Falar com a gente' })
  await expect(contato).toBeFocused()
  await expect(contato.getByRole('heading', { level: 2 })).toBeInViewport()
  await conferirAcesso(page)

  await page.getByRole('button', { name: 'Enviar mensagem' }).click()
  await expect(page.getByRole('textbox', { name: 'Seu nome' })).toBeFocused()
  await page.getByRole('textbox', { name: 'Seu nome' }).fill('Maria Exemplo')
  await page.getByRole('textbox', { name: 'Seu e-mail' }).fill('maria@exemplo.com')
  await page.getByRole('combobox', { name: 'Assunto' }).selectOption('troca')
  await page.getByRole('textbox', { name: 'Sua mensagem' }).fill(texto)
  await page.getByRole('button', { name: 'Enviar mensagem' }).click()
  await expect(page.getByText('Recebemos a sua mensagem. A resposta vai para maria@exemplo.com.')).toBeVisible()

  await abrirPainel(page, '/painel/mensagens')
  await expect(page.getByText(texto)).toBeVisible()
  await conferirAcesso(page)
})

test('nada provisório aparece como oficial', async ({ page }) => {
  await page.goto('/ajuda')
  for (const assunto of ['Quem somos', 'Privacidade', 'Termos de uso']) {
    await expect(page.getByRole('region', { name: assunto })).toContainText('Este texto é um rascunho.')
  }
  await expect(page.getByRole('region', { name: 'Privacidade' })).toContainText('(a definir), CNPJ (a definir)')
  await expect(page.getByRole('region', { name: 'Entregas e prazos' })).not.toContainText('rascunho')
  // Os valores vêm das regras da loja, e nenhuma chave fica sem trocar.
  await expect(page.getByRole('region', { name: 'Entregas e prazos' })).toContainText('Frete grátis a partir de R$')
  await expect(page.locator('main')).not.toContainText(/\{[a-z-]+\}/)
})
