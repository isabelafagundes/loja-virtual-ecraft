import type { ReactNode } from 'react'
import { Aviso } from '../formulario/Aviso'

/** O fim de todo formulário de ajuste. */
export function Salvar({ aviso, enviando, salvo, children }: { aviso: string; enviando: boolean; salvo: boolean; children?: ReactNode }) {
  return (
    <>
      <Aviso texto={aviso} />
      <div className="acoes-painel acoes-painel--fim">
        <button className="btn btn--grande" type="submit" disabled={enviando}>Salvar</button>
        <span role="status">{salvo && 'Salvo. Já vale na loja.'}</span>
        {children}
      </div>
    </>
  )
}
