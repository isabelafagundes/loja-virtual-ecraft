import { useEffect, useInsertionEffect, useRef } from 'react'
import { Outlet, ScrollRestoration, useLocation } from 'react-router'
import { variaveisDoTema } from '../../../domain/tema/tema'
import { useModulo } from '../../configuration/module/app.module'
import { rota } from '../../configuration/routes/rota'
import { useSincronizarConta } from '../../util/use-conta'
import { useEstado } from '../../util/use-estado'
import { Ajuda } from '../../widget/ajuda/Ajuda'

/** O que vale em todas as telas, com o topo completo ou com o simples. */
export function Raiz() {
  const { tamanhoTexto, menu, carrinho, ajuda } = useModulo()
  const { pathname } = useLocation()
  const nivel = useEstado(tamanhoTexto)
  useSincronizarConta()
  const naHome = pathname === rota.home

  // Antes de qualquer medida: o topo calcula a própria altura, e ela depende do tema.
  useInsertionEffect(() => {
    for (const [nome, valor] of Object.entries(variaveisDoTema(nivel))) document.documentElement.style.setProperty(nome, valor)
  }, [nivel])
  useInsertionEffect(() => { document.body.dataset.pagina = naHome ? 'home' : 'interna' }, [naHome])
  useEffect(() => {
    // Outra aba mudou o carrinho.
    const reler = () => { carrinho.reler() }
    window.addEventListener('storage', reler)
    return () => { window.removeEventListener('storage', reler) }
  }, [carrinho])
  useEffect(() => { menu.fechar() }, [pathname, menu])

  // Ao trocar de página, o foco vai para o conteúdo. Trocar o subdepartamento é só um filtro.
  const pagina = pathname.startsWith('/departamento/') ? pathname.split('/', 3).join('/') : pathname
  const anterior = useRef(pagina)
  useEffect(() => {
    if (anterior.current === pagina) return
    anterior.current = pagina
    // Quem abriu a ajuda enquanto a página trocava continua nela.
    if (!ajuda.atual()) document.getElementById('conteudo')?.focus({ preventScroll: true })
  }, [pagina, ajuda])

  return (
    <>
      <a className="pular" href="#conteudo">Pular para o conteúdo</a>
      <Outlet />
      <Ajuda />
      {/* A primeira página de cada visita tem sempre a chave "default": sem o endereço, uma herdaria a rolagem da outra. */}
      <ScrollRestoration getKey={({ key, pathname, search }) => (key === 'default' ? pathname + search : key)} />
    </>
  )
}
