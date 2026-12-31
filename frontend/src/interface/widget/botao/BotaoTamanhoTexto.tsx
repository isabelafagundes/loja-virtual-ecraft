import { useModulo } from '../../configuration/module/app.module'
import { useEstado } from '../../util/use-estado'

const NOMES = ['normal', 'grande', 'muito grande'] as const

export function BotaoTamanhoTexto() {
  const { tamanhoTexto } = useModulo()
  const nivel = useEstado(tamanhoTexto)
  return (
    <>
      <button className="zoom-link" type="button" onClick={() => { tamanhoTexto.aumentar() }}>
        <b aria-hidden="true">A+</b> Aumentar letra
      </button>
      <span className="so-leitor" role="status">Tamanho da letra: {NOMES[nivel]}</span>
    </>
  )
}
