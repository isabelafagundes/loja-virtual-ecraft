import { Link, useSearchParams } from 'react-router'
import { emReais } from '../../../domain/dinheiro'
import { emData } from '../../../domain/pedido'
import { FILTROS_DE_PEDIDO, type PaginaDePedidos } from '../../../domain/pedido-do-painel'
import { useModulo } from '../../configuration/module/app.module'
import { rota } from '../../configuration/routes/rota'
import { usePainel } from '../../util/use-painel'
import { Carregado } from '../../widget/painel/Carregado'
import { SeloDoPedido } from '../../widget/painel/SeloDoPedido'

export function PedidosPage() {
  const { painel, painelService } = useModulo()
  const [busca, setBusca] = useSearchParams()
  const texto = busca.get('q') ?? ''
  const situacao = busca.get('situacao') ?? ''
  const antes = Number(busca.get('antes')) || 0
  const recurso = usePainel(painel.pedidos, `${situacao}|${antes}|${texto}`, () => painelService.obterPedidos(texto, situacao, antes), 'pedidos')
  const filtros = { ...(texto && { q: texto }), ...(situacao && { situacao }) }
  return (
    <>
      <title>Pedidos — Painel eCraft</title>
      <h1 className="titulo-tela">Pedidos</h1>
      <form className="busca-painel" role="search" key={`${situacao}|${texto}`} onSubmit={(evento) => {
        evento.preventDefault()
        const dados = new FormData(evento.currentTarget)
        const [novo, escolhida] = [String(dados.get('q')).trim(), String(dados.get('situacao'))]
        setBusca({ ...(novo && { q: novo }), ...(escolhida && { situacao: escolhida }) })
      }}>
        <div className="campo"><label htmlFor="q">Número, nome, e-mail, CPF ou celular</label><input id="q" name="q" type="search" defaultValue={texto} /></div>
        <div className="campo">
          <label htmlFor="situacao">Situação</label>
          <select id="situacao" name="situacao" defaultValue={situacao}>{Object.entries(FILTROS_DE_PEDIDO).map(([id, nome]) => <option key={id} value={id}>{nome}</option>)}</select>
        </div>
        <button className="btn btn--sec" type="submit">Procurar</button>
      </form>
      <Carregado recurso={recurso}>{(pagina) => (
        <>
          <Lista pagina={pagina} />
          <div className="acoes-painel acoes-painel--fim">
            {antes > 0 && <Link className="link" to={rota.painel.filtrarPedidos(filtros)}>Voltar para os mais novos</Link>}
            {pagina.temMais && <Link className="btn btn--sec" to={rota.painel.filtrarPedidos({ ...filtros, antes: String(pagina.pedidos.at(-1)?.numero ?? '') })}>Ver mais antigos</Link>}
          </div>
        </>
      )}</Carregado>
    </>
  )
}

function Lista({ pagina: { pedidos } }: { pagina: PaginaDePedidos }) {
  if (!pedidos.length) return <p role="status">Nenhum pedido encontrado.</p>
  return (
    <div className="tabela-caixa"><table className="tabela">
      <caption className="so-leitor">Pedidos, do mais novo para o mais antigo</caption>
      <thead><tr><th scope="col">Pedido</th><th scope="col">Cliente</th><th scope="col">Situação</th><th scope="col" className="numero">Peças</th><th scope="col" className="numero">Total</th></tr></thead>
      <tbody>{pedidos.map(({ numero, criadoEm, nome, situacao, pecas, totalCentavos, aDevolverCentavos, devolvendo }) => (
        <tr key={numero}>
          <th scope="row"><Link className="link" to={rota.painel.pedido(numero)}>{numero}</Link><span className="menor">{emData(criadoEm)}</span></th>
          <td data-rotulo="Cliente">{nome || 'Conta excluída'}</td>
          <td data-rotulo="Situação">
            <span><SeloDoPedido situacao={situacao} />
              {devolvendo ? <span className="menor">Devolução em andamento</span> : aDevolverCentavos > 0 && <em className="ruim menor">Devolver {emReais(aDevolverCentavos)}</em>}</span>
          </td>
          <td data-rotulo="Peças" className="numero">{pecas}</td>
          <td data-rotulo="Total" className="numero">{emReais(totalCentavos)}</td>
        </tr>
      ))}</tbody>
    </table></div>
  )
}
