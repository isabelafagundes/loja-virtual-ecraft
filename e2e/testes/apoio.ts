import AxeBuilder from '@axe-core/playwright'
import { expect, type Page, test as base } from '@playwright/test'

/** Todo teste reprova se a página registrar erro, inclusive recurso barrado pela política de segurança. */
export const test = base.extend<{ semErros: undefined; cookies: 'essenciais' | 'perguntar'; inexistente: boolean }>({
  /** A página que não existe responde 404, e o Chrome anota isso como erro. */
  inexistente: [false, { option: true }],
  cookies: ['essenciais', { option: true }],
  semErros: [async ({ page, cookies, inexistente }, usar) => {
    if (cookies === 'essenciais') await page.addInitScript(() => { localStorage.setItem('ecraft-cookies', 'essenciais') })
    const erros: string[] = []
    page.on('console', (mensagem) => { if (mensagem.type() === 'error' && !(inexistente && /status of 4(04|22)/.test(mensagem.text()))) erros.push(mensagem.text()) })
    page.on('pageerror', (erro) => { erros.push(erro.message) })
    await usar(undefined)
    expect(erros, 'erros na página').toEqual([])
  }, { auto: true }],
})
export { expect }

/** Sem falhas de acesso, sem rolagem lateral e com tudo o que se toca com pelo menos 48px, nos três tamanhos de letra. */
export async function conferirAcesso(page: Page): Promise<void> {
  for (let nivel = 0; nivel < 3; nivel++) {
    await semAnimacao(page)
    const analise = await new AxeBuilder({ page }).withTags(['wcag2a', 'wcag2aa', 'wcag21aa', 'wcag22aa']).analyze()
    expect(analise.violations.map(({ id, nodes }) => ({ id, onde: nodes.map(({ html }) => html) }))).toEqual([])
    expect(await alvosPequenos(page), 'alvos menores que 48px').toEqual([])
    expect(await sobraLateral(page), 'rolagem lateral').toBeLessThanOrEqual(0)
    await page.getByRole('button', { name: 'Aumentar letra' }).click()
  }
}

/** No meio de uma transição, a cor medida não é a que ela vê. O que se repete para sempre não conta. */
const semAnimacao = (page: Page): Promise<unknown> => page.evaluate(() =>
  Promise.allSettled(document.getAnimations().filter(({ effect }) => effect?.getComputedTiming().endTime !== Infinity).map(({ finished }) => finished)))

export const sobraLateral = (page: Page): Promise<number> => page.evaluate(() => document.documentElement.scrollWidth - innerWidth)

/** O campo de arquivo fica escondido: o que se toca é o botão ligado a ele. Links no meio de um texto e caminhos no alto da página não contam: a WCAG abre essa exceção. */
export const alvosPequenos = (page: Page): Promise<string[]> => page.evaluate(() =>
  [...document.querySelectorAll<HTMLElement>('button, a, input, select, summary')]
    .filter((alvo) => alvo.checkVisibility({ visibilityProperty: true }) && !alvo.closest('p, h3, .item-nome, .item-foto, label') && !alvo.matches('.pular, .so-leitor'))
    .filter((alvo) => Math.round(alvo.getBoundingClientRect().height) < 48)
    .map((alvo) => `${alvo.outerHTML.slice(0, 90)} ${alvo.getBoundingClientRect().height}`))
