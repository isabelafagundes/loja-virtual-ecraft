import { type SubmitEvent, useState } from 'react'
import { Navigate, useNavigate, useParams } from 'react-router'
import { emReais } from '../../../domain/dinheiro'
import { Falha } from '../../../domain/falha'
import { type FormaDePagar, FORMAS, type Pedido } from '../../../domain/pedido'
import { useModulo } from '../../configuration/module/app.module'
import { rota } from '../../configuration/routes/rota'
import { useRecurso } from '../../util/use-recurso'
import { Falhou } from '../../widget/estado/Falhou'
import { Icone } from '../../widget/icone/Icone'
import { SoNaDemonstracao } from '../../widget/pedido/SoNaDemonstracao'

/** Fica no lugar da página do Mercado Pago. */
export function PagamentoSimuladoPage() {
  const { codigo = '' } = useParams()
  const { pedido, compraService } = useModulo()
  const recurso = useRecurso(pedido, codigo, () => compraService.obterPedido(codigo))
  if (recurso.situacao === 'falhou') return <Falhou {...recurso} />
  if (recurso.situacao === 'carregando') return <p className="carregando" role="status">Carregando…</p>
  if (!recurso.dado.podePagar) return <Navigate to={rota.pedido(codigo)} replace />
  return <EscolhaDePagamento pedido={recurso.dado} />
}

function EscolhaDePagamento({ pedido: { codigo, totalCentavos, parcelamento } }: { pedido: Pedido }) {
  const { compraService } = useModulo()
  const navegar = useNavigate()
  const [forma, setForma] = useState<FormaDePagar>('pix')
  const [enviando, setEnviando] = useState(false)
  const [erro, setErro] = useState('')
  const textos: Record<FormaDePagar, string> = {
    pix: 'O pagamento cai na hora.',
    cartao: parcelamento.vezes > 1 ? `Em até ${parcelamento.vezes}x de ${emReais(parcelamento.valorCentavos)} sem juros.` : 'À vista.',
    boleto: 'Leva até 2 dias úteis para confirmar.',
    saldo: 'Usa o dinheiro que está na sua conta.',
  }

  const pagar = async (recusar: boolean) => {
    if (enviando) return
    setEnviando(true)
    setErro('')
    try {
      await compraService.simularPagamento(codigo, forma, recusar)
      await navegar(rota.pedido(codigo), { replace: true })
    } catch (motivo) {
      setErro(motivo instanceof Falha ? motivo.message : 'Algo deu errado do nosso lado. Tente de novo em instantes.')
      setEnviando(false)
    }
  }

  return (
    <div className="pag">
      <title>Pagamento — eCraft</title>
      <SoNaDemonstracao texto="Na loja de verdade, aqui abre a página do Mercado Pago. Nada é cobrado e nenhum dado de cartão é pedido." />
      <section className="cartao-form">
        <h1>Como você quer pagar?</h1>
        <p className="pag-total">Total: <strong>{emReais(totalCentavos)}</strong></p>
        <form onSubmit={(evento: SubmitEvent) => { evento.preventDefault(); void pagar(false) }}>
          <fieldset className="escolhas">
            <legend className="so-leitor">Forma de pagamento</legend>
            {(Object.keys(FORMAS) as FormaDePagar[]).map((opcao) => (
              <label className="escolha" key={opcao}>
                <input type="radio" name="forma" checked={opcao === forma} onChange={() => { setForma(opcao) }} />
                <span><strong>{FORMAS[opcao]}</strong><span>{textos[opcao]}</span></span>
              </label>
            ))}
          </fieldset>
          <div role="alert">{erro && <p className="campo-erro"><Icone nome="alerta" /><span>{erro}</span></p>}</div>
          <button className="btn btn--grande btn--cheio" type="submit" disabled={enviando}>Pagar {emReais(totalCentavos)}</button>
        </form>
        <button className="link" type="button" disabled={enviando} onClick={() => { void pagar(true) }}>Demonstrar um pagamento recusado</button>
      </section>
    </div>
  )
}
