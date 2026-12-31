import type { HTMLInputAutoCompleteAttribute } from 'react'
import { Icone } from '../icone/Icone'

interface Props {
  nome: string
  rotulo: string
  valor: string
  erro: string | undefined
  mudar: (valor: string) => void
  /** Põe a pontuação enquanto ela digita. */
  formatar?: (texto: string) => string
  dica?: string
  opcional?: boolean
  tipo?: 'text' | 'email' | 'tel'
  teclado?: 'numeric' | 'decimal'
  completar?: HTMLInputAutoCompleteAttribute
  maximo?: number
  largura?: 'meio' | 'terco' | 'resto'
}

export function Campo({ nome, rotulo, valor, erro, mudar, formatar, dica, opcional, tipo = 'text', teclado, completar, maximo, largura }: Props) {
  return (
    <div className={largura ? `campo ${largura}` : 'campo'}>
      <label htmlFor={nome}>{rotulo}{opcional && <span> (se tiver)</span>}</label>
      {dica && <p className="campo-dica" id={`${nome}-dica`}>{dica}</p>}
      <input
        id={nome} name={nome} type={tipo} value={valor} inputMode={teclado} autoComplete={completar} maxLength={maximo}
        aria-invalid={erro ? true : undefined} aria-describedby={`${dica ? `${nome}-dica ` : ''}${nome}-erro`}
        onChange={({ target }) => {
          // Corrigindo no meio, a pontuação jogaria o cursor para o fim.
          const noFim = target.selectionStart === null || target.selectionStart === target.value.length
          mudar(formatar && noFim ? formatar(target.value) : target.value)
        }}
      />
      <p className="campo-erro" id={`${nome}-erro`}>{erro && <><Icone nome="alerta" /><span>{erro}</span></>}</p>
    </div>
  )
}
