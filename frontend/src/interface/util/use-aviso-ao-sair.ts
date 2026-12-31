import { useEffect } from 'react'
import { useBlocker } from 'react-router'

const PERGUNTA = 'Você mudou coisas que ainda não foram salvas. Quer sair mesmo assim?'

/** Pergunta antes de perder o que foi digitado. */
export function useAvisoAoSair(mudou: () => boolean) {
  const saida = useBlocker(({ currentLocation, nextLocation }) => mudou() && currentLocation.pathname !== nextLocation.pathname)
  useEffect(() => {
    if (saida.state !== 'blocked') return
    if (window.confirm(PERGUNTA)) saida.proceed()
    else saida.reset()
  }, [saida])
  useEffect(() => {
    const segurar = (evento: BeforeUnloadEvent) => { if (mudou()) evento.preventDefault() }
    window.addEventListener('beforeunload', segurar)
    return () => { window.removeEventListener('beforeunload', segurar) }
  }, [mudou])
}
