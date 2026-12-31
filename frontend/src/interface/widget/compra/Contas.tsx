import { emReais } from '../../../domain/dinheiro'
import type { Parcelamento } from '../../../domain/vitrine'
import { Parcela } from '../produto/Parcela'

interface Props {
  produtosCentavos: number
  /** Não vem enquanto não há CEP. */
  entregaCentavos: number | undefined
  totalCentavos: number
  parcelamento?: Parcelamento
  atualizando?: boolean
}

export function Contas({ produtosCentavos, entregaCentavos, totalCentavos, parcelamento, atualizando = false }: Props) {
  return (
    <>
      <dl className={atualizando ? 'contas lista-carregando' : 'contas'} aria-busy={atualizando}>
        <div><dt>Produtos</dt><dd>{emReais(produtosCentavos)}</dd></div>
        <div><dt>Entrega</dt><dd>{entregaCentavos === undefined ? 'Informe o CEP' : entregaCentavos === 0 ? 'Grátis' : emReais(entregaCentavos)}</dd></div>
        <div className="contas-total"><dt>{entregaCentavos === undefined ? 'Total sem a entrega' : 'Total'}</dt><dd>{emReais(totalCentavos)}</dd></div>
      </dl>
      {parcelamento && <Parcela parcelamento={parcelamento} complemento=" no cartão" />}
    </>
  )
}
