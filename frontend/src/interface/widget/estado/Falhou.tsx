import { Link } from 'react-router'
import type { Falha } from '../../../domain/falha'
import { rota } from '../../configuration/routes/rota'
import { Vazio } from './Vazio'

export function Falhou({ falha, tentarDeNovo }: { falha: Falha; tentarDeNovo: () => void }) {
  if (falha.codigo.endsWith('_NAO_ENCONTRADO')) {
    return (
      <Vazio principal titulo="Não achamos esta página" texto={falha.message}>
        <title>Página não encontrada — eCraft</title>
        <Link className="btn btn--grande" to={rota.produtos}>Ver produtos</Link>
      </Vazio>
    )
  }
  return (
    <div role="alert">
      <Vazio principal titulo="Não conseguimos abrir esta página" texto={falha.message}>
        <button className="btn btn--grande" type="button" onClick={tentarDeNovo}>Tentar de novo</button>
      </Vazio>
    </div>
  )
}
