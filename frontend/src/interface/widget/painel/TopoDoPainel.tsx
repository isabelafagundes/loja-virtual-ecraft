import { useState } from 'react'
import { Link, NavLink } from 'react-router'
import logo from '../../../assets/webp/logo.webp'
import { mensagemDe } from '../../../domain/falha'
import { useModulo } from '../../configuration/module/app.module'
import { rota } from '../../configuration/routes/rota'
import { useConta } from '../../util/use-conta'
import { useEstado } from '../../util/use-estado'
import { BotaoTamanhoTexto } from '../botao/BotaoTamanhoTexto'
import { Aviso } from '../formulario/Aviso'

const partes = [
  { nome: 'Início', destino: rota.painel.inicio },
  { nome: 'Pedidos', destino: rota.painel.pedidos },
  { nome: 'Mensagens', destino: rota.painel.mensagens },
  { nome: 'Produtos', destino: rota.painel.produtos },
  { nome: 'Estoque', destino: rota.painel.estoque },
  { nome: 'Departamentos', destino: rota.painel.departamentos },
  { nome: 'Pessoas', destino: rota.painel.pessoas },
  { nome: 'Ajustes', destino: rota.painel.ajustes },
]

export function TopoDoPainel() {
  const { sessao } = useModulo()
  const { email } = useEstado(sessao)
  const { sair } = useConta()
  const [aviso, setAviso] = useState('')
  return (
    <header className="topo-painel">
      <div className="wrap">
        <Link className="logo" to={rota.painel.inicio}><img src={logo} alt="eCraft, início do painel" width="1086" height="362" /></Link>
        <strong>Painel da loja</strong>
        <div className="topo-painel-acoes">
          <BotaoTamanhoTexto />
          <Link className="link" to={rota.home}>Ver a loja</Link>
          <button className="link" type="button" onClick={() => { sair().catch((motivo: unknown) => { setAviso(mensagemDe(motivo)) }) }}>Sair <span className="so-leitor">da conta {email}</span></button>
        </div>
        <Aviso texto={aviso} />
      </div>
      <nav aria-label="Painel"><ul className="wrap">
        {partes.map(({ nome, destino }) => <li key={destino}><NavLink to={destino} end={destino === rota.painel.inicio}>{nome}</NavLink></li>)}
      </ul></nav>
    </header>
  )
}
