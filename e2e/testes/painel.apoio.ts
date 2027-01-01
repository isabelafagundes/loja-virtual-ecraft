import { existsSync, readFileSync, writeFileSync } from 'node:fs'
import type { Page } from '@playwright/test'
import { entrarPorLink } from './conta.apoio'
import { expect } from './apoio'

// A loja limita quantos links cada e-mail pede. Por isso a Ana entra uma vez só e os outros testes usam a mesma sessão.
// Fica em arquivo porque o Playwright troca de processo. A pasta é limpa no começo de cada rodada.
const SESSAO = 'resultados/ana.json'
type Biscoitos = Awaited<ReturnType<ReturnType<Page['context']>['cookies']>>

/** A Ana é cadastrada pelo comando, em playwright.config.ts. */
export async function abrirPainel(page: Page, endereco = '/painel') {
  if (existsSync(SESSAO)) await page.context().addCookies(JSON.parse(readFileSync(SESSAO, 'utf8')) as Biscoitos)
  else {
    await page.goto('/entrar?volta=/painel')
    await entrarPorLink(page, 'ana@exemplo.com')
    await expect(page.getByRole('heading', { level: 1 })).toHaveText('O que fazer hoje')
    writeFileSync(SESSAO, JSON.stringify(await page.context().cookies()))
  }
  await page.goto(endereco)
}
