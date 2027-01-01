import { defineConfig } from '@playwright/test'
import { conexoes } from '../banco.mjs'

const PORTA = 18090
// Usa o Chrome instalado no computador, sem baixar outro navegador.
const chromium = { browserName: 'chromium' as const, channel: 'chrome' }
const celular = { ...chromium, viewport: { width: 375, height: 812 }, isMobile: true, hasTouch: true, deviceScaleFactor: 2 }
const computador = { ...chromium, viewport: { width: 1280, height: 800 } }
const AJUSTES = /ajustes\.spec\.ts/

export default defineConfig({
  testDir: 'testes',
  outputDir: 'resultados',
  fullyParallel: true,
  // Gravar o rastro deixa tudo lento. Para investigar uma falha: npm run teste -- --trace on
  // Na bateria o computador fica bem mais lento, e 4 navegadores juntos estouravam o tempo.
  workers: 2,
  timeout: 60_000,
  forbidOnly: true,
  reporter: [['list'], ['html', { outputFolder: 'relatorio', open: 'never' }]],
  use: { baseURL: `http://127.0.0.1:${PORTA}`, locale: 'pt-BR', screenshot: 'only-on-failure' },
  projects: [
    { name: 'celular', testIgnore: AJUSTES, use: celular },
    { name: 'computador', testIgnore: AJUSTES, use: computador },
    // Mudam o frete e os textos da loja inteira, então só rodam depois dos outros, um de cada vez.
    { name: 'ajustes no celular', testMatch: AJUSTES, use: celular, dependencies: ['celular', 'computador'] },
    { name: 'ajustes no computador', testMatch: AJUSTES, use: computador, dependencies: ['ajustes no celular'] },
  ],
  webServer: {
    // O comando exemplo limpa o banco dos e2e e grava o catálogo do protótipo. O administrador cadastra a Ana, que cuida da loja.
    command: process.platform === 'win32' ? '.\\bin\\loja.exe exemplo && .\\bin\\loja.exe administrador ana@exemplo.com Ana Exemplo && .\\bin\\loja.exe' : './bin/loja exemplo && ./bin/loja administrador ana@exemplo.com Ana Exemplo && ./bin/loja',
    cwd: '../backend',
    env: { ECRAFT_AMBIENTE: 'teste', ECRAFT_PORTA: String(PORTA), ECRAFT_BANCO: conexoes().e2e, ECRAFT_PASTA_EMAILS: '../e2e/resultados/emails', ECRAFT_PASTA_FOTOS: '../e2e/resultados/fotos', ECRAFT_PASTA_NOTAS: '../e2e/resultados/notas' },
    url: `http://127.0.0.1:${PORTA}/api/saude`,
    // Um servidor esquecido aberto poderia ser de uma versão antiga.
    reuseExistingServer: false,
    timeout: 40_000,
  },
})
