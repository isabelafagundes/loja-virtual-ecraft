import { useEffect, useRef } from 'react'
import { Link } from 'react-router'
import { useModulo } from '../../configuration/module/app.module'
import { rota } from '../../configuration/routes/rota'
import { useEstado } from '../../util/use-estado'
import { Icone } from '../icone/Icone'

export function Ajuda() {
  const { ajuda } = useModulo()
  const aberta = useEstado(ajuda)
  const botao = useRef<HTMLButtonElement>(null)
  const painel = useRef<HTMLElement>(null)

  useEffect(() => {
    if (!aberta) return
    painel.current?.focus()
    const tecla = (evento: KeyboardEvent) => { if (evento.key === 'Escape') { ajuda.fechar(); botao.current?.focus() } }
    document.addEventListener('keydown', tecla)
    return () => { document.removeEventListener('keydown', tecla) }
  }, [aberta, ajuda])

  const fechar = () => { ajuda.fechar() }
  return (
    <>
      <button ref={botao} className="ajuda-btn" type="button" aria-expanded={aberta} aria-controls="ajuda-painel" onClick={() => { ajuda.alternar() }}>
        <Icone nome="ajuda" /><span className="longo">Precisa de ajuda?</span><span className="curto">Ajuda</span>
      </button>
      <section ref={painel} className={aberta ? 'ajuda-painel aberto' : 'ajuda-painel'} id="ajuda-painel" role="dialog" aria-labelledby="ajuda-titulo" tabIndex={-1}>
        <h2 id="ajuda-titulo">Como podemos ajudar?</h2>
        <p>Escolha uma opção:</p>
        <ul>
          <li><Link to={rota.ajuda('comprar')} onClick={fechar}>Como comprar, passo a passo <Icone nome="seta" /></Link></li>
          <li><Link to={rota.ajuda('pix')} onClick={fechar}>Como pagar com Pix <Icone nome="seta" /></Link></li>
          <li><Link to={rota.ajuda('acompanhar')} onClick={fechar}>Como acompanhar meu pedido <Icone nome="seta" /></Link></li>
          <li><Link to={rota.ajuda('duvidas')} onClick={fechar}>Dúvidas frequentes <Icone nome="seta" /></Link></li>
          <li><Link className="zap" to={rota.ajuda('contato')} onClick={fechar}><Icone nome="telefone" /> Falar com a gente</Link></li>
        </ul>
        <button className="fechar" type="button" onClick={() => { ajuda.fechar(); botao.current?.focus() }}>Fechar</button>
      </section>
    </>
  )
}
