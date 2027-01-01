import { conferirAcesso, expect, sobraLateral, test } from './apoio'
import { campo, continuar, preencherDados } from './compra.apoio'
import { abrirPainel } from './painel.apoio'

test('critério 1: da busca à entrega', async ({ page, browser }) => {
  const titulo = page.getByRole('heading', { level: 1 })
  const botao = (nome: string | RegExp) => page.getByRole('button', { name: nome })
  await page.goto('/')
  await page.getByRole('searchbox').fill('flores do campo')
  await page.getByRole('searchbox').press('Enter')
  await page.locator('main .produto a').first().click()
  await expect(page).toHaveURL(/\/produto\//)
  const produto = await titulo.innerText()
  await botao('15 x 15 cm').click()
  await expect(page.locator('.info-produto .preco')).toHaveText('R$ 18,90')
  await page.getByRole('textbox', { name: "Seu CEP" }).fill('01001000')
  await botao('Calcular').click()
  await expect(page.getByText(/econômica/).first()).toBeVisible()
  await botao('Adicionar ao carrinho').click()
  await expect(page.getByText('Pronto!')).toBeVisible()
  await page.goto('/carrinho')
  await expect(page.locator('main')).toContainText(produto)
  await page.goto('/compra')
  await preencherDados(page)
  // Ela já deu o CEP na página do produto: o endereço vem pronto.
  await expect(campo(page, 'CEP')).toHaveValue('01001-000')
  await expect(campo(page, 'Rua')).toHaveValue('Praça da Sé')
  await campo(page, 'Número').fill('10')
  await expect(page.getByRole('radio', { name: /econômica/ })).toBeChecked()
  await continuar(page)
  await expect(titulo).toHaveText('Confira o seu pedido')
  await expect(page.locator('main')).toContainText(produto)
  await botao('Ir para o pagamento').click()
  await botao(/^Pagar R/).click()
  await expect(titulo).toHaveText('Falta só pagar o Pix')
  await botao('Confirmar o pagamento').click()
  await expect(titulo).toHaveText('Pagamento confirmado. Obrigada, Maria!')
  const numero = (await page.locator('.situacao-n').innerText()).match(/\d+/)?.[0] ?? ''

  // A família cuida do pedido em outro aparelho.
  const familia = await (await browser.newContext()).newPage()
  await abrirPainel(familia, `/painel/pedidos/${numero}`)
  await familia.getByRole('button', { name: 'Começar a separar' }).click()
  await familia.getByRole('button', { name: 'Gerar a etiqueta' }).click()
  await expect(familia.getByRole('textbox', { name: 'Código de rastreio' })).toHaveValue(`EXEMPLO${numero}BR`)
  await familia.getByRole('button', { name: 'Marcar como enviado' }).click()
  await expect(familia.getByText(/^Pronto! A cliente vai receber/)).toBeVisible()
  await page.reload()
  await expect(titulo).toHaveText('Seu pedido está a caminho')
  await expect(page.locator('.situacao')).toContainText(`EXEMPLO${numero}BR`)
  await familia.getByRole('button', { name: 'Marcar como entregue' }).click()
  await expect(familia.getByText('Pronto! O pedido foi entregue.')).toBeVisible()
  await page.reload()
  await expect(titulo).toHaveText('Seu pedido foi entregue')
  await conferirAcesso(page)
  await familia.context().close()
})

test('com zoom de 400% e a maior letra, nada some nem rola para o lado', async ({ page }) => {
  // 1280 px com zoom de 400% dão 320 px.
  await page.setViewportSize({ width: 320, height: 640 })
  await page.goto('/')
  await page.getByRole('button', { name: 'Aumentar letra' }).click()
  await page.getByRole('button', { name: 'Aumentar letra' }).click()
  for (const endereco of ['/', '/produtos', '/busca?q=caneta', '/produto/caneta-rosa', '/carrinho', '/entrar', '/ajuda']) {
    await page.goto(endereco)
    await expect(page.getByRole('heading', { level: 1 })).toBeVisible()
    await page.waitForLoadState('networkidle')
    expect(await sobraLateral(page), endereco).toBeLessThanOrEqual(0)
  }
})

test('dá para comprar só com o teclado', async ({ page }, { project }) => {
  test.skip(project.name !== 'computador', 'No celular não há teclado')
  /** Anda com Tab até o controle, como faz quem não usa o mouse, e confere que o foco aparece. */
  const ir = async (nome: RegExp) => {
    for (let passo = 0; passo < 120; passo++) {
      await page.keyboard.press('Tab')
      const visto = await page.evaluate(() => {
        const alvo = document.activeElement as HTMLElement
        const estilo = getComputedStyle(alvo)
        return { nome: alvo.getAttribute('aria-label') ?? (alvo.innerText || (alvo as HTMLInputElement).labels?.[0]?.innerText || ''), contorno: estilo.outlineStyle !== 'none' || estilo.boxShadow !== 'none' }
      })
      if (nome.test(visto.nome.trim())) {
        expect(visto.contorno, `foco visível em ${visto.nome}`).toBe(true)
        return
      }
    }
    throw new Error(`o Tab não chegou em ${String(nome)}`)
  }
  await page.goto('/produto/caneta-rosa')
  await expect(page.getByRole('button', { name: 'Adicionar ao carrinho' })).toBeEnabled()
  await ir(/^Adicionar ao carrinho$/)
  await page.keyboard.press('Enter')
  await expect(page.getByText('Pronto!')).toBeVisible()
  await page.goto('/compra')
  await expect(page.getByRole('heading', { level: 1 })).toHaveText('Seus dados')
  for (const [nome, valor] of [[/^Nome completo/, 'Maria Exemplo'], [/^E-mail/, 'maria@exemplo.com'], [/^Celular com DDD/, '11900000000'], [/^CPF/, '12345678909']] as const) {
    await ir(nome)
    await page.keyboard.type(valor)
  }
  await ir(/^Continuar/)
  await page.keyboard.press('Enter')
  await expect(page.getByRole('heading', { level: 1 })).toHaveText('Onde vamos entregar?')
  await ir(/^CEP/)
  await page.keyboard.type('01001000')
  await expect(page.getByRole('textbox', { name: 'Número' })).toBeFocused()
  await page.keyboard.type('10')
  await expect(page.getByRole('radio', { name: /econômica/ })).toBeChecked()
  await continuar(page)
  await expect(page.getByRole('heading', { level: 1 })).toHaveText('Confira o seu pedido')
  await ir(/^Ir para o pagamento$/)
  await page.keyboard.press('Enter')
  await expect(page.getByRole('heading', { level: 1 })).toHaveText('Como você quer pagar?')
})
