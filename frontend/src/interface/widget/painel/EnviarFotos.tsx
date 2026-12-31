import { useId, useState } from 'react'
import { mensagemDe } from '../../../domain/falha'
import type { Foto } from '../../../domain/vitrine'
import { useModulo } from '../../configuration/module/app.module'
import { Aviso } from '../formulario/Aviso'

/** Envia uma por vez, na ordem escolhida. Uma foto recusada não atrapalha as outras. */
export function EnviarFotos({ rotulo, varias = false, receber }: { rotulo: string; varias?: boolean; receber: (foto: Foto) => void }) {
  const { painelService } = useModulo()
  const id = useId()
  const [andamento, setAndamento] = useState('')
  const [aviso, setAviso] = useState('')
  const enviar = async (arquivos: File[]) => {
    const recusadas: string[] = []
    setAviso('')
    for (const [posicao, arquivo] of arquivos.entries()) {
      setAndamento(arquivos.length > 1 ? `Enviando a foto ${posicao + 1} de ${arquivos.length}…` : 'Enviando a foto…')
      try { receber(await painelService.enviarFoto(arquivo)) } catch (motivo) { recusadas.push(`${arquivo.name}: ${mensagemDe(motivo)}`) }
    }
    setAndamento('')
    setAviso(recusadas.join(' '))
  }
  return (
    <div className="enviar-fotos">
      <input id={id} className="so-leitor" type="file" accept="image/*" multiple={varias} disabled={andamento !== ''} onChange={({ target }) => {
        const arquivos = [...target.files ?? []]
        // Permite escolher o mesmo arquivo outra vez.
        target.value = ''
        void enviar(arquivos)
      }} />
      <label className="btn btn--sec" htmlFor={id}>{rotulo}</label>
      <p role="status">{andamento}</p>
      <Aviso texto={aviso} />
    </div>
  )
}
