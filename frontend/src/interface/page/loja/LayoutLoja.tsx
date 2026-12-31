import { Outlet, useLocation } from 'react-router'
import { useModulo } from '../../configuration/module/app.module'
import { rota } from '../../configuration/routes/rota'
import { useRecurso } from '../../util/use-recurso'
import { AvisoCookies } from '../../widget/cookies/AvisoCookies'
import { Rodape } from '../../widget/rodape/Rodape'
import { FaixaVantagens } from '../../widget/topo/FaixaVantagens'
import { Topo } from '../../widget/topo/Topo'

export function LayoutLoja() {
  const { moldura, vitrineService } = useModulo()
  const naHome = useLocation().pathname === rota.home
  useRecurso(moldura, 'moldura', () => vitrineService.obterMoldura())
  return (
    <>
      <FaixaVantagens />
      <Topo />
      <main className={naHome ? undefined : 'wrap'} id="conteudo" tabIndex={-1}><Outlet /></main>
      <Rodape />
      <AvisoCookies />
    </>
  )
}
