import { Icone } from '../icone/Icone'

/** O que deu errado no envio. O leitor de tela lê assim que aparece. */
export function Aviso({ texto }: { texto: string }) {
  return <div role="alert">{texto && <p className="campo-erro"><Icone nome="alerta" /><span>{texto}</span></p>}</div>
}
