import { Link } from 'react-router'
import { rota } from '../../configuration/routes/rota'
import { Vazio } from '../../widget/estado/Vazio'

export function NaoEncontradaPage() {
  return (
    <div className="tela-vazia">
      <title>Página não encontrada — eCraft</title>
      <Vazio principal titulo="Não achamos esta página" texto="O endereço pode ter mudado ou ter sido digitado errado.">
        <Link className="btn btn--grande" to={rota.home}>Ir para o início</Link>
      </Vazio>
    </div>
  )
}
