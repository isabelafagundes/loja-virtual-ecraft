import { useModulo } from '../../configuration/module/app.module'
import { rota } from '../../configuration/routes/rota'
import { useMoldura } from '../../util/use-moldura'
import { useRecurso } from '../../util/use-recurso'
import { Falhou } from '../../widget/estado/Falhou'
import { Carrossel } from '../../widget/home/Carrossel'
import { CartoesDepartamento } from '../../widget/home/CartoesDepartamento'
import { ComoComprar } from '../../widget/home/ComoComprar'
import { VitrineProdutos } from '../../widget/home/VitrineProdutos'

export function HomePage() {
  const { home, vitrineService } = useModulo()
  const recurso = useRecurso(home, 'home', () => vitrineService.obterHome())
  const departamentos = useMoldura()?.departamentos ?? []
  if (recurso.situacao === 'falhou') return <div className="wrap sem-banner"><Falhou {...recurso} /></div>

  const dado = recurso.situacao === 'pronto' ? recurso.dado : null
  return (
    <>
      <title>eCraft — Stencils e Pintura</title>
      <h1 className="so-leitor">eCraft, stencils e materiais para artesanato</h1>
      {!dado && <div className="hero hero--espera" role="status"><span className="so-leitor">Carregando…</span></div>}
      {dado && (dado.banners.length > 0 ? <Carrossel key={dado.banners.length} banners={dado.banners} /> : <div className="sem-banner" />)}
      <CartoesDepartamento departamentos={departamentos} />
      {dado && (
        <>
          <VitrineProdutos painel id="novidades" titulo="Novidades" frase="Chegaram há pouco na loja" verTodos="Ver todas as novidades" destino={rota.novidades} produtos={dado.novidades} />
          {dado.comoComprar && <ComoComprar />}
          <VitrineProdutos id="mais-vendidos" titulo="Mais vendidos" frase="Os preferidos de quem pinta e borda" verTodos="Ver todos" destino={rota.produtos} produtos={dado.maisVendidos} />
        </>
      )}
    </>
  )
}
