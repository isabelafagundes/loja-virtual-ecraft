import { type RefObject, useLayoutEffect } from 'react'

/** Guarda numa variável do CSS a altura de algo preso no pé da tela, para o botão de ajuda ficar acima dele. */
export function useAlturaNoPe(elemento: RefObject<HTMLElement | null>, variavel: '--pe-cookies' | '--pe-compra'): void {
  useLayoutEffect(() => {
    const alvo = elemento.current
    if (!alvo) return
    const estilo = document.documentElement.style
    const observador = new ResizeObserver(() => { estilo.setProperty(variavel, `${alvo.offsetHeight}px`) })
    observador.observe(alvo)
    return () => { observador.disconnect(); estilo.removeProperty(variavel) }
  }, [elemento, variavel])
}
