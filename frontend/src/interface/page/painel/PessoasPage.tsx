import { useState } from 'react'
import { conferirEmail } from '../../../domain/compra'
import type { Administrador } from '../../../domain/painel'
import { useModulo } from '../../configuration/module/app.module'
import { useEnvio } from '../../util/use-envio'
import { useErros } from '../../util/use-erros'
import { useEstado } from '../../util/use-estado'
import { usePainel } from '../../util/use-painel'
import { Aviso } from '../../widget/formulario/Aviso'
import { Campo } from '../../widget/formulario/Campo'
import { Carregado } from '../../widget/painel/Carregado'

export function PessoasPage() {
  const { painel, painelService } = useModulo()
  const recurso = usePainel(painel.administradores, 'administradores', () => painelService.obterAdministradores())
  return (
    <>
      <title>Pessoas — Painel eCraft</title>
      <h1 className="titulo-tela">Quem cuida da loja</h1>
      <p>Estas pessoas entram no painel com o e-mail delas, pelo link ou pelo Google. Todas podem fazer tudo.</p>
      <Carregado recurso={recurso}>{(pessoas) => <Lista pessoas={pessoas} atualizar={recurso.tentarDeNovo} />}</Carregado>
      <Adicionar atualizar={recurso.tentarDeNovo} />
    </>
  )
}

function Lista({ pessoas, atualizar }: { pessoas: Administrador[]; atualizar: () => void }) {
  const { sessao, painelService } = useModulo()
  const { email: meu } = useEstado(sessao)
  const { enviando, aviso, enviar } = useEnvio()
  const [tirar, setTirar] = useState('')
  return (
    <>
      <ul className="enderecos parte">
        {pessoas.map(({ email, nome }) => (
          <li key={email}>
            <p><strong>{nome}</strong>{email}</p>
            {email === meu ? <span>Você</span> : tirar === email ? (
              <div className="atalhos" role="group" aria-label={`Tirar ${nome} da lista?`}>
                <button className="btn" type="button" autoFocus disabled={enviando} onClick={() => { void enviar(async () => { await painelService.removerAdministrador(email); setTirar(''); atualizar() }) }}>Sim, tirar {nome}</button>
                <button className="btn btn--sec" type="button" onClick={() => { setTirar('') }}>Cancelar</button>
              </div>
            ) : <button className="link" type="button" onClick={() => { setTirar(email) }}>Tirar <span className="so-leitor">{nome}</span></button>}
          </li>
        ))}
      </ul>
      <Aviso texto={aviso} />
    </>
  )
}

function Adicionar({ atualizar }: { atualizar: () => void }) {
  const { painelService } = useModulo()
  const [nome, setNome] = useState('')
  const [email, setEmail] = useState('')
  const [pronto, setPronto] = useState('')
  const { formulario, erros, conferir, limpar } = useErros<'nome' | 'email'>({})
  const { enviando, aviso, enviar } = useEnvio(conferir)
  return (
    <section className="cartao-form parte estreito" aria-labelledby="titulo-adicionar">
      <h2 id="titulo-adicionar">Adicionar uma pessoa</h2>
      <form ref={formulario} className="form" noValidate onSubmit={(evento) => {
        evento.preventDefault()
        setPronto('')
        if (!conferir({ ...(nome.trim() ? {} : { nome: 'Escreva o nome da pessoa.' }), ...conferirEmail(email) })) return
        void enviar(async () => {
          await painelService.cadastrarAdministrador(email.trim(), nome)
          setPronto(`${nome.trim()} já pode entrar com ${email.trim()}.`)
          setNome('')
          setEmail('')
          atualizar()
        })
      }}>
        <Campo nome="nome" rotulo="Nome" maximo={80} valor={nome} erro={erros.nome} mudar={(novo) => { limpar('nome'); setNome(novo) }} />
        <Campo nome="email" rotulo="E-mail" tipo="email" maximo={254} valor={email} erro={erros.email} mudar={(novo) => { limpar('email'); setEmail(novo) }} />
        <Aviso texto={aviso} />
        <p role="status">{pronto}</p>
        <button className="btn btn--grande" type="submit" disabled={enviando}>Adicionar</button>
      </form>
    </section>
  )
}
