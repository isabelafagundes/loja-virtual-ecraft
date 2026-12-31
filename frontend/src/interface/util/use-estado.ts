import { useSyncExternalStore } from 'react'
import type { State } from '../../application/state/state'

export function useEstado<Valor>(state: State<Valor>): Valor {
  return useSyncExternalStore(state.assinar, state.atual)
}
