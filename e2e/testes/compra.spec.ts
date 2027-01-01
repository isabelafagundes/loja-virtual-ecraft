import { conferirAcesso, expect, test } from './apoio'
import { campo, comecar, continuar, preencherDados, preencherEntrega } from './compra.apoio'

test('compra sem conta, do produto ao pedido', async ({ page }) => {
  await comecar(page)
  await preencherDados(page)
  await preencherEntrega(page)
  await expect(page.locator('.contas-total dd')).toHaveText('R$ 29,80')
  // Recarregar não perde nada.
  await page.reload()
  await expect(page.getByText('Praça da Sé, 10')).toBeVisible()
  await expect(page.getByText('(11) 90000-0000')).toBeVisible()
  await page.getByRole('button', { name: 'Ir para o pagamento' }).click()
  await expect(page).toHaveURL(/\/pagamento-simulado\/[A-Z2-7]{26}$/)
  await expect(page.locator('.pag-total')).toHaveText('Total: R$ 29,80')
  // Voltar não refaz a compra.
  await page.goBack()
  await expect(page.getByRole('heading', { level: 1 })).not.toHaveText('Confira o seu pedido')
})

test('dois toques em pagar fazem um pedido só', async ({ page }) => {
  await comecar(page)
  await preencherDados(page)
  await preencherEntrega(page)
  const enviados: string[] = []
  page.on('request', (envio) => { if (envio.method() === 'POST' && envio.url().endsWith('/api/pedidos')) enviados.push(envio.url()) })
  await page.getByRole('button', { name: 'Ir para o pagamento' }).dblclick()
  await expect(page).toHaveURL(/\/pagamento-simulado\//)
  expect(enviados).toHaveLength(1)
})

test('campos errados avisam ao lado e o endereço pode ser escrito à mão', async ({ page }) => {
  await comecar(page)
  await continuar(page)
  await expect(campo(page, 'Nome completo')).toBeFocused()
  await expect(page.getByText('Confira o CPF: algum número parece errado.')).toBeVisible()
  await preencherDados(page)
  await continuar(page)
  await expect(page.getByText('Confira o CEP: ele tem 8 números.')).toBeVisible()
  await campo(page, 'Rua').fill('Rua das Flores')
  await expect(campo(page, 'Rua')).toHaveValue('Rua das Flores')
})

for (const [passo, titulo] of [['dados', 'Seus dados'], ['entrega', 'Onde vamos entregar?'], ['revisao', 'Confira o seu pedido']] as const) {
  test(`acesso: ${passo}`, async ({ page }) => {
    await comecar(page)
    if (passo !== 'dados') await preencherDados(page)
    if (passo === 'revisao') await preencherEntrega(page)
    if (passo === 'entrega') { await campo(page, 'CEP').pressSequentially('01001000'); await expect(page.getByRole('radio', { name: /econômica/ })).toBeVisible() }
    else if (passo === 'dados') await continuar(page)
    await expect(page.getByRole('heading', { level: 1 })).toHaveText(titulo)
    // O botão fica desligado enquanto o servidor refaz a conta, e a cor dele muda aos poucos.
    if (passo === 'revisao') await expect(page.getByRole('button', { name: 'Ir para o pagamento' })).toBeEnabled()
    await conferirAcesso(page)
  })
}
