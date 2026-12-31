import { Link } from 'react-router'
import { rota } from '../../configuration/routes/rota'

export interface Migalha { nome: string; destino?: string }

export function Migalhas({ caminho }: { caminho: Migalha[] }) {
  return (
    <nav className="migalhas" aria-label="Onde você está">
      <ol>
        <li><Link to={rota.home}>Início</Link></li>
        {caminho.map(({ nome, destino }) => destino
          ? <li key={nome}><Link to={destino}>{nome}</Link></li>
          : <li key={nome} aria-current="page">{nome}</li>)}
      </ol>
    </nav>
  )
}
