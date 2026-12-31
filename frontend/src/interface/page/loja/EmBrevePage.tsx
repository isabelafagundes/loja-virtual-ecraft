import { Link } from 'react-router'
import { rota } from '../../configuration/routes/rota'
import { Vazio } from '../../widget/estado/Vazio'

/** Provisória: some conforme as próximas tarefas criam cada tela. */
export function EmBrevePage() {
  return (
    <div className="tela-vazia">
      <title>Em construção — eCraft</title>
      <Vazio principal titulo="Esta parte ainda está sendo montada" texto="Ela chega nas próximas etapas da loja.">
        <Link className="btn btn--grande" to={rota.home}>Ir para o início</Link>
      </Vazio>
    </div>
  )
}
