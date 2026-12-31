import type { Page } from '@playwright/test'
import { conferirAcesso, expect, test } from './apoio'

const total = (page: Page) => page.locator('.contas-total dd')

async function adicionar(page: Page, endereco: string, opcao?: string) {
  await page.goto(`/produto/${endereco}`)
  if (opcao) await page.getByRole('button', { name: opcao }).click()
  await page.getByRole('button', { name: 'Adicionar ao carrinho' }).click()
  await expect(page.getByText('Pronto!')).toBeVisible()
}

test('adiciona, altera, remove, desfaz e recarrega', async ({ page }) => {
  await adicionar(page, 'cisnes')
  await adicionar(page, 'caneta-rosa')
  await page.getByRole('link', { name: 'Ver carrinho' }).click()
  await expect(page.getByRole('heading', { level: 1 })).toHaveText('Seu carrinho')
  await expect(total(page)).toHaveText('R$ 30,80')
  const cisnes = page.locator('.item').first()
  const mais = cisnes.getByRole('button', { name: 'Aumentar quantidade' })
  await mais.click()
  await mais.click()
  await expect(mais).toBeDisabled()
  await expect(cisnes).toContainText('É tudo o que temos em estoque.')
  await expect(total(page)).toHaveText('R$ 62,60')
  await expect(page.locator('.acao .num')).toHaveText(/^4/)

  await cisnes.getByRole('button', { name: /^Remover/ }).click()
  await expect(page.getByRole('button', { name: 'Desfazer' })).toBeFocused()
  await expect(total(page)).toHaveText('R$ 14,90')
  await page.getByRole('button', { name: 'Desfazer' }).click()
  await expect(page.locator('.item').first().getByRole('button', { name: /^Remover/ })).toBeFocused()

  await page.reload()
  await expect(total(page)).toHaveText('R$ 62,60')
  await expect(page.locator('.item')).toHaveCount(2)
})

test('entrega: frete grátis só na mais barata e SEDEX inteiro', async ({ page }) => {
  await adicionar(page, 'colecao-decorativos')
  await page.goto('/carrinho')
  await page.getByRole('textbox', { name: 'CEP para calcular a entrega' }).fill('01001000')
  await page.keyboard.press('Enter')
  await expect(page.locator('.falta')).toContainText('Você ganhou frete grátis')
  await expect(total(page)).toHaveText('R$ 129,90')
  await page.getByRole('radio', { name: /SEDEX/ }).check()
  await expect(total(page)).toHaveText('R$ 152,80')
  await expect(page.locator('.resumo .parcela')).toContainText('3x de R$ 50,94')
  await page.reload()
  await expect(page.getByRole('radio', { name: /SEDEX/ })).toBeChecked()
})

test('avisa quando o preço mudou desde a escolha', async ({ page }) => {
  await adicionar(page, 'cisnes')
  await page.evaluate(() => {
    const salvo = JSON.parse(localStorage.getItem('ecraft-carrinho') ?? '') as { itens: { precoVistoCentavos: number }[] }
    for (const item of salvo.itens) item.precoVistoCentavos = 1000
    localStorage.setItem('ecraft-carrinho', JSON.stringify(salvo))
  })
  await page.goto('/carrinho')
  await expect(page.locator('.mudancas')).toContainText('o preço era R$ 10,00 e agora é R$ 15,90')
  await expect(total(page)).toHaveText('R$ 15,90')
  await page.getByRole('button', { name: 'Entendi' }).click()
  await expect(page.locator('.mudancas')).toHaveCount(0)
  await page.reload()
  await expect(total(page)).toHaveText('R$ 15,90')
  await expect(page.locator('.mudancas')).toHaveCount(0)
})

test('acessibilidade do carrinho cheio e vazio', async ({ page }) => {
  await page.goto('/carrinho')
  await expect(page.getByRole('heading', { level: 1 })).toHaveText('Seu carrinho está vazio')
  await conferirAcesso(page)
  await adicionar(page, 'colecao-decorativos')
  await page.goto('/carrinho')
  await page.getByRole('textbox', { name: 'CEP para calcular a entrega' }).fill('01001000')
  await page.keyboard.press('Enter')
  await expect(page.getByRole('radio')).toHaveCount(2)
  await conferirAcesso(page)
})
