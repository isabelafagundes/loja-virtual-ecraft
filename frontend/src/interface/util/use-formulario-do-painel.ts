import { useCallback, useRef, useState } from 'react'
import { useAvisoAoSair } from './use-aviso-ao-sair'
import { useEnvio } from './use-envio'
import { useErros } from './use-erros'

/** O que todo formulário de ajuste faz: guarda o que foi digitado, avisa antes de perder e diz quando salvou. */
export function useFormularioDoPainel<Dados>(iniciais: Dados) {
  const [dados, setDados] = useState(iniciais)
  const [salvo, setSalvo] = useState(false)
  const mudou = useRef(false)
  useAvisoAoSair(useCallback(() => mudou.current, []))
  const { formulario, erros, conferir, limpar } = useErros<string>({})
  const { enviando, aviso, enviar } = useEnvio(conferir)
  return {
    dados, formulario, erros, conferir, enviando, aviso, salvo,
    /** campos: os erros que somem com esta mudança. */
    trocar: (parte: Partial<Dados>, ...campos: string[]) => {
      mudou.current = true
      setSalvo(false)
      limpar(...campos)
      setDados((anteriores) => ({ ...anteriores, ...parte }))
    },
    gravar: (chamar: () => Promise<void>, depois?: () => unknown) => {
      setSalvo(false)
      void enviar(async () => {
        await chamar()
        mudou.current = false
        setSalvo(true)
        await depois?.()
      })
    },
  }
}
