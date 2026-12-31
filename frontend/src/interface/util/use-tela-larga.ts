import { useSyncExternalStore } from 'react'

const consulta = () => window.matchMedia('(min-width: 56.0625rem)')

/** Igual ao limite do CSS entre celular e computador. */
export const useTelaLarga = (): boolean => useSyncExternalStore((avisar) => {
  const tela = consulta()
  tela.addEventListener('change', avisar)
  return () => { tela.removeEventListener('change', avisar) }
}, () => consulta().matches)
