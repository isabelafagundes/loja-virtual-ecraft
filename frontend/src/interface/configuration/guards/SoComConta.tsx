import type { ReactNode } from 'react'
import { Navigate, Outlet, useLocation } from 'react-router'
import { useEstado } from '../../util/use-estado'
import { useModulo } from '../module/app.module'
import { rota } from '../routes/rota'

/** Leva a visitante para entrar e a traz de volta. Quem protege os dados é o servidor. */
export function SoComConta({ children = <Outlet /> }: { children?: ReactNode }) {
  const { sessao } = useModulo()
  const { carregando, entrou } = useEstado(sessao)
  const { pathname, search } = useLocation()
  if (carregando) return <p className="carregando" role="status">Carregando…</p>
  return entrou ? children : <Navigate to={rota.entrar(pathname + search)} replace />
}
