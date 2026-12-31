import type { Page } from '@playwright/test'
import { entrarPorLink } from './conta.apoio'
import { expect } from './apoio'

/** A Ana é cadastrada pelo comando, em playwright.config.ts. */
export async function abrirPainel(page: Page, endereco = '/painel') {
  await page.goto('/entrar?volta=/painel')
  await entrarPorLink(page, 'ana@exemplo.com')
  await expect(page.getByRole('heading', { level: 1 })).toHaveText('O que fazer hoje')
  if (endereco !== '/painel') await page.goto(endereco)
}
