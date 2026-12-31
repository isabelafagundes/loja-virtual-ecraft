import { type SubmitEvent, useEffect, useRef, useState } from 'react'
import { Link, useLocation, useNavigate, useSearchParams } from 'react-router'
import { enderecoDaFotoPequena, type ResumoProduto } from '../../../domain/vitrine'
import { useModulo } from '../../configuration/module/app.module'
import { rota } from '../../configuration/routes/rota'
import { Icone } from '../icone/Icone'

const ESPERA_MS = 200

export function Busca() {
  const { pathname } = useLocation()
  const [parametros] = useSearchParams()
  const buscado = pathname === '/busca' ? parametros.get('q') ?? '' : ''
  // Ao mudar de página, o campo recomeça com o que foi buscado nela.
  return <CampoDeBusca key={`${pathname}?${buscado}`} buscado={buscado} />
}

function CampoDeBusca({ buscado }: { buscado: string }) {
  const { vitrineService } = useModulo()
  const navegar = useNavigate()
  const campo = useRef<HTMLInputElement>(null)
  const [texto, setTexto] = useState(buscado)
  const [aberta, setAberta] = useState(false)
  const [maisBuscados, setMaisBuscados] = useState<string[]>([])
  const [achados, setAchados] = useState<{ texto: string; produtos: ResumoProduto[] } | null>(null)
  const procurado = texto.trim()

  useEffect(() => {
    if (!aberta || procurado) return
    let ativo = true
    // Sem as sugestões a busca continua funcionando, então a falha não aparece.
    vitrineService.obterMaisBuscados().then((termos) => { if (ativo) setMaisBuscados(termos) }, () => {})
    return () => { ativo = false }
  }, [aberta, procurado, vitrineService])

  useEffect(() => {
    if (!aberta || !procurado) return
    let ativo = true
    const espera = setTimeout(() => {
      vitrineService.sugerir(procurado).then((produtos) => { if (ativo) setAchados({ texto: procurado, produtos }) }, () => {})
    }, ESPERA_MS)
    return () => { ativo = false; clearTimeout(espera) }
  }, [aberta, procurado, vitrineService])

  const buscar = (evento: SubmitEvent) => {
    evento.preventDefault()
    if (!procurado) { campo.current?.focus(); return }
    setAberta(false)
    campo.current?.blur()
    vitrineService.registrarBusca(procurado).catch(() => {})
    void navegar(rota.busca(procurado))
  }

  const semResultado = achados?.texto === procurado && achados.produtos.length === 0
  const temPainel = aberta && (procurado ? achados !== null : maisBuscados.length > 0)
  return (
    <form
      className="busca" role="search" onSubmit={buscar}
      onBlur={(evento) => { if (!evento.currentTarget.contains(evento.relatedTarget)) setAberta(false) }}
      onKeyDown={(evento) => {
        if (evento.key !== 'Escape' || !temPainel) return
        evento.preventDefault() // o navegador apagaria o texto digitado
        campo.current?.focus()
        setAberta(false)
      }}
    >
      <label className="so-leitor" htmlFor="busca">Buscar produtos</label>
      <input
        ref={campo} id="busca" type="search" maxLength={100} placeholder="O que procura?" autoComplete="off" value={texto}
        onFocus={() => { setAberta(true) }} onClick={() => { setAberta(true) }}
        onChange={(evento) => { setTexto(evento.target.value); setAberta(true) }}
      />
      <button type="submit"><Icone nome="lupa" /><span>Buscar</span></button>
      {temPainel && (
        // O toque não pode tirar o foco do campo antes de abrir o link.
        <div className="sugestoes" onMouseDown={(evento) => { evento.preventDefault() }}>
          {!procurado && <p>Mais buscados</p>}
          {!procurado && maisBuscados.map((termo) => (
            <Link key={termo} to={rota.busca(termo)} onClick={() => { setAberta(false) }}><Icone nome="lupa" />{termo}</Link>
          ))}
          {procurado && achados?.produtos.map(({ endereco, titulo, foto }) => (
            <Link key={endereco} to={rota.produto(endereco)} onClick={() => { setAberta(false) }}>
              <span className="mini-foto"><img src={enderecoDaFotoPequena(foto.arquivo)} alt="" width="46" height="46" /></span>{titulo}
            </Link>
          ))}
          {semResultado && <p>Nada com esse nome ainda. Tente outra palavra.</p>}
        </div>
      )}
    </form>
  )
}
