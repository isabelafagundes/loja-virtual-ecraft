import { useEffect } from 'react'
import { Link, useLocation } from 'react-router'
import type { ParteDaAjuda } from '../../../domain/vitrine'
import { useModulo } from '../../configuration/module/app.module'
import { rota } from '../../configuration/routes/rota'
import { useRecurso } from '../../util/use-recurso'
import { FalarComAGente } from '../../widget/ajuda/FalarComAGente'
import { TextoDaLoja } from '../../widget/ajuda/TextoDaLoja'
import { Falhou } from '../../widget/estado/Falhou'
import { Migalhas } from '../../widget/produto/Migalhas'

const CONTATO = { id: 'contato', titulo: 'Falar com a gente' }

export function AjudaPage() {
  const { textosDaAjuda, vitrineService } = useModulo()
  const recurso = useRecurso(textosDaAjuda, 'ajuda', () => vitrineService.obterAjuda())
  return (
    <>
      <title>Ajuda — eCraft</title>
      <Migalhas caminho={[{ nome: 'Ajuda' }]} />
      <h1 className="titulo-tela">Como podemos ajudar?</h1>
      {/* Mesmo sem os textos, dá para falar com a gente. */}
      {recurso.situacao === 'falhou' && <><Falhou {...recurso} /><Assuntos partes={[]} /></>}
      {recurso.situacao === 'carregando' && <p className="carregando" role="status">Carregando…</p>}
      {recurso.situacao === 'pronto' && <Assuntos partes={recurso.dado} />}
    </>
  )
}

function Assuntos({ partes }: { partes: ParteDaAjuda[] }) {
  const { hash, key } = useLocation()
  // Os textos chegam depois da página, então a rolagem do navegador não acha o assunto.
  useEffect(() => {
    const assunto = hash && document.getElementById(decodeURIComponent(hash.slice(1)))
    if (!assunto) return
    assunto.scrollIntoView({ behavior: 'instant' })
    assunto.focus({ preventScroll: true })
  }, [hash, key])

  const antes = partes.findIndex(({ id }) => id === 'duvidas') + 1
  const assuntos: (ParteDaAjuda | typeof CONTATO)[] = [...partes.slice(0, antes), CONTATO, ...partes.slice(antes)]
  return (
    <div className="ajuda-tela">
      <nav aria-label="Assuntos"><ul>{assuntos.map(({ id, titulo }) => <li key={id}><Link to={rota.ajuda(id)}>{titulo}</Link></li>)}</ul></nav>
      <div>
        {assuntos.map((assunto) => (
          <section key={assunto.id} id={assunto.id} className="cartao-form" tabIndex={-1} aria-labelledby={`titulo-${assunto.id}`}>
            <h2 id={`titulo-${assunto.id}`}>{assunto.titulo}</h2>
            {'corpo' in assunto ? <>
              {assunto.provisorio && <p className="nota">Este texto é um rascunho. Ele ainda vai ser revisado antes de a loja abrir.</p>}
              <TextoDaLoja corpo={assunto.corpo} />
              {assunto.id === 'acompanhar' && <Link className="btn btn--sec" to={rota.conta}>Ver meus pedidos</Link>}
            </> : <FalarComAGente />}
          </section>
        ))}
      </div>
    </div>
  )
}
