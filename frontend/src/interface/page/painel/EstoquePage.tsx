import { Link, useSearchParams } from 'react-router'
import type { LinhaDoEstoque } from '../../../domain/painel'
import { useModulo } from '../../configuration/module/app.module'
import { rota } from '../../configuration/routes/rota'
import { usePainel } from '../../util/use-painel'
import { Carregado } from '../../widget/painel/Carregado'

export function EstoquePage() {
  const { painel, painelService } = useModulo()
  const [busca, setBusca] = useSearchParams()
  const texto = busca.get('q') ?? ''
  const baixo = busca.get('baixo') === '1'
  const recurso = usePainel(painel.estoque, `${baixo}|${texto}`, () => painelService.obterEstoque(texto, baixo), 'estoque')
  return (
    <>
      <title>Estoque — Painel eCraft</title>
      <h1 className="titulo-tela">Estoque</h1>
      <form className="busca-painel" role="search" key={`${baixo}|${texto}`} onSubmit={(evento) => {
        evento.preventDefault()
        const dados = new FormData(evento.currentTarget)
        const nova = String(dados.get('q')).trim()
        setBusca({ ...(nova && { q: nova }), ...(dados.get('baixo') && { baixo: '1' }) })
      }}>
        <div className="campo"><label htmlFor="q">Nome ou código</label><input id="q" name="q" type="search" defaultValue={texto} /></div>
        <label className="marcar"><input name="baixo" type="checkbox" value="1" defaultChecked={baixo} />Só o que está acabando</label>
        <button className="btn btn--sec" type="submit">Procurar</button>
      </form>
      <Carregado recurso={recurso}>{(linhas) => <Lista linhas={linhas} />}</Carregado>
    </>
  )
}

function Lista({ linhas }: { linhas: LinhaDoEstoque[] }) {
  if (!linhas.length) return <p role="status">Nada encontrado.</p>
  return (
    <>
      <p role="status">{linhas.length === 1 ? '1 item' : `${linhas.length} itens`}. Toque no nome para ajustar e ver o histórico.</p>
      <div className="tabela-caixa"><table className="tabela">
        <thead><tr><th scope="col">Produto</th><th scope="col">Código</th><th scope="col" className="numero">Na prateleira</th><th scope="col" className="numero">Reservado</th><th scope="col" className="numero">Para vender</th></tr></thead>
        <tbody>{linhas.map(({ sku, nome, opcao, saldo, reservado, disponivel, baixo }) => (
          <tr key={sku}>
            <th scope="row"><Link className="link" to={rota.painel.ajustarEstoque(sku)}>{nome}{opcao && `, ${opcao}`}</Link></th>
            <td data-rotulo="Código">{sku}</td>
            <td data-rotulo="Na prateleira" className="numero">{saldo}</td>
            <td data-rotulo="Reservado" className="numero">{reservado}</td>
            <td data-rotulo="Para vender" className="numero"><span>{disponivel}{baixo && <em className="ruim menor">{disponivel > 0 ? 'Acabando' : 'Esgotado'}</em>}</span></td>
          </tr>
        ))}</tbody>
      </table></div>
    </>
  )
}
