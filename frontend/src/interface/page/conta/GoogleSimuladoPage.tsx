import { type SubmitEvent, useState } from 'react'
import { useNavigate, useSearchParams } from 'react-router'
import { mensagemDe } from '../../../domain/falha'
import { useModulo } from '../../configuration/module/app.module'
import { rota } from '../../configuration/routes/rota'
import { Aviso } from '../../widget/formulario/Aviso'
import { Campo } from '../../widget/formulario/Campo'
import { SoNaDemonstracao } from '../../widget/pedido/SoNaDemonstracao'

/** Fica no lugar da página do Google. */
export function GoogleSimuladoPage() {
  const { contaService } = useModulo()
  const [parametros] = useSearchParams()
  const navegar = useNavigate()
  const [nome, setNome] = useState('Maria Exemplo')
  const [email, setEmail] = useState('maria@exemplo.com')
  const [aviso, setAviso] = useState('')
  const continuar = async () => {
    try {
      const { codigo } = await contaService.simularGoogle(nome, email)
      await navegar(rota.voltaDoGoogle(codigo, parametros.get('state') ?? ''), { replace: true })
    } catch (motivo) { setAviso(mensagemDe(motivo)) }
  }
  return (
    <div className="entrar">
      <title>Escolha a conta — eCraft</title>
      <SoNaDemonstracao texto="Na loja de verdade, aqui abre a página do Google. Escolha com quem entrar." />
      <section className="cartao-form">
        <h1>Escolha a conta</h1>
        <Aviso texto={aviso} />
        <form className="form" noValidate onSubmit={(evento: SubmitEvent) => { evento.preventDefault(); void continuar() }}>
          <Campo nome="nome" rotulo="Nome" valor={nome} erro={undefined} mudar={setNome} />
          <Campo nome="email" rotulo="E-mail" tipo="email" valor={email} erro={undefined} mudar={setEmail} />
          <button className="btn btn--grande btn--cheio" type="submit">Continuar</button>
        </form>
      </section>
    </div>
  )
}
