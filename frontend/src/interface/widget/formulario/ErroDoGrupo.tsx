import { Icone } from '../icone/Icone'

/** O aviso de um grupo de escolhas, que não é um campo de texto. */
export function ErroDoGrupo({ id, texto }: { id: string; texto: string | undefined }) {
  return <p className="campo-erro" id={id}>{texto && <><Icone nome="alerta" /><span>{texto}</span></>}</p>
}
