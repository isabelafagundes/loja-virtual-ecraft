import type { Page } from '@playwright/test'
import { expect } from './apoio'

let quantos = 0
/** Cada teste usa a sua conta, porque todos rodam ao mesmo tempo no mesmo banco. */
export const emailNovo = (nome = 'cliente'): string => `${nome}-${process.pid}-${Date.now()}-${quantos++}@exemplo.com`

/** Entra pelo link, a partir da página de entrar em que ela já está. */
export async function entrarPorLink(page: Page, email: string) {
  await expect(page.getByRole('heading', { level: 1 })).toHaveText('Entrar na sua conta')
  await page.getByRole('textbox', { name: 'Seu e-mail' }).fill(email)
  await page.getByRole('button', { name: 'Receber o link por e-mail' }).click()
  await expect(page.getByRole('heading', { level: 1 })).toHaveText('Olhe o seu e-mail')
  await page.getByRole('link', { name: 'Abrir o link do e-mail' }).click()
  await page.getByRole('button', { name: 'Entrar na minha conta' }).click()
}

/** O atalho do topo. No celular, ele fica dentro do Menu. */
export async function irParaConta(page: Page, nome: 'Entrar' | 'Minha conta') {
  const menu = page.getByRole('button', { name: 'Menu' })
  if (await menu.isVisible()) await menu.click()
  await page.locator('.topo').getByRole('link', { name: nome }).filter({ visible: true }).click()
}
