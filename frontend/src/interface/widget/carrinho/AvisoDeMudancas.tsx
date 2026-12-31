import type { Mudanca } from '../../../domain/carrinho'
import { emReais } from '../../../domain/dinheiro'

/** Fica na tela até ela dizer que viu. */
export function AvisoDeMudancas({ mudancas, entendi }: { mudancas: Mudanca[]; entendi: () => void }) {
  if (mudancas.length === 0) return null
  return (
    <div className="aviso-add aviso-add--atencao mudancas" role="status">
      <p><strong>Algo mudou desde que você escolheu:</strong></p>
      <ul>
        {mudancas.map(({ sku, nome, precoAntesCentavos, precoAgoraCentavos, sobraram }) => (
          <li key={sku}>
            {nome}:
            {precoAntesCentavos !== precoAgoraCentavos && <> o preço era {emReais(precoAntesCentavos)} e agora é <b>{emReais(precoAgoraCentavos)}</b>.</>}
            {sobraram !== undefined && <> só temos <b>{sobraram}</b> em estoque agora.</>}
          </li>
        ))}
      </ul>
      <div><button className="btn btn--sec" type="button" onClick={entendi}>Entendi</button></div>
    </div>
  )
}
