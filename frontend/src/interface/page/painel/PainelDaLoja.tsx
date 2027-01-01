import '../../estilo/painel.css'
import { useLayoutEffect } from 'react'
import { Link, Route, Routes } from 'react-router'
import { SoComConta } from '../../configuration/guards/SoComConta'
import { useModulo } from '../../configuration/module/app.module'
import { rota } from '../../configuration/routes/rota'
import { useEstado } from '../../util/use-estado'
import { Vazio } from '../../widget/estado/Vazio'
import { TopoDoPainel } from '../../widget/painel/TopoDoPainel'
import { AjustesPage } from './AjustesPage'
import { BannerPage } from './BannerPage'
import { ContatoPage } from './ContatoPage'
import { DepartamentoPage } from './DepartamentoPage'
import { DepartamentosPage } from './DepartamentosPage'
import { EstoqueDoSkuPage } from './EstoqueDoSkuPage'
import { EstoquePage } from './EstoquePage'
import { FotosEmLotePage } from './FotosEmLotePage'
import { ImportarPage } from './ImportarPage'
import { InicioPage } from './InicioPage'
import { MensagensPage } from './MensagensPage'
import { PaginaInicialPage } from './PaginaInicialPage'
import { PedidoDoPainelPage } from './PedidoDoPainelPage'
import { PedidosPage } from './PedidosPage'
import { PessoasPage } from './PessoasPage'
import { ProdutoPage } from './ProdutoPage'
import { ProdutosPage } from './ProdutosPage'
import { RegrasPage } from './RegrasPage'
import { ServicosPage } from './ServicosPage'
import { TermosPage } from './TermosPage'
import { TextoPage } from './TextoPage'
import { TextosPage } from './TextosPage'

/** Todas as telas da família. Este código só é baixado por quem abre o painel. */
export default function PainelDaLoja() {
  useLayoutEffect(() => {
    document.body.dataset.topo = 'painel'
    return () => { delete document.body.dataset.topo }
  }, [])
  return <SoComConta><SoDaFamilia /></SoComConta>
}

/** Só evita uma tela quebrada: quem barra de verdade é o servidor. */
function SoDaFamilia() {
  const { sessao } = useModulo()
  if (!useEstado(sessao).administra) {
    return (
      <main className="wrap tela-vazia" id="conteudo" tabIndex={-1}>
        <title>Painel — eCraft</title>
        <Vazio principal titulo="Esta área é só da família" texto="Aqui ficam os produtos e os pedidos da loja. Seus pedidos estão na sua conta.">
          <div className="atalhos"><Link className="btn btn--grande" to={rota.conta}>Ir para a minha conta</Link></div>
        </Vazio>
      </main>
    )
  }
  return (
    <>
      <TopoDoPainel />
      <main className="wrap area-painel" id="conteudo" tabIndex={-1}>
        <Routes>
          <Route index element={<InicioPage />} />
          <Route path="pedidos" element={<PedidosPage />} />
          <Route path="pedidos/:numero" element={<PedidoDoPainelPage />} />
          <Route path="mensagens" element={<MensagensPage />} />
          <Route path="produtos" element={<ProdutosPage />} />
          <Route path="produtos/:id" element={<ProdutoPage />} />
          <Route path="importar" element={<ImportarPage />} />
          <Route path="fotos" element={<FotosEmLotePage />} />
          <Route path="estoque" element={<EstoquePage />} />
          <Route path="estoque/:sku" element={<EstoqueDoSkuPage />} />
          <Route path="departamentos" element={<DepartamentosPage />} />
          <Route path="departamentos/:id" element={<DepartamentoPage />} />
          <Route path="pessoas" element={<PessoasPage />} />
          <Route path="ajustes" element={<AjustesPage />} />
          <Route path="ajustes/pagina-inicial" element={<PaginaInicialPage />} />
          <Route path="ajustes/pagina-inicial/:id" element={<BannerPage />} />
          <Route path="ajustes/vendas" element={<RegrasPage />} />
          <Route path="ajustes/contato" element={<ContatoPage />} />
          <Route path="ajustes/textos" element={<TextosPage />} />
          <Route path="ajustes/textos/:id" element={<TextoPage />} />
          <Route path="ajustes/buscas" element={<TermosPage />} />
          <Route path="ajustes/servicos" element={<ServicosPage />} />
          <Route path="*" element={<Vazio principal titulo="Não achamos esta página" texto="Escolha uma opção no menu."><title>Página não encontrada — eCraft</title></Vazio>} />
        </Routes>
      </main>
    </>
  )
}
