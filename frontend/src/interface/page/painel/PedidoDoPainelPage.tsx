import { useState } from 'react'
import { Link, useParams } from 'react-router'
import { formatarCep } from '../../../domain/cep'
import { formatarCpf, formatarTelefone } from '../../../domain/compra'
import { emReais } from '../../../domain/dinheiro'
import { emData, emHora, nomeDaSituacao } from '../../../domain/pedido'
import type { PedidoDoPainel } from '../../../domain/pedido-do-painel'
import { useModulo } from '../../configuration/module/app.module'
import { rota } from '../../configuration/routes/rota'
import { usePainel } from '../../util/use-painel'
import { AndamentoDoPedido } from '../../widget/painel/AndamentoDoPedido'
import { Carregado } from '../../widget/painel/Carregado'
import { DevolucoesDoPedido } from '../../widget/painel/DevolucoesDoPedido'
import { NotaDoPedido } from '../../widget/painel/NotaDoPedido'
import { SeloDoPedido } from '../../widget/painel/SeloDoPedido'

export function PedidoDoPainelPage() {
  const { numero = '' } = useParams()
  const { painel, painelService } = useModulo()
  const recurso = usePainel(painel.pedido, numero, () => painelService.obterPedido(numero))
  const [pronto, setPronto] = useState('')
  const comum = {
    atualizar: recurso.tentarDeNovo,
    receber: (novo: PedidoDoPainel, recado: string) => { painel.pedido.receber(numero, novo); setPronto(recado) },
  }
  return (
    <>
      <Link className="link" to={rota.painel.pedidos}>Voltar para os pedidos</Link>
      <Carregado recurso={recurso}>{(pedido) => (
        <>
          <title>{`Pedido ${pedido.numero} — Painel eCraft`}</title>
          <div className="titulo-e-acao">
            <h1 className="titulo-tela">Pedido {pedido.numero}</h1>
            <SeloDoPedido situacao={pedido.situacao} />
          </div>
          <p>Feito em {emData(pedido.criadoEm)}, {emHora(pedido.criadoEm)}. <Link className="link" to={rota.pedido(pedido.codigo)}>Ver como a cliente vê</Link></p>
          {pedido.aDevolverCentavos > 0 && <p className="aviso-painel"><strong>Há {emReais(pedido.aDevolverCentavos)} para devolver.</strong> O dinheiro entrou depois do prazo, com outro valor ou em dobro. Devolva em Pagamento e devoluções, mais abaixo.</p>}
          <div className="recado"><p role="status">{pronto}</p></div>
          <AndamentoDoPedido pedido={pedido} {...comum} />
          <Itens pedido={pedido} />
          <Cliente pedido={pedido} />
          {pedido.podeTerNota && <NotaDoPedido pedido={pedido} {...comum} />}
          <DevolucoesDoPedido pedido={pedido} {...comum} />
          <Historico pedido={pedido} />
        </>
      )}</Carregado>
    </>
  )
}

function Itens({ pedido: { itens, entrega, totalCentavos } }: { pedido: PedidoDoPainel }) {
  return (
    <section className="parte" aria-labelledby="titulo-itens">
      <h2 className="titulo-parte" id="titulo-itens">Produtos</h2>
      <div className="tabela-caixa"><table className="tabela">
        <thead><tr><th scope="col">Produto</th><th scope="col">Código</th><th scope="col" className="numero">Quantidade</th><th scope="col" className="numero">Valor</th></tr></thead>
        <tbody>
          {itens.map(({ sku, nome, opcao, quantidade, totalCentavos: total }) => (
            <tr key={sku}>
              <th scope="row">{nome}{opcao && `, ${opcao}`}</th>
              <td data-rotulo="Código">{sku}</td>
              <td data-rotulo="Quantidade" className="numero">{quantidade}</td>
              <td data-rotulo="Valor" className="numero">{emReais(total)}</td>
            </tr>
          ))}
        </tbody>
      </table></div>
      <p>{entrega.nome}: {entrega.valorCentavos ? emReais(entrega.valorCentavos) : 'grátis'}. <strong>Total: {emReais(totalCentavos)}</strong></p>
    </section>
  )
}

function Cliente({ pedido: { comprador, destino } }: { pedido: PedidoDoPainel }) {
  return (
    <section className="parte" aria-labelledby="titulo-cliente">
      <h2 className="titulo-parte" id="titulo-cliente">Cliente e endereço</h2>
      {comprador.nome ? (
        <dl className="dados-painel">
          <div><dt>Nome</dt><dd>{comprador.nome}</dd></div>
          <div><dt>CPF</dt><dd>{formatarCpf(comprador.cpf)}</dd></div>
          {comprador.telefone && <div><dt>Celular</dt><dd>{formatarTelefone(comprador.telefone)}</dd></div>}
          {comprador.email && <div><dt>E-mail</dt><dd>{comprador.email}</dd></div>}
          <div><dt>Endereço</dt><dd>
            {destino.rua}, {destino.numero}{destino.complemento && `, ${destino.complemento}`}<br />
            {destino.bairro}, {destino.cidade} - {destino.estado}<br />CEP {formatarCep(destino.cep)}
          </dd></div>
        </dl>
      ) : <p>Esta pessoa excluiu a conta, e os dados dela foram apagados.</p>}
    </section>
  )
}

function Historico({ pedido: { historico } }: { pedido: PedidoDoPainel }) {
  return (
    <section className="parte" aria-labelledby="titulo-historico">
      <h2 className="titulo-parte" id="titulo-historico">Histórico</h2>
      <div className="tabela-caixa"><table className="tabela">
        <thead><tr><th scope="col">Quando</th><th scope="col">O que mudou</th><th scope="col">Quem</th></tr></thead>
        <tbody>{historico.map(({ em, situacao, observacao, responsavel }, posicao) => (
          <tr key={posicao}>
            <th scope="row">{emData(em)}, {emHora(em)}</th>
            <td data-rotulo="Mudança"><span>{nomeDaSituacao(situacao)}{observacao && <span className="menor">{observacao}</span>}</span></td>
            <td data-rotulo="Quem">{responsavel === 'loja' ? 'Automático' : responsavel}</td>
          </tr>
        ))}</tbody>
      </table></div>
    </section>
  )
}
