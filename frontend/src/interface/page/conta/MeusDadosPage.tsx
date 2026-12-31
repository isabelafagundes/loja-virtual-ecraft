import { useState } from 'react'
import { useNavigate } from 'react-router'
import { conferirDadosDaConta, formatarTelefone } from '../../../domain/compra'
import type { Conta } from '../../../domain/conta'
import { useModulo } from '../../configuration/module/app.module'
import { rota } from '../../configuration/routes/rota'
import { useDadosDaConta } from '../../util/use-conta'
import { useErros } from '../../util/use-erros'
import { useEnvio } from '../../util/use-envio'
import { Falhou } from '../../widget/estado/Falhou'
import { Aviso } from '../../widget/formulario/Aviso'
import { Campo } from '../../widget/formulario/Campo'
import { Migalhas } from '../../widget/produto/Migalhas'

export function MeusDadosPage() {
  const recurso = useDadosDaConta()
  if (recurso.situacao === 'falhou') return <Falhou {...recurso} />
  if (recurso.situacao === 'carregando') return <p className="carregando" role="status">Carregando…</p>
  return <Formulario conta={recurso.dado} />
}

function Formulario({ conta }: { conta: Conta }) {
  const { contaService, sessao } = useModulo()
  const navegar = useNavigate()
  const [nome, setNome] = useState(conta.nome)
  const [telefone, setTelefone] = useState(formatarTelefone(conta.telefone))
  const { formulario, erros, conferir, limpar } = useErros<'nome' | 'telefone'>({})
  const { enviando, aviso, enviar } = useEnvio(conferir)
  return (
    <div className="uma">
      <title>Mudar meus dados — eCraft</title>
      <Migalhas caminho={[{ nome: 'Minha conta', destino: rota.conta }, { nome: 'Mudar meus dados' }]} />
      <section className="cartao-form">
        <h1>Mudar meus dados</h1>
        <p>O e-mail da conta é {conta.email}. Para usar outro, entre com ele.</p>
        <form ref={formulario} className="form" noValidate onSubmit={(evento) => {
          evento.preventDefault()
          if (!conferir(conferirDadosDaConta(nome, telefone))) return
          void enviar(async () => {
            await contaService.mudarDados(nome, telefone)
            sessao.renomear(nome.trim())
            await navegar(rota.conta)
          })
        }}>
          <Campo nome="nome" rotulo="Nome completo" completar="name" maximo={120} valor={nome} erro={erros.nome} mudar={(novo) => { limpar('nome'); setNome(novo) }} />
          <Campo nome="telefone" rotulo="Celular com DDD" opcional tipo="tel" completar="tel-national" formatar={formatarTelefone} valor={telefone} erro={erros.telefone} mudar={(novo) => { limpar('telefone'); setTelefone(novo) }} />
          <Aviso texto={aviso} />
          <button className="btn btn--grande btn--cheio" type="submit" disabled={enviando}>Salvar</button>
        </form>
      </section>
    </div>
  )
}
