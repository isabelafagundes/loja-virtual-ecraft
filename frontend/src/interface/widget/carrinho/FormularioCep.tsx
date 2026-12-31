import { useId, useRef, useState } from 'react'
import { cepCompleto, ERRO_DE_CEP, formatarCep } from '../../../domain/cep'
import { Icone } from '../icone/Icone'

interface Props {
  rotulo: string
  cep: string
  /** Problema contado pelo servidor: CEP que não existe ou frete fora do ar. */
  aviso: string
  calcular: (cep: string) => void
  secundario?: boolean
}

export function FormularioCep({ rotulo, cep, aviso, calcular, secundario = false }: Props) {
  const id = useId()
  const campo = useRef<HTMLInputElement>(null)
  const [texto, setTexto] = useState(cep)
  const [incompleto, setIncompleto] = useState(false)
  const erro = incompleto ? ERRO_DE_CEP : aviso

  return (
    <form noValidate onSubmit={(evento) => {
      evento.preventDefault()
      const errado = !cepCompleto(texto)
      setIncompleto(errado)
      if (errado) campo.current?.focus()
      else calcular(texto)
    }}>
      <label htmlFor={id}>{rotulo}</label>
      <div>
        <input
          ref={campo} id={id} value={texto} onChange={(evento) => { setTexto(formatarCep(evento.target.value)) }}
          inputMode="numeric" autoComplete="postal-code" placeholder="00000-000" aria-describedby={`${id}-erro`} aria-invalid={erro ? true : undefined}
        />
        <button className={secundario ? 'btn btn--sec' : 'btn'} type="submit">Calcular</button>
      </div>
      <p className="campo-erro" id={`${id}-erro`} role="status">{erro && <><Icone nome="alerta" /><span>{erro}</span></>}</p>
    </form>
  )
}
