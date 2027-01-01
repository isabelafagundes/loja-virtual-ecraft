import type { Page } from '@playwright/test'
import { expect } from './apoio'

export const campo = (page: Page, nome: string) => page.getByRole('textbox', { name: nome })
export const continuar = (page: Page) => page.getByRole('button', { name: /^Continuar/ }).click()

export async function comecar(page: Page, produto = 'caneta-rosa') {
  await page.goto(`/produto/${produto}`)
  await page.getByRole('button', { name: 'Adicionar ao carrinho' }).click()
  await expect(page.getByText('Pronto!')).toBeVisible()
  await page.goto('/compra')
  await expect(page.getByRole('heading', { level: 1 })).toHaveText('Seus dados')
}

export async function preencherDados(page: Page) {
  await campo(page, 'Nome completo').fill('Maria Exemplo')
  await campo(page, 'E-mail').fill('maria@exemplo.com')
  await campo(page, 'Celular com DDD').pressSequentially('11900000000')
  await campo(page, 'CPF').pressSequentially('12345678909')
  await continuar(page)
  await expect(page.getByRole('heading', { level: 1 })).toHaveText('Onde vamos entregar?')
}

export async function preencherEntrega(page: Page) {
  await campo(page, 'CEP').pressSequentially('01001000')
  await expect(campo(page, 'Número')).toBeFocused()
  await expect(campo(page, 'Rua')).toHaveValue('Praça da Sé')
  await page.keyboard.type('10')
  await expect(page.getByRole('radio', { name: /econômica/ })).toBeChecked()
  await continuar(page)
  await expect(page.getByRole('heading', { level: 1 })).toHaveText('Confira o seu pedido')
}

/** Do produto à página de pagamento. Cada arquivo de teste compra um produto: todos no mesmo acabariam com o estoque. */
export async function fazerPedido(page: Page, produto?: string) {
  await comecar(page, produto)
  await preencherDados(page)
  await preencherEntrega(page)
  await page.getByRole('button', { name: 'Ir para o pagamento' }).click()
  await expect(page.getByRole('heading', { level: 1 })).toHaveText('Como você quer pagar?')
}
