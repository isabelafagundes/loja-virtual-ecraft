import { type RefObject, useRef, useState } from 'react'
import type { Local } from '../../domain/compra'
import { Falha } from '../../domain/falha'
import { useModulo } from '../configuration/module/app.module'

const PROCURANDO = 'Procurando o endereço…'

/** Completa a rua pelo CEP. Uma resposta atrasada não troca o endereço de um CEP mais novo. */
export function useBuscaDeCep(formulario: RefObject<HTMLFormElement | null>, receber: (local: Local, cep: string) => void, procurando = false) {
  const { compraService } = useModulo()
  const [situacao, setSituacao] = useState(procurando ? PROCURANDO : '')
  const vez = useRef(0)
  return {
    situacao,
    parar: () => { vez.current++; setSituacao('') },
    buscar: (cep: string, focar: boolean) => {
      const minha = ++vez.current
      if (focar) setSituacao(PROCURANDO)
      compraService.buscarCep(cep).then((local) => {
        if (minha !== vez.current) return
        receber(local, cep)
        setSituacao(local.rua ? 'Achamos o endereço. Agora só falta o número.' : 'Achamos a cidade. Complete a rua e o bairro.')
        if (focar) formulario.current?.querySelector<HTMLInputElement>(local.rua ? '#numero' : '#rua')?.focus()
      }, (erro: unknown) => {
        if (minha === vez.current) setSituacao(erro instanceof Falha && erro.codigo.startsWith('CEP_') ? erro.message : 'Não deu para buscar o endereço agora. Pode escrever nos campos abaixo.')
      })
    },
  }
}
