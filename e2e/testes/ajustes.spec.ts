import { conferirAcesso, expect, test } from './apoio'
import { abrirPainel } from './painel.apoio'

// Mudam a loja inteira. Por isso rodam depois de todos os outros (playwright.config.ts), e cada um desfaz o que mudou.
test.describe.configure({ mode: 'default' })

const MINIMO = 'A partir de quantos reais em produtos'

test('muda o frete grátis e vê no carrinho', async ({ page, browser }) => {
  // A cliente e a Ana, cada uma no seu navegador.
  const navegadorDaAna = await browser.newContext()
  const painel = await navegadorDaAna.newPage()
  await painel.addInitScript(() => { localStorage.setItem('ecraft-cookies', 'essenciais') })
  const mudar = async (valor: string, entrega: string) => {
    await abrirPainel(painel, '/painel/ajustes/vendas')
    await painel.getByLabel(MINIMO).fill(valor)
    await painel.getByLabel('Qual entrega fica grátis').selectOption({ label: entrega })
    await painel.getByRole('button', { name: 'Salvar' }).click()
    await expect(painel.getByText('Salvo. Já vale na loja.')).toBeVisible()
  }
  await page.goto('/produto/cisnes')
  await page.getByRole('button', { name: 'Adicionar ao carrinho' }).click()
  await expect(page.getByText('Pronto!')).toBeVisible()
  await page.goto('/carrinho')
  await page.getByRole('textbox', { name: 'CEP para calcular a entrega' }).fill('01001000')
  await page.keyboard.press('Enter')
  await expect(page.locator('.falta')).toContainText('Faltam R$ 84,10')
  try {
    await mudar('15,00', 'Entrega rápida (SEDEX)')
    await conferirAcesso(painel)
    await page.goto('/carrinho')
    await expect(page.locator('.falta')).toContainText('Você ganhou frete grátis')
    await expect(page.getByRole('radio', { name: /SEDEX.*Grátis/ })).toBeVisible()
    await expect(page.locator('.barra-topo')).toContainText('R$ 15')
  } finally {
    await mudar('100,00', 'A mais barata')
    await navegadorDaAna.close()
  }
})

test('edita um texto e código colado aparece só como texto', async ({ page }) => {
  await abrirPainel(page, '/painel/ajustes/textos')
  await page.getByRole('link', { name: 'Entregas e prazos' }).click()
  const campo = page.getByLabel('Texto', { exact: true })
  const antes = await campo.inputValue()
  await campo.fill('Olá <img src=x onerror="document.title=1"><script>document.title=2</script>\n\nGrátis a partir de {frete-gratis}.')
  const previa = page.getByRole('region', { name: 'Como fica na loja' })
  await expect(previa).toContainText('<script>document.title=2</script>')
  await expect(previa).toContainText('R$ 100,00')
  await expect(previa.locator('img, script')).toHaveCount(0)
  await expect(page).toHaveTitle('Entregas e prazos — Painel eCraft')
  await conferirAcesso(page)
  await campo.fill(antes)
  await page.getByRole('button', { name: 'Salvar' }).click()
  await expect(page.getByText('Salvo. Já vale na loja.')).toBeVisible()
})

test('cria um banner, vê na página inicial e exclui', async ({ page }) => {
  await abrirPainel(page, '/painel/ajustes/pagina-inicial')
  await expect(page.getByRole('heading', { name: 'Banners' })).toBeVisible()
  await conferirAcesso(page)
  await page.getByRole('link', { name: 'Criar um banner' }).click()
  await page.getByLabel('Escolher a foto').setInputFiles('../frontend/src/assets/webp/como-comprar.webp')
  await page.getByLabel('O que aparece na foto').fill('Senhora com o celular')
  await page.getByLabel('Título', { exact: true }).fill('Semana do pano de copa')
  await page.getByLabel('Texto do botão').fill('Aproveitar')
  await page.getByLabel('Para onde o botão leva').selectOption('/saldao')
  await conferirAcesso(page)
  await page.getByRole('button', { name: 'Salvar' }).click()
  await expect(page.getByRole('link', { name: 'Semana do pano de copa' })).toBeVisible()
  await page.goto('/')
  await page.getByRole('button', { name: 'Destaque anterior' }).click()
  await expect(page.getByRole('link', { name: 'Aproveitar' })).toBeVisible()
  await page.goto('/painel/ajustes/pagina-inicial')
  await page.getByRole('link', { name: 'Semana do pano de copa' }).click()
  await page.getByRole('button', { name: 'Excluir o banner' }).click()
  await page.getByRole('button', { name: 'Sim, excluir o banner' }).click()
  await expect(page.getByRole('heading', { name: 'Página inicial da loja' })).toBeVisible()
  await expect(page.getByRole('link', { name: 'Semana do pano de copa' })).toHaveCount(0)
})

test('as outras telas de ajustes abrem e são acessíveis', async ({ page }) => {
  for (const [endereco, titulo] of [['', 'Ajustes da loja'], ['/contato', 'Contato e dados da empresa'], ['/buscas', 'Buscas das clientes'], ['/servicos', 'Serviços e avisos de pagamento']] as const) {
    await abrirPainel(page, `/painel/ajustes${endereco}`)
    await expect(page.getByRole('heading', { level: 1 })).toHaveText(titulo)
    await expect(page.getByText('Carregando…')).toHaveCount(0)
    await conferirAcesso(page)
  }
  await expect(page.getByText('Pagamento (Mercado Pago)')).toBeVisible()
  await expect(page.getByText('Com problema')).toHaveCount(0)
})
