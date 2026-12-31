import { useEffect, useEffectEvent } from 'react'
import { formatarCep } from '../../../domain/cep'
import type { Destino } from '../../../domain/compra'
import type { EnderecoDaConta } from '../../../domain/conta'
import { useDadosDaConta } from '../../util/use-conta'
import { EnderecoDeEntrega } from './EnderecoDeEntrega'

/** Para quem entrou: um toque preenche tudo. Se a conta não responder, ela escreve como sempre. */
export function EnderecosGuardados({ cep, destino, usar }: { cep: string; destino: Destino; usar: (endereco: EnderecoDaConta) => void }) {
  const recurso = useDadosDaConta()
  const enderecos = recurso.situacao === 'pronto' ? recurso.dado.enderecos : []
  const aoChegar = useEffectEvent(() => {
    if (destino.numero) return
    // O CEP que ela já calculou no carrinho manda.
    const sugerido = cep ? enderecos.find((endereco) => formatarCep(endereco.cep) === formatarCep(cep)) : enderecos.find(({ principal }) => principal)
    if (sugerido) usar(sugerido)
  })
  const quantos = enderecos.length
  useEffect(() => { if (quantos > 0) aoChegar() }, [quantos])
  if (quantos === 0) return null
  const usado = (endereco: EnderecoDaConta) => formatarCep(endereco.cep) === formatarCep(cep) && endereco.rua === destino.rua && endereco.numero === destino.numero && endereco.complemento === destino.complemento
  return (
    <fieldset className="escolhas">
      <legend>Seus endereços</legend>
      {enderecos.map((endereco) => (
        <label key={endereco.id} className="escolha">
          <input type="radio" name="endereco-guardado" checked={usado(endereco)} onChange={() => { usar(endereco) }} />
          <span><EnderecoDeEntrega destino={endereco} /></span>
        </label>
      ))}
    </fieldset>
  )
}
