import type { ReactNode } from 'react'
import { Flor } from '../icone/Flor'

/** Não há nada para mostrar, ou algo falhou. Sempre diz o que fazer agora. */
export function Vazio({ titulo, texto, desenho, principal, children }: { titulo: string; texto: string; desenho?: string; principal?: boolean; children?: ReactNode }) {
  const Titulo = principal ? 'h1' : 'h2'
  return (
    <div className="vazio">
      {desenho ? <img className="vazio-desenho" src={desenho} alt="" width="480" height="462" /> : <Flor />}
      <Titulo>{titulo}</Titulo>
      <p>{texto}</p>
      {children}
    </div>
  )
}
