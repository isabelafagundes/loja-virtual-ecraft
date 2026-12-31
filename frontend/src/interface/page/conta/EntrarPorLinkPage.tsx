import { useState } from 'react'
import { Link, useParams } from 'react-router'
import { mensagemDe } from '../../../domain/falha'
import { useModulo } from '../../configuration/module/app.module'
import { rota } from '../../configuration/routes/rota'
import { useConta } from '../../util/use-conta'
import { Vazio } from '../../widget/estado/Vazio'

/**
 * Aberta pelo e-mail. O link só é gasto quando ela aperta o botão: alguns programas
 * de e-mail abrem os links sozinhos, para procurar vírus.
 */
export function EntrarPorLinkPage() {
  const { codigo = '' } = useParams()
  const { contaService } = useModulo()
  const { entrar } = useConta()
  const [entrando, setEntrando] = useState(false)
  const [recusa, setRecusa] = useState('')
  if (recusa) return <NaoEntrou motivo={recusa} />
  return (
    <div className="entrar cartao-form">
      <title>Entrar — eCraft</title>
      <h1>Falta só um toque</h1>
      <p>Aperte o botão para entrar na sua conta neste aparelho.</p>
      <button className="btn btn--grande btn--cheio" type="button" disabled={entrando} onClick={() => {
        setEntrando(true)
        entrar((itens) => contaService.entrarPorLink(codigo, itens)).catch((motivo: unknown) => { setRecusa(mensagemDe(motivo)) })
      }}>Entrar na minha conta</button>
    </div>
  )
}

export function NaoEntrou({ motivo }: { motivo: string }) {
  return (
    <div className="tela-vazia" role="alert">
      <title>Entrar — eCraft</title>
      <Vazio principal titulo="Não deu para entrar" texto={motivo}><Link className="btn btn--grande" to={rota.entrar()}>Tentar de novo</Link></Vazio>
    </div>
  )
}
