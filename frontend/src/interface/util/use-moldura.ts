import { useModulo } from '../configuration/module/app.module'
import { useEstado } from './use-estado'

/** Departamentos e vantagens. Vem nulo enquanto carrega: quem carrega é o LayoutLoja. */
export function useMoldura() {
  const { moldura } = useModulo()
  const { recurso } = useEstado(moldura)
  return recurso.situacao === 'pronto' ? recurso.dado : null
}
