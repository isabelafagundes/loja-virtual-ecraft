import { useModulo } from '../configuration/module/app.module'
import { useIrPara } from './use-ir-para'

/** Leva à página de pagamento, que pode ser de outro site. */
export function useIrParaPagamento(): (codigo: string) => Promise<void> {
  const { compraService } = useModulo()
  const irPara = useIrPara()
  return async (codigo) => { await irPara((await compraService.iniciarPagamento(codigo)).endereco) }
}
