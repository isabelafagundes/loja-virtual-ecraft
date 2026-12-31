import type { FreteGratis } from '../../../domain/carrinho'
import { emReais } from '../../../domain/dinheiro'

export function BarraFreteGratis({ freteGratis: { minimoCentavos, faltaCentavos, valeNoEstado } }: { freteGratis: FreteGratis }) {
  if (!valeNoEstado) return null
  const cheio = minimoCentavos > 0 ? 100 - (faltaCentavos * 100) / minimoCentavos : 100
  return (
    <div className={faltaCentavos > 0 ? 'falta' : 'falta falta--ok'}>
      <p>{faltaCentavos > 0 ? <>Faltam <b>{emReais(faltaCentavos)}</b> para o frete grátis.</> : <><b>Você ganhou frete grátis</b> na entrega mais barata.</>}</p>
      <div className="trilho" aria-hidden="true"><i style={{ width: `${cheio}%` }} /></div>
    </div>
  )
}
