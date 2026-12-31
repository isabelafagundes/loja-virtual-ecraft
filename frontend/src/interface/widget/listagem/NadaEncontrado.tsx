import { useEffect, useState } from 'react'
import { Link } from 'react-router'
import { useModulo } from '../../configuration/module/app.module'
import { rota } from '../../configuration/routes/rota'
import { useMoldura } from '../../util/use-moldura'
import { Vazio } from '../estado/Vazio'

export function NadaEncontrado({ busca }: { busca: string }) {
  const { vitrineService } = useModulo()
  const departamentos = useMoldura()?.departamentos ?? []
  const [maisBuscados, setMaisBuscados] = useState<string[]>([])
  useEffect(() => {
    let ativo = true
    vitrineService.obterMaisBuscados().then((termos) => { if (ativo) setMaisBuscados(termos) }, () => {})
    return () => { ativo = false }
  }, [vitrineService])

  return (
    <Vazio principal titulo={busca ? `Não achamos nada para “${busca}”` : 'O que você procura?'} texto="Confira se a palavra está certa ou escolha um departamento.">
      <div className="atalhos">{departamentos.map(({ id, nome }) => <Link key={id} className="btn btn--sec" to={rota.departamento(id)}>{nome}</Link>)}</div>
      {maisBuscados.length > 0 && (
        <>
          <h2 className="vazio-sub">Mais buscados</h2>
          <div className="atalhos">{maisBuscados.map((termo) => <Link key={termo} className="btn btn--sec" to={rota.busca(termo)}>{termo}</Link>)}</div>
        </>
      )}
    </Vazio>
  )
}
