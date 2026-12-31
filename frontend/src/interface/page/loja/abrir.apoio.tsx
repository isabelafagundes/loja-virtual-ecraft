import { render } from '@testing-library/react'
import { createMemoryRouter, RouterProvider } from 'react-router'
import { type AppModule, criarModulo, ModuloContext } from '../../configuration/module/app.module'
import { rotas } from '../../configuration/routes/app-router'

/** Abre a loja inteira num endereço, com dados simulados. Só para os testes. */
export function abrir(endereco: string, trocas: Partial<AppModule> = {}) {
  const modulo = { ...criarModulo(true), ...trocas }
  const router = createMemoryRouter(rotas, { initialEntries: [endereco] })
  render(<ModuloContext value={modulo}><RouterProvider router={router} /></ModuloContext>)
  return { modulo, router }
}
