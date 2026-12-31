import { emReais } from '../../../domain/dinheiro'
import type { Parcelamento } from '../../../domain/vitrine'

/** Não aparece quando o valor só pode ser pago à vista. */
export function Parcela({ parcelamento: { vezes, valorCentavos }, complemento = '' }: { parcelamento: Parcelamento; complemento?: string }) {
  if (vezes < 2) return null
  return <p className="parcela">ou <b>{vezes}x de {emReais(valorCentavos)} sem juros</b>{complemento}</p>
}
