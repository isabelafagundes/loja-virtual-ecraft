import { useState } from 'react'
import type { Erros } from '../../domain/compra'
import { Falha, mensagemDe } from '../../domain/falha'

/** Envia um formulário uma vez por aperto. O erro de um campo aparece nele, e os outros no aviso. */
export function useEnvio(mostrarErros?: (erros: Erros<string>) => unknown) {
  const [enviando, setEnviando] = useState(false)
  const [aviso, setAviso] = useState('')
  return {
    enviando, aviso,
    enviar: async (gravar: () => Promise<void>) => {
      setEnviando(true)
      setAviso('')
      try { await gravar() } catch (motivo) {
        if (motivo instanceof Falha && motivo.campo && mostrarErros) mostrarErros({ [motivo.campo]: motivo.message })
        else setAviso(mensagemDe(motivo))
      }
      setEnviando(false)
    },
  }
}
