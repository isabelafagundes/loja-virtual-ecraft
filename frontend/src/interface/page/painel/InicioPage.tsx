import { Link } from 'react-router'
import { emReais } from '../../../domain/dinheiro'
import type { LinhaDoEstoque, PedidoParaSeparar } from '../../../domain/painel'
import { emData } from '../../../domain/pedido'
import type { PedidoNaLista } from '../../../domain/pedido-do-painel'
import { useModulo } from '../../configuration/module/app.module'
import { rota } from '../../configuration/routes/rota'
import { usePainel } from '../../util/use-painel'
import { Carregado } from '../../widget/painel/Carregado'

export function InicioPage() {
  const { painel, painelService } = useModulo()
  const recurso = usePainel(painel.inicio, 'inicio', () => painelService.obterInicio())
  return (
    <>
      <title>Painel — eCraft</title>
      <h1 className="titulo-tela">O que fazer hoje</h1>
      <Carregado recurso={recurso}>{({ paraSeparar, estoqueBaixo, aDevolver, mensagens }) => (
        <>
          {mensagens > 0 && <p><Link className="btn btn--sec" to={rota.painel.mensagens}>{mensagens === 1 ? '1 mensagem espera resposta' : `${mensagens} mensagens esperam resposta`}</Link></p>}
          {aDevolver.length > 0 && <ADevolver pedidos={aDevolver} />}
          <ParaSeparar pedidos={paraSeparar} />
          <EstoqueBaixo linhas={estoqueBaixo} />
        </>
      )}</Carregado>
    </>
  )
}

/** Entrou depois do prazo, com outro valor ou em dobro. */
function ADevolver({ pedidos }: { pedidos: PedidoNaLista[] }) {
  return (
    <section className="aviso-painel" aria-labelledby="titulo-devolver">
      <h2 className="titulo-parte" id="titulo-devolver">Dinheiro para devolver</h2>
      <p>Estes pagamentos entraram depois do prazo, com outro valor ou em dobro.</p>
      <ul className="devolver-painel">{pedidos.map(({ numero, nome, aDevolverCentavos, devolvendo }) => (
        <li key={numero}><Link className="link" to={rota.painel.pedido(numero)}>Pedido {numero}</Link> <span>{nome}: <strong>{emReais(aDevolverCentavos)}</strong>{devolvendo && ' (em andamento)'}</span></li>
      ))}</ul>
    </section>
  )
}

function ParaSeparar({ pedidos }: { pedidos: PedidoParaSeparar[] }) {
  return (
    <section aria-labelledby="titulo-separar">
      <h2 className="titulo-parte" id="titulo-separar">Pedidos para separar ({pedidos.length})</h2>
      {pedidos.length === 0 ? <p>Nenhum pedido pago esperando. Quando alguém pagar, ele aparece aqui.</p> : (
        <div className="tabela-caixa"><table className="tabela">
          <thead><tr><th scope="col">Pedido</th><th scope="col">Cliente</th><th scope="col">O que separar</th><th scope="col">Entrega</th><th scope="col" className="numero">Total</th></tr></thead>
          <tbody>{pedidos.map(({ numero, criadoEm, nome, itens, entrega, totalCentavos }) => (
            <tr key={numero}>
              <th scope="row"><Link className="link" to={rota.painel.pedido(numero)}>{numero}</Link><span className="menor">{emData(criadoEm)}</span></th>
              <td data-rotulo="Cliente">{nome}</td>
              <td data-rotulo="Separar"><ul>{itens.map((item) => <li key={item.sku}><strong>{item.quantidade} ×</strong> {item.nome}{item.opcao && `, ${item.opcao}`} <span className="menor">{item.sku}</span></li>)}</ul></td>
              <td data-rotulo="Entrega">{entrega}</td>
              <td data-rotulo="Total" className="numero">{emReais(totalCentavos)}</td>
            </tr>
          ))}</tbody>
        </table></div>
      )}
    </section>
  )
}

function EstoqueBaixo({ linhas }: { linhas: LinhaDoEstoque[] }) {
  return (
    <section className="parte" aria-labelledby="titulo-baixo">
      <h2 className="titulo-parte" id="titulo-baixo">Estoque baixo ({linhas.length})</h2>
      {linhas.length === 0 ? <p>Tudo com boa quantidade.</p> : (
        <div className="tabela-caixa"><table className="tabela">
          <thead><tr><th scope="col">Produto</th><th scope="col">Código</th><th scope="col" className="numero">Para vender</th></tr></thead>
          <tbody>{linhas.map(({ sku, nome, opcao, disponivel }) => (
            <tr key={sku}>
              <th scope="row"><Link className="link" to={rota.painel.ajustarEstoque(sku)}>{nome}{opcao && `, ${opcao}`}</Link></th>
              <td data-rotulo="Código">{sku}</td>
              <td data-rotulo="Para vender" className="numero">{disponivel > 0 ? disponivel : <em className="ruim">Esgotado</em>}</td>
            </tr>
          ))}</tbody>
        </table></div>
      )}
    </section>
  )
}
