import { useEffect, useLayoutEffect, useRef, useState } from 'react'
import { Link, NavLink, useLocation } from 'react-router'
import logo from '../../../assets/webp/logo.webp'
import { contarPecas } from '../../../application/state/carrinho.state'
import { useModulo } from '../../configuration/module/app.module'
import { rota } from '../../configuration/routes/rota'
import { useEstado } from '../../util/use-estado'
import { useMoldura } from '../../util/use-moldura'
import { Icone } from '../icone/Icone'
import { Busca } from './Busca'

/** Fica preso no alto. Ao rolar, encolhe para uma linha e os departamentos vão para o botão Menu. */
export function Topo() {
  const { menu, carrinho } = useModulo()
  const aberto = useEstado(menu)
  const pecas = contarPecas(useEstado(carrinho))
  const conta = useAtalhoDaConta()
  const topo = useRef<HTMLElement>(null)
  const [rolou, setRolou] = useState(false)

  useEffect(() => {
    // Limites diferentes para encolher e voltar: no mesmo ponto, o topo ficaria piscando.
    const aoRolar = () => { setRolou((era) => window.scrollY > (era ? 120 : 260)) }
    aoRolar()
    window.addEventListener('scroll', aoRolar, { passive: true })
    return () => { window.removeEventListener('scroll', aoRolar) }
  }, [])

  useEffect(() => { menu.fechar() }, [rolou, menu])

  useLayoutEffect(() => {
    const elemento = topo.current
    if (!elemento || rolou) return
    const medir = () => { document.documentElement.style.setProperty('--topo-h', `${elemento.offsetHeight}px`) }
    const observador = new ResizeObserver(medir)
    observador.observe(elemento)
    medir()
    return () => { observador.disconnect() }
  }, [rolou])

  useEffect(() => {
    if (!aberto) return
    const tecla = (evento: KeyboardEvent) => { if (evento.key === 'Escape') menu.fechar() }
    document.addEventListener('keydown', tecla)
    return () => { document.removeEventListener('keydown', tecla) }
  }, [aberto, menu])

  return (
    <div className="topo-caixa">
      <header ref={topo} className={rolou ? 'topo rolou' : 'topo'}>
        <div className="topo-fundo"><div className="wrap topo-linha">
          <Link className="logo" to={rota.home}><img src={logo} alt="eCraft, página inicial" width="1086" height="362" /></Link>
          <Busca />
          <div className="acoes">
            <Link className="acao esconde-mobile" to={conta.destino}><Icone nome="usuario" /><span className="txt">{conta.nome}</span></Link>
            <Link className="acao esconde-mobile" to={rota.favoritos}><Icone nome="coracao" /><span className="txt">Favoritos</span></Link>
            <Link className="acao" to={rota.carrinho}><Icone nome="carrinho" /><span className="txt">Carrinho</span>{' '}{pecas > 0 && <span className="num">{pecas}{' '}<span className="so-leitor">{pecas === 1 ? 'item' : 'itens'}</span></span>}</Link>
            <button className="acao btn-menu" type="button" aria-expanded={aberto} aria-controls="departamentos" onClick={() => { menu.alternar() }}>
              <Icone nome="menu" /><span className="txt">Menu</span>
            </button>
          </div>
        </div></div>
        <Departamentos aberto={aberto} />
      </header>
    </div>
  )
}

/** Quem entra volta para a página em que estava. Do início, vai para a conta. */
function useAtalhoDaConta(): { nome: string; destino: string } {
  const { sessao } = useModulo()
  const { entrou } = useEstado(sessao)
  const { pathname, search } = useLocation()
  if (entrou) return { nome: 'Minha conta', destino: rota.conta }
  const semVolta = pathname === rota.home || pathname.startsWith(rota.entrar())
  return { nome: 'Entrar', destino: rota.entrar(semVolta ? '' : pathname + search) }
}

function Departamentos({ aberto }: { aberto: boolean }) {
  const { menu } = useModulo()
  const conta = useAtalhoDaConta()
  const departamentos = useMoldura()?.departamentos ?? []
  const fechar = () => { menu.fechar() }
  return (
    <nav className={aberto ? 'deptos aberto' : 'deptos'} id="departamentos" aria-label="Departamentos">
      <div className="wrap"><ul>
        {departamentos.map(({ id, nome }) => <li key={id}><NavLink to={rota.departamento(id)} onClick={fechar}>{nome}</NavLink></li>)}
        <li><NavLink className="saldao" to={rota.saldao} onClick={fechar}><Icone nome="etiqueta" />Saldão</NavLink></li>
        <li className="so-gaveta"><NavLink to={conta.destino} onClick={fechar}><Icone nome="usuario" />{conta.nome}</NavLink></li>
        <li className="so-gaveta"><NavLink to={rota.favoritos} onClick={fechar}><Icone nome="coracao" />Favoritos</NavLink></li>
      </ul></div>
    </nav>
  )
}
