import { type SubmitEvent, useState } from 'react'
import { Link, Navigate, useSearchParams } from 'react-router'
import google from '../../../assets/svg/google.svg'
import type { DepoisDeEntrar } from '../../../domain/conta'
import { conferirEmail } from '../../../domain/compra'
import { mensagemDe } from '../../../domain/falha'
import { useModulo } from '../../configuration/module/app.module'
import { rota } from '../../configuration/routes/rota'
import { useErros } from '../../util/use-erros'
import { useEstado } from '../../util/use-estado'
import { useIrPara } from '../../util/use-ir-para'
import { Aviso } from '../../widget/formulario/Aviso'
import { Campo } from '../../widget/formulario/Campo'
import { SoNaDemonstracao } from '../../widget/pedido/SoNaDemonstracao'

/** Entrar e criar a conta são a mesma coisa. Não há senha. */
export function EntrarPage() {
  const { sessao } = useModulo()
  const { entrou } = useEstado(sessao)
  const [parametros] = useSearchParams()
  const volta = parametros.get('volta') ?? ''
  const depois = { volta, favorito: parametros.get('favorito') ?? '' }
  const [enviado, setEnviado] = useState<{ email: string; linkSimulado?: string }>()
  if (entrou) return <Navigate to={volta.startsWith('/') && !volta.startsWith('//') ? volta : rota.conta} replace />
  return (
    <div className="entrar cartao-form">
      <title>Entrar — eCraft</title>
      {enviado ? <OlheOEmail {...enviado} usarOutro={() => { setEnviado(undefined) }} /> : <Formulario depois={depois} enviado={setEnviado} />}
    </div>
  )
}

function Formulario({ depois, enviado }: { depois: DepoisDeEntrar; enviado: (resposta: { email: string; linkSimulado?: string }) => void }) {
  const { contaService } = useModulo()
  const irPara = useIrPara()
  const [email, setEmail] = useState('')
  const [aviso, setAviso] = useState('')
  const [enviando, setEnviando] = useState(false)
  const { formulario, erros, conferir, limpar } = useErros<'email'>({})
  const tentar = async (chamar: () => Promise<void>) => {
    setEnviando(true)
    setAviso('')
    try { await chamar() } catch (motivo) {
      setAviso(mensagemDe(motivo))
      setEnviando(false)
    }
  }
  return (
    <>
      <h1>Entrar na sua conta</h1>
      <p>{depois.favorito ? 'Para guardar seus favoritos, entre na sua conta.' : 'Veja seus pedidos e favoritos.'} Não precisa de senha: mandamos um link para o seu e-mail. Se for a primeira vez, a conta é criada na hora.</p>
      <Aviso texto={aviso} />
      <form ref={formulario} className="form" noValidate onSubmit={(evento: SubmitEvent) => {
        evento.preventDefault()
        if (!conferir(conferirEmail(email))) return
        void tentar(async () => { enviado({ email: email.trim(), ...await contaService.pedirLink(email, depois) }) })
      }}>
        <Campo nome="email" rotulo="Seu e-mail" tipo="email" completar="email" maximo={254} valor={email} erro={erros.email} mudar={(novo) => { limpar('email'); setEmail(novo) }} />
        <button className="btn btn--grande btn--cheio" type="submit" disabled={enviando}>Receber o link por e-mail</button>
      </form>
      <p className="ou"><span>ou</span></p>
      <button className="btn btn--grande btn--sec btn--cheio" type="button" disabled={enviando} onClick={() => { void tentar(async () => { await irPara((await contaService.irParaGoogle(depois)).endereco) }) }}>
        <img className="logo-google" src={google} alt="" width="24" height="24" /> Entrar com o Google
      </button>
    </>
  )
}

function OlheOEmail({ email, linkSimulado, usarOutro }: { email: string; linkSimulado?: string; usarOutro: () => void }) {
  return (
    <>
      <h1 tabIndex={-1} ref={(titulo) => { titulo?.focus() }}>Olhe o seu e-mail</h1>
      <p>Mandamos um link para <strong>{email}</strong>. Toque nele para entrar. Se não achar, veja na pasta de spam.</p>
      {linkSimulado && (
        <SoNaDemonstracao texto="Nenhum e-mail foi enviado de verdade."><Link className="btn btn--sec" to={linkSimulado}>Abrir o link do e-mail</Link></SoNaDemonstracao>
      )}
      <button className="link" type="button" onClick={usarOutro}>Usar outro e-mail</button>
    </>
  )
}
