import { useEffect, useEffectEvent } from 'react'
import type { Recurso, RecursoState } from '../../application/state/recurso.state'
import { useEstado } from './use-estado'

/**
 * Carrega ao abrir a página e quando a chave muda.
 * O grupo junta chaves que são a mesma página com outros filtros.
 */
export function useRecurso<Dado>(state: RecursoState<Dado>, chave: string, buscar: () => Promise<Dado>, grupo = chave): Recurso<Dado> & { tentarDeNovo: () => void } {
  useEstado(state)
  const carregar = useEffectEvent(() => { void state.carregar(chave, buscar, grupo) })
  useEffect(() => { carregar() }, [state, chave])
  return { ...state.para(chave, grupo), tentarDeNovo: () => { void state.carregar(chave, buscar, grupo) } }
}
