import { useEffect, useEffectEvent, useRef, useState } from 'react'
import { useSearchParams } from 'react-router'
import { mensagemDe } from '../../../domain/falha'
import { useModulo } from '../../configuration/module/app.module'
import { useConta } from '../../util/use-conta'
import { NaoEntrou } from './EntrarPorLinkPage'

/** O Google devolve a cliente para cá, com um código que serve uma vez. */
export function VoltaDoGooglePage() {
  const [parametros] = useSearchParams()
  const codigo = parametros.get('code') ?? ''
  const { contaService } = useModulo()
  const { entrar } = useConta()
  const [recusa, setRecusa] = useState(codigo ? '' : 'Você não terminou de entrar pelo Google.')
  const enviado = useRef(false)
  const concluir = useEffectEvent(() => {
    if (enviado.current || !codigo) return
    enviado.current = true
    entrar((itens) => contaService.entrarPorGoogle(codigo, parametros.get('state') ?? '', itens)).catch((motivo: unknown) => { setRecusa(mensagemDe(motivo)) })
  })
  useEffect(() => { concluir() }, [])
  return recusa ? <NaoEntrou motivo={recusa} /> : <p className="carregando" role="status">Entrando…</p>
}
