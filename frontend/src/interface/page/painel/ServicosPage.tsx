import { Link } from 'react-router'
import type { NotificacaoDePagamento } from '../../../domain/conteudo-do-painel'
import { emDataEHora } from '../../../domain/pedido'
import { useModulo } from '../../configuration/module/app.module'
import { rota } from '../../configuration/routes/rota'
import { usePainel } from '../../util/use-painel'
import { Carregado } from '../../widget/painel/Carregado'

const RESULTADOS: Record<NotificacaoDePagamento['resultado'], string> = { tratado: 'Tudo certo', recusado: 'Recusado', falhou: 'Falhou' }

export function ServicosPage() {
  const { painel, painelService } = useModulo()
  const recurso = usePainel(painel.servicos, 'servicos', () => painelService.conferirServicos())
  return (
    <>
      <title>Serviços e avisos de pagamento — Painel eCraft</title>
      <Link className="link" to={rota.painel.ajustes}>Voltar para os ajustes</Link>
      <div className="titulo-e-acao">
        <h1 className="titulo-tela">Serviços e avisos de pagamento</h1>
        <button className="btn btn--sec" type="button" onClick={recurso.tentarDeNovo}>Conferir de novo</button>
      </div>
      <Carregado recurso={recurso}>{({ servicos, notificacoes }) => (
        <>
          <ul className="ajustes-painel">{servicos.map(({ id, nome, simulado, funcionando, detalhe }) => (
            <li key={id}><strong>{nome}</strong>
              <span>{funcionando ? 'Funcionando' : <em className="ruim">Com problema. {detalhe}</em>}</span>
              {simulado && <span className="menor">De demonstração: ainda não é o serviço de verdade.</span>}</li>
          ))}</ul>
          <h2>Avisos de pagamento</h2>
          <p>Quando alguém paga, o Mercado Pago avisa a loja. Aqui ficam os últimos 50 avisos dos últimos 90 dias.</p>
          {notificacoes.length === 0 ? <p>Nenhum aviso chegou ainda.</p> : <Notificacoes notificacoes={notificacoes} />}
        </>
      )}</Carregado>
    </>
  )
}

function Notificacoes({ notificacoes }: { notificacoes: NotificacaoDePagamento[] }) {
  return (
    <div className="tabela-caixa"><table className="tabela">
      <thead><tr><th scope="col">Quando</th><th scope="col">Pedido</th><th scope="col">Resultado</th><th scope="col" className="numero">Vezes</th></tr></thead>
      <tbody>{notificacoes.map(({ id, pagamento, pedido, resultado, detalhe, vezes, ultimaEm }) => (
        <tr key={id}>
          <th scope="row">{emDataEHora(ultimaEm)}</th>
          <td data-rotulo="Pedido"><span>{pedido ? <Link className="link" to={rota.painel.pedido(pedido)}>{pedido}</Link> : 'Não identificado'}{pagamento && <span className="menor">Pagamento {pagamento}</span>}</span></td>
          <td data-rotulo="Resultado"><span>{resultado === 'tratado' ? RESULTADOS[resultado] : <em className="ruim">{RESULTADOS[resultado]}</em>}{detalhe && <span className="menor">{detalhe}</span>}</span></td>
          <td data-rotulo="Vezes" className="numero">{vezes}</td>
        </tr>
      ))}</tbody>
    </table></div>
  )
}
