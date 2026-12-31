import '@fontsource-variable/atkinson-hyperlegible-next/wght.css'
import '@fontsource-variable/gabarito/wght.css'
import './interface/estilo/index.css'
import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import { createBrowserRouter } from 'react-router'
import { RouterProvider } from 'react-router/dom'
import { criarModulo, ModuloContext } from './interface/configuration/module/app.module'
import { rotas } from './interface/configuration/routes/app-router'

// Dados simulados só existem durante o desenvolvimento.
const simulado = import.meta.env.DEV && import.meta.env.VITE_DADOS === 'mock'
const raiz = document.getElementById('raiz')
if (!raiz) throw new Error('Falta o elemento #raiz no index.html')

createRoot(raiz).render(
  <StrictMode>
    <ModuloContext value={criarModulo(simulado)}>
      <RouterProvider router={createBrowserRouter(rotas)} />
    </ModuloContext>
  </StrictMode>,
)
