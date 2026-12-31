import { Link, Navigate, useLocation } from 'react-router'
import carrinhoVazio from '../../../assets/webp/carrinho-vazio.webp'
import { montarPedido, type ResumoCarrinho } from '../../../domain/carrinho'
import { conferirComprador, conferirDestino, type Erros, semErros } from '../../../domain/compra'
import { emReais } from '../../../domain/dinheiro'
import { useModulo } from '../../configuration/module/app.module'
import { rota } from '../../configuration/routes/rota'
import { useEstado } from '../../util/use-estado'
import { useRecurso } from '../../util/use-recurso'
import { useTelaLarga } from '../../util/use-tela-larga'
import { Contas } from '../../widget/compra/Contas'
import { ListaDeItens } from '../../widget/compra/ListaDeItens'
import { PassoDados } from '../../widget/compra/PassoDados'
import { PassoEntrega } from '../../widget/compra/PassoEntrega'
import { PassoRevisao } from '../../widget/compra/PassoRevisao'
import { type Passo, PassosDaCompra } from '../../widget/compra/PassosDaCompra'
import { Falhou } from '../../widget/estado/Falhou'
import { Vazio } from '../../widget/estado/Vazio'

export function CompraPage({ passo }: { passo: Passo }) {
  const { compra, carrinho, calculo, carrinhoService } = useModulo()
  const { state } = useLocation() as { state: { recusados?: Erros<string> } | null }
  const { comprador, destino, ultimoPedido } = useEstado(compra)
  const guardado = useEstado(carrinho)
  const pedido = montarPedido(guardado)
  const recurso = useRecurso(calculo, JSON.stringify(pedido), () => carrinhoService.calcular(pedido), 'carrinho')

  const resumo = recurso.situacao === 'pronto' ? recurso.dado : recurso.situacao === 'carregando' ? recurso.anterior : undefined
  const atualizando = recurso.situacao === 'carregando'
  if (guardado.itens.length === 0 || (resumo?.quantidade === 0 && !atualizando)) return <SemProdutos ultimoPedido={ultimoPedido} />
  // Quem pula um passo volta para o primeiro que falta.
  if (passo > 0 && !semErros(conferirComprador(comprador))) return <Navigate to={rota.compra} replace />
  if (passo > 1 && !semErros(conferirDestino(guardado.cep, destino))) return <Navigate to={rota.entrega} replace />
  if (recurso.situacao === 'falhou') return <Falhou {...recurso} />
  if (passo === 2 && recurso.situacao === 'pronto' && !recurso.dado.entrega.escolhida) return <Navigate to={rota.entrega} replace />

  const recusados = state?.recusados ?? {}
  const recalcular = recurso.tentarDeNovo
  return (
    <>
      <PassosDaCompra passo={passo} />
      {!resumo && <p className="carregando" role="status">Carregando…</p>}
      {resumo && (
        <div className={passo === 2 ? 'uma' : 'duas duas--compra'}>
          <section className="cartao-form">
            {passo === 0 && <PassoDados recusados={recusados} />}
            {passo === 1 && <PassoEntrega resumo={resumo} atualizando={atualizando} recalcular={recalcular} recusados={recusados} />}
            {passo === 2 && <PassoRevisao resumo={resumo} atualizando={atualizando} recalcular={recalcular} />}
          </section>
          {passo < 2 && <ResumoDobravel resumo={resumo} atualizando={atualizando} />}
        </div>
      )}
    </>
  )
}

/** No celular começa fechado, com o total à vista. */
function ResumoDobravel({ resumo, atualizando }: { resumo: ResumoCarrinho; atualizando: boolean }) {
  const larga = useTelaLarga()
  const { opcoes, escolhida } = resumo.entrega
  return (
    <details className="resumo" open={larga} key={String(larga)}>
      <summary><span>Resumo do pedido<small /></span><b>{emReais(resumo.totalCentavos)}</b></summary>
      <ListaDeItens itens={resumo.itens.filter(({ quantidade }) => quantidade > 0)} />
      <Contas {...resumo} entregaCentavos={opcoes.find(({ id }) => id === escolhida)?.valorCentavos} atualizando={atualizando} />
      <Link className="link" to={rota.carrinho}>Mudar os produtos</Link>
    </details>
  )
}

function SemProdutos({ ultimoPedido }: { ultimoPedido: string }) {
  return (
    <>
      <title>Finalizar a compra — eCraft</title>
      <Vazio principal desenho={carrinhoVazio} titulo="Seu carrinho está vazio" texto={ultimoPedido ? 'O pedido que você acabou de fazer está guardado.' : 'Escolha um produto para continuar.'}>
        <div className="atalhos">
          {ultimoPedido && <Link className="btn btn--grande" to={rota.pedido(ultimoPedido)}>Ver meu pedido</Link>}
          <Link className={ultimoPedido ? 'btn btn--grande btn--sec' : 'btn btn--grande'} to={rota.produtos}>Ver produtos</Link>
        </div>
      </Vazio>
    </>
  )
}
