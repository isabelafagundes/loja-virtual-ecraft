import react from '@vitejs/plugin-react'
import { defineConfig } from 'vitest/config'

export default defineConfig({
  plugins: [react()],
  // Arquivos embutidos no CSS seriam barrados pela política de segurança do servidor.
  build: { assetsInlineLimit: 0 },
  // As fotos enviadas no painel ficam no servidor. As outras vêm com o site.
  server: { host: '127.0.0.1', port: 5180, proxy: { '/api': 'http://127.0.0.1:8080', '^/fotos/((pequenas|previa)/)?[0-9a-f]{32}\\.jpg$': 'http://127.0.0.1:8080' } },
  test: { environment: 'jsdom', include: ['src/**/*.test.{ts,tsx}'], restoreMocks: true, testTimeout: 20_000, setupFiles: 'src/preparo-dos-testes.ts' },
})
