import type { Page } from '@playwright/test'
import { entrarPorLink } from './conta.apoio'
import { expect } from './apoio'

// A loja limita quantos links cada e-mail pede. Por isso a Ana entra uma vez só e os outros testes usam a mesma sessão.
let sessao: Awaited<ReturnType<ReturnType<Page['context']>['cookies']>> = []

/** A Ana é cadastrada pelo comando, em playwright.config.ts. */
export async function abrirPainel(page: Page, endereco = '/painel') {
  if (sessao.length) await page.context().addCookies(sessao)
  else {
    await page.goto('/entrar?volta=/painel')
    await entrarPorLink(page, 'ana@exemplo.com')
    await expect(page.getByRole('heading', { level: 1 })).toHaveText('O que fazer hoje')
    sessao = await page.context().cookies()
  }
  await page.goto(endereco)
}
