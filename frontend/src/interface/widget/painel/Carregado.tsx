import type { ReactNode } from 'react'
import type { Recurso } from '../../../application/state/recurso.state'
import { Falhou } from '../estado/Falhou'

/** Mostra a espera e a falha do mesmo jeito em todas as telas do painel. */
export function Carregado<Dado>({ recurso, children }: { recurso: Recurso<Dado> & { tentarDeNovo: () => void }; children: (dado: Dado) => ReactNode }) {
  if (recurso.situacao === 'falhou') return <Falhou {...recurso} />
  if (recurso.situacao === 'pronto') return children(recurso.dado)
  return recurso.anterior ? <div className="lista-carregando">{children(recurso.anterior)}</div> : <p className="carregando" role="status">Carregando…</p>
}
