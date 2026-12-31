import { useEffect, useEffectEvent, useState } from 'react'
import { Link, useParams } from 'react-router'
import { descreverPrazo } from '../../../domain/carrinho'
import { Falha } from '../../../domain/falha'
import { FORMAS, montarEtapas, type Pedido, type SituacaoDoPedido as Situacao } from '../../../domain/pedido'
import { useModulo } from '../../configuration/module/app.module'
import { rota } from '../../configuration/routes/rota'
import { useEstado } from '../../util/use-estado'
import { useRecurso } from '../../util/use-recurso'
import { Contas } from '../../widget/compra/Contas'
import { EnderecoDeEntrega } from '../../widget/compra/EnderecoDeEntrega'
import { ListaDeItens } from '../../widget/compra/ListaDeItens'
import { Falhou } from '../../widget/estado/Falhou'
import { LinhaDoTempo } from '../../widget/pedido/LinhaDoTempo'
import { SituacaoDoPedido } from '../../widget/pedido/SituacaoDoPedido'
import { SoNaDemonstracao } from '../../widget/pedido/SoNaDemonstracao'
import { Migalhas } from '../../widget/produto/Migalhas'

const ATUALIZAR_MS = 5_000

/** Abre só com o link, sem senha. O que vale é o que o servidor diz, nunca o endereço de volta. */
export function PedidoPage() {
  const { codigo = '' } = useParams()
  const { pedido, compraService } = useModulo()
  const recurso = useRecurso(pedido, codigo, () => compraService.obterPedido(codigo))
  const esperando = recurso.situacao === 'pronto' && recurso.dado.situacao === 'aguardando-pagamento'
  const atualizar = useEffectEvent(() => { if (!document.hidden) recurso.tentarDeNovo() })
  useEffect(() => {
    if (!esperando) return
    const relogio = setInterval(() => { atualizar() }, ATUALIZAR_MS)
    return () => { clearInterval(relogio) }
  }, [esperando])

  if (recurso.situacao === 'falhou') return <div className="tela-vazia"><Falhou {...recurso} /></div>
  if (recurso.situacao === 'carregando') return <p className="carregando" role="status">Carregando…</p>
  return <Acompanhamento pedido={recurso.dado} atualizar={recurso.tentarDeNovo} />
}

function Acompanhamento({ pedido, atualizar }: { pedido: Pedido; atualizar: () => void }) {
  const etapas = montarEtapas(pedido.situacao)
  const { pagamento } = pedido
  const { sessao } = useModulo()
  const { carregando, entrou } = useEstado(sessao)
  return (
    <>
      <title>{`Pedido ${pedido.numero} — eCraft`}</title>
      <Migalhas caminho={[{ nome: 'Minha conta', destino: rota.conta }, { nome: `Pedido ${pedido.numero}` }]} />
      <SituacaoDoPedido pedido={pedido} />
      {pedido.simulado && <Avancar pedido={pedido} atualizar={atualizar} />}
      <div className="duas">
        <div>
          {etapas.length > 0 && (
            <section className="cartao-form">
              <h2>Acompanhe o pedido</h2>
              <LinhaDoTempo etapas={etapas} />
              <p className="campo-dica">Mandamos um e-mail para {pedido.email} a cada mudança.</p>
            </section>
          )}
          {!carregando && !entrou && (
            <section className="cartao-form convite">
              <h2>Quer guardar seus pedidos?</h2>
              <p>Crie sua conta com o mesmo e-mail e encontre este pedido quando quiser. Não precisa de senha.</p>
              <Link className="btn btn--sec" to={rota.entrar(rota.conta)}>Criar minha conta</Link>
            </section>
          )}
        </div>
        <aside className="resumo" aria-labelledby="titulo-resumo">
          <h2 id="titulo-resumo">Resumo</h2>
          <ListaDeItens itens={pedido.itens} />
          <Contas {...pedido} entregaCentavos={pedido.entrega.valorCentavos} />
          {pagamento && <p className="resumo-linha"><strong>Pagamento</strong>{FORMAS[pagamento.forma]}</p>}
          <p className="resumo-linha"><strong>Entrega</strong><EnderecoDeEntrega destino={pedido.destino} /></p>
          <p className="resumo-linha"><strong>{pedido.entrega.nome}</strong>Chega em {descreverPrazo(pedido.entrega)} depois do pagamento.</p>
        </aside>
      </div>
    </>
  )
}

const PROXIMO: Partial<Record<Situacao, string>> = {
  'aguardando-pagamento': 'Confirmar o pagamento', pago: 'Começar a separar', 'em-separacao': 'Marcar como enviado', enviado: 'Marcar como entregue',
}

function Avancar({ pedido: { codigo, situacao, pagamento }, atualizar }: { pedido: Pedido; atualizar: () => void }) {
  const { compraService } = useModulo()
  const [erro, setErro] = useState('')
  const proximo = PROXIMO[situacao]
  if (!proximo || (situacao === 'aguardando-pagamento' && pagamento?.situacao !== 'pendente')) return null
  const avancar = async () => {
    setErro('')
    try { await compraService.simularAvanco(codigo) } catch (motivo) { setErro(motivo instanceof Falha ? motivo.message : 'Não deu certo. Tente de novo.') }
    atualizar()
    window.scrollTo({ top: 0, behavior: 'instant' })
  }
  return (
    <SoNaDemonstracao texto={erro || 'Veja o que a cliente vê quando a loja atualiza o pedido.'}>
      <button className="btn btn--sec" type="button" onClick={() => { void avancar() }}>{proximo}</button>
    </SoNaDemonstracao>
  )
}
