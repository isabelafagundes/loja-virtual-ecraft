import { conferirAcesso, expect, test } from './apoio'
import { abrirPainel } from './painel.apoio'

test('ajusta o estoque e vê o reflexo na loja', async ({ page }, info) => {
  // Cada tamanho de tela usa um produto que os outros testes não compram.
  const sku = info.project.name === 'celular' ? 'ST-003-1' : 'ST-004-1'
  await abrirPainel(page, `/painel/estoque?q=${sku}`)
  // A busca traz todas as opções do produto.
  const linha = page.getByRole('row').filter({ hasText: sku })
  await expect(linha).toBeVisible()
  await conferirAcesso(page)
  await linha.getByRole('link').click()
  const titulo = page.getByRole('heading', { level: 1 })
  await expect(page.getByText(`Código ${sku}`)).toBeVisible()
  const [nome = '', opcao = ''] = (await titulo.textContent() ?? '').split(', ')

  const ajustar = async (quantidade: string, motivo: string) => {
    await page.getByRole('textbox', { name: 'Quantos tem na prateleira agora' }).fill(quantidade)
    await page.getByRole('combobox', { name: 'Motivo' }).selectOption(motivo)
    await page.getByRole('button', { name: 'Salvar a quantidade' }).click()
    await expect(page.getByText(`Pronto! Agora são ${quantidade} na prateleira.`)).toBeVisible()
  }
  await ajustar('0', 'Quebra ou perda')
  await expect(page.getByText('Esgotado')).toBeVisible()
  await expect(page.locator('tbody tr').first()).toContainText('Quebra ou perda')
  await expect(page.locator('tbody tr').first()).toContainText('Ana Exemplo')
  await conferirAcesso(page)

  const resposta = await page.request.get(`/api/produtos?q=${encodeURIComponent(nome)}`)
  const endereco = /"endereco":"([^"]+)"/.exec(await resposta.text())?.[1] ?? ''
  const disponivel = async () => {
    const produto = await (await page.request.get(`/api/produtos/${endereco}`)).json() as { opcoes: { sku: string; disponivel: number }[] }
    return produto.opcoes.find((opcao) => opcao.sku === sku)?.disponivel
  }
  expect(await disponivel()).toBe(0)
  await ajustar('2', 'Chegou mercadoria')
  expect(await disponivel()).toBe(2)

  await page.goto(`/produto/${endereco}`)
  await expect(titulo).toContainText(nome)
  await page.getByRole('button', { name: opcao, exact: true }).click()
  await expect(page.getByText('Só 2 unidades em estoque.')).toBeVisible()
})
