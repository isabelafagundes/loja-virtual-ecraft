import { useEffect, useRef, useState } from 'react'
import { Link } from 'react-router'
import { CarrosselState } from '../../../application/state/carrossel.state'
import { type Banner, enderecoDaFoto } from '../../../domain/vitrine'
import { useEstado } from '../../util/use-estado'
import { Icone } from '../icone/Icone'

const TROCA_MS = 8000
const ARRASTO_MINIMO = 50

export function Carrossel({ banners }: { banners: Banner[] }) {
  const [state] = useState(() => new CarrosselState(banners.length, window.matchMedia('(prefers-reduced-motion: reduce)').matches))
  const { posicao, pausado } = useEstado(state)
  // Também espera enquanto o mouse ou o foco está no banner, para ninguém perder a leitura.
  const [emUso, setEmUso] = useState(false)
  const outrasFotos = useDepoisDeAbrir()
  const toque = useRef<number | null>(null)

  useEffect(() => {
    if (pausado || emUso) return
    const relogio = setTimeout(() => { state.mover(1) }, TROCA_MS)
    return () => { clearTimeout(relogio) }
  }, [pausado, emUso, posicao, state])

  return (
    <section
      className="hero" aria-roledescription="carrossel" aria-label="Destaques da loja"
      onMouseEnter={() => { setEmUso(true) }} onMouseLeave={() => { setEmUso(false) }}
      onFocus={() => { setEmUso(true) }} onBlur={() => { setEmUso(false) }}
      onTouchStart={(evento) => { toque.current = evento.touches[0]?.clientX ?? null }}
      onTouchEnd={(evento) => {
        const arrasto = (evento.changedTouches[0]?.clientX ?? 0) - (toque.current ?? 0)
        if (banners.length > 1 && toque.current !== null && Math.abs(arrasto) > ARRASTO_MINIMO) state.mover(arrasto < 0 ? 1 : -1)
        toque.current = null
      }}
    >
      <div className="slides" aria-live={pausado ? 'polite' : 'off'}>
        {banners.map((banner, indice) => (
          <Slide key={indice} banner={banner} ativo={indice === posicao} primeiro={indice === 0} comFoto={indice === 0 || indice === posicao || outrasFotos} rotulo={`${indice + 1} de ${banners.length}`} />
        ))}
      </div>
      {banners.length > 1 && (
        <div className="barra-carrossel"><div className="wrap">
          <button className="car-btn" type="button" aria-label="Destaque anterior" onClick={() => { state.mover(-1) }}><Icone nome="anterior" /></button>
          <div className="car-pontos" role="group" aria-label="Escolher destaque">
            {banners.map((_, indice) => (
              <button
                key={indice} type="button" className={indice === posicao ? 'ponto ativo' : 'ponto'}
                aria-label={`Destaque ${indice + 1}`} aria-current={indice === posicao ? 'true' : undefined} onClick={() => { state.irPara(indice) }}
              />
            ))}
          </div>
          <button className="car-btn" type="button" aria-label="Próximo destaque" onClick={() => { state.mover(1) }}><Icone nome="proximo" /></button>
          <button className="car-pausa" type="button" onClick={() => { state.alternarPausa() }}>
            <Icone nome={pausado ? 'tocar' : 'pausar'} />{pausado ? 'Continuar' : 'Pausar'}
          </button>
        </div></div>
      )}
    </section>
  )
}

/** Vira verdadeiro quando o que ela vê primeiro já chegou. Numa conexão lenta, as fotos escondidas atrasavam a primeira. */
function useDepoisDeAbrir(): boolean {
  const [abriu, setAbriu] = useState(false)
  useEffect(() => {
    const relogio = setTimeout(() => { setAbriu(true) }, TROCA_MS / 2)
    return () => { clearTimeout(relogio) }
  }, [])
  return abriu
}

function Slide({ banner, ativo, primeiro, comFoto, rotulo }: { banner: Banner; ativo: boolean; primeiro: boolean; comFoto: boolean; rotulo: string }) {
  const { etiqueta, titulo, destaque, texto, textoBotao, destino, foto, focoX } = banner
  const endereco = enderecoDaFoto(foto.arquivo)
  return (
    <div className={ativo ? 'slide ativo' : 'slide'} role="group" aria-roledescription="destaque" aria-label={rotulo}>
      <div className="hero-foto">
        {comFoto && <img src={endereco} alt={foto.descricao} width="1866" height="842" style={{ objectPosition: `${focoX}% 40%` }} fetchPriority={primeiro ? 'high' : 'low'} />}
        {/* Reflexo atrás do topo de vidro, para ele ter o que mostrar sem cobrir o rosto. */}
        {comFoto && <img className="reflexo" src={endereco} alt="" width="1866" height="842" />}
      </div>
      <div className="wrap"><div className="hero-texto">
        {etiqueta && <span className="etiqueta">{etiqueta}</span>}
        <h2 className="hero-titulo">{titulo} {destaque && <em>{destaque}</em>}</h2>
        {texto && <p className="lead">{texto}</p>}
        <div className="cta"><Link className="btn btn--grande" to={destino}>{textoBotao} <Icone nome="seta" /></Link></div>
      </div></div>
    </div>
  )
}
