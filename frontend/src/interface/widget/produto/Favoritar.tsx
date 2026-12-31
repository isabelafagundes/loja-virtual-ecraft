import { useState } from 'react'
import { useLocation, useNavigate } from 'react-router'
import { mensagemDe } from '../../../domain/falha'
import { useModulo } from '../../configuration/module/app.module'
import { rota } from '../../configuration/routes/rota'
import { useEstado } from '../../util/use-estado'
import { Icone } from '../icone/Icone'

/** Sem conta, leva para entrar. O produto já volta favoritado. */
export function Favoritar({ endereco, titulo }: { endereco: string; titulo: string }) {
  const { sessao, contaService } = useModulo()
  const { entrou, favoritos } = useEstado(sessao)
  const { pathname, search } = useLocation()
  const navegar = useNavigate()
  const [falha, setFalha] = useState('')
  const guardado = favoritos.includes(endereco)
  const texto = guardado ? 'Favoritado' : 'Favoritar'
  const irEntrar = () => navegar(rota.entrar(pathname + search, endereco))
  const alternar = async () => {
    if (!entrou) return irEntrar()
    setFalha('')
    sessao.favoritar(endereco, !guardado)
    try { await (guardado ? contaService.desfavoritar(endereco) : contaService.favoritar(endereco)) } catch (motivo) {
      if (sessao.perdeu(motivo)) return irEntrar()
      sessao.favoritar(endereco, guardado)
      setFalha(mensagemDe(motivo))
    }
  }
  return (
    <>
      <button className="fav" type="button" aria-pressed={guardado} aria-label={`${texto}: ${titulo}`} onClick={() => { void alternar() }}><Icone nome="coracao" /><span>{texto}</span></button>
      <span className="fav-falha" role="alert">{falha}</span>
    </>
  )
}
