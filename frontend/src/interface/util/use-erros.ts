import { type RefObject, useEffect, useRef, useState } from 'react'
import { type Erros, semErros } from '../../domain/compra'

/** Os avisos de um formulário. Ao conferir, o foco vai para o primeiro campo errado. */
export function useErros<Campo extends string>(iniciais: Erros<Campo>): {
  formulario: RefObject<HTMLFormElement | null>
  erros: Erros<Campo>
  /** Devolve se está tudo certo. */
  conferir: (achados: Erros<Campo>) => boolean
  limpar: (...campos: Campo[]) => void
} {
  const formulario = useRef<HTMLFormElement>(null)
  const [erros, setErros] = useState(iniciais)
  const [vez, setVez] = useState(0)

  useEffect(() => {
    formulario.current?.querySelector<HTMLInputElement>('[aria-invalid="true"]')?.focus()
  }, [vez])

  return {
    formulario, erros,
    conferir: (achados) => {
      setErros(achados)
      setVez((atual) => atual + 1)
      return semErros(achados)
    },
    limpar: (...campos) => {
      setErros((atuais) => (campos.some((campo) => atuais[campo]) ? { ...atuais, ...Object.fromEntries(campos.map((campo) => [campo, undefined])) } : atuais))
    },
  }
}
