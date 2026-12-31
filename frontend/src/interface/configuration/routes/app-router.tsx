import { lazy, Suspense } from 'react'
import type { RouteObject } from 'react-router'
import { ContaPage } from '../../page/conta/ContaPage'
import { EnderecoPage } from '../../page/conta/EnderecoPage'
import { EntrarPage } from '../../page/conta/EntrarPage'
import { EntrarPorLinkPage } from '../../page/conta/EntrarPorLinkPage'
import { ExcluirContaPage } from '../../page/conta/ExcluirContaPage'
import { FavoritosPage } from '../../page/conta/FavoritosPage'
import { GoogleSimuladoPage } from '../../page/conta/GoogleSimuladoPage'
import { MeusDadosPage } from '../../page/conta/MeusDadosPage'
import { VoltaDoGooglePage } from '../../page/conta/VoltaDoGooglePage'
import { CarrinhoPage } from '../../page/loja/CarrinhoPage'
import { CompraPage } from '../../page/loja/CompraPage'
import { EmBrevePage } from '../../page/loja/EmBrevePage'
import { HomePage } from '../../page/loja/HomePage'
import { LayoutCompra } from '../../page/loja/LayoutCompra'
import { LayoutLoja } from '../../page/loja/LayoutLoja'
import { ListagemPage } from '../../page/loja/ListagemPage'
import { NaoEncontradaPage } from '../../page/loja/NaoEncontradaPage'
import { PagamentoSimuladoPage } from '../../page/loja/PagamentoSimuladoPage'
import { PedidoPage } from '../../page/loja/PedidoPage'
import { PainelForaDoArPage } from '../../page/loja/PainelForaDoArPage'
import { ProdutoPage } from '../../page/loja/ProdutoPage'
import { Raiz } from '../../page/loja/Raiz'
import { SoComConta } from '../guards/SoComConta'
import { rota } from './rota'

const emBreve = <EmBrevePage />
const PainelDaLoja = lazy(() => import('../../page/painel/PainelDaLoja'))

export const rotas: RouteObject[] = [
  {
    element: <Raiz />,
    children: [
      {
        element: <LayoutLoja />,
        children: [
          { path: rota.home, element: <HomePage /> },
          { path: rota.produtos, element: <ListagemPage /> },
          { path: rota.novidades, element: <ListagemPage secao="novidades" /> },
          { path: rota.saldao, element: <ListagemPage secao="saldao" /> },
          { path: '/busca', element: <ListagemPage /> },
          { path: '/departamento/:departamento/:sub?', element: <ListagemPage /> },
          { path: '/produto/:endereco', element: <ProdutoPage /> },
          { path: rota.carrinho, element: <CarrinhoPage /> },
          { path: rota.pedido(':codigo'), element: <PedidoPage /> },
          { path: rota.entrar(), element: <EntrarPage /> },
          { path: '/entrar/google', element: <VoltaDoGooglePage /> },
          { path: rota.entrarPorLink(':codigo'), element: <EntrarPorLinkPage /> },
          { path: '/google-simulado', element: <GoogleSimuladoPage /> },
          { element: <SoComConta />, children: [
            { path: rota.conta, element: <ContaPage /> },
            { path: rota.meusDados, element: <MeusDadosPage /> },
            { path: rota.endereco(':id'), element: <EnderecoPage /> },
          ] },
          { path: rota.excluirConta, element: <ExcluirContaPage /> },
          { path: rota.favoritos, element: <FavoritosPage /> },
          { path: '/ajuda', element: emBreve },
          { path: '*', element: <NaoEncontradaPage /> },
        ],
      },
      { path: `${rota.painel.inicio}/*`, element: <Suspense fallback={<p className="carregando wrap" role="status">Carregando…</p>}><PainelDaLoja /></Suspense>, errorElement: <PainelForaDoArPage /> },
      {
        element: <LayoutCompra />,
        children: [
          { path: rota.compra, element: <CompraPage passo={0} /> },
          { path: rota.entrega, element: <CompraPage passo={1} /> },
          { path: rota.revisao, element: <CompraPage passo={2} /> },
          { path: rota.pagamentoSimulado(':codigo'), element: <PagamentoSimuladoPage /> },
        ],
      },
    ],
  },
]
