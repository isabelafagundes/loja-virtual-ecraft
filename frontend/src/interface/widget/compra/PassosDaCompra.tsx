import { Link } from 'react-router'
import { rota } from '../../configuration/routes/rota'

export type Passo = 0 | 1 | 2
export const PASSOS = [
  { nome: 'Seus dados', destino: rota.compra }, { nome: 'Entrega', destino: rota.entrega }, { nome: 'Revisão', destino: rota.revisao },
] as const

export function PassosDaCompra({ passo }: { passo: Passo }) {
  const anterior = PASSOS[passo - 1]
  return (
    <div className="compra-topo">
      <Link className="link" to={anterior?.destino ?? rota.carrinho}>‹ {anterior ? `Voltar para ${anterior.nome.toLowerCase()}` : 'Voltar ao carrinho'}</Link>
      <ol className="etapas" aria-label="Passos da compra">
        {PASSOS.map(({ nome }, posicao) => (
          <li key={nome} className={posicao < passo ? 'feita' : posicao === passo ? 'atual' : undefined} aria-current={posicao === passo ? 'step' : undefined}>
            <b>{posicao < passo ? '✓' : posicao + 1}</b><span>{nome}</span>
          </li>
        ))}
      </ol>
    </div>
  )
}

export function TituloDoPasso({ passo, titulo, texto }: { passo: Passo; titulo: string; texto: string }) {
  return (
    <>
      <title>{`${PASSOS[passo].nome}, passo ${passo + 1} de 3 — eCraft`}</title>
      <p className="passo-n">Passo {passo + 1} de 3</p>
      <h1>{titulo}</h1>
      <p className="passo-p">{texto}</p>
    </>
  )
}
