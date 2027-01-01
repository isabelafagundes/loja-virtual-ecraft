import { useLayoutEffect } from 'react'
import { Link, Outlet } from 'react-router'
import logo from '../../../assets/webp/logo.webp'
import { rota } from '../../configuration/routes/rota'
import { BotaoTamanhoTexto } from '../../widget/botao/BotaoTamanhoTexto'
import { Icone } from '../../widget/icone/Icone'

/** Ao fechar a compra, o topo fica só com o essencial. */
export function LayoutCompra() {
  useLayoutEffect(() => {
    document.body.dataset.topo = 'simples'
    return () => { delete document.body.dataset.topo }
  }, [])
  return (
    <>
      <header className="topo-simples"><div className="wrap">
        <Link className="logo" to={rota.home}><img src={logo} alt="eCraft, página inicial" width="1086" height="362" /></Link>
        <span className="segura"><Icone nome="escudo" /> Compra segura</span>
        <BotaoTamanhoTexto />
      </div></header>
      <main className="wrap" id="conteudo" tabIndex={-1}><Outlet /></main>
    </>
  )
}
