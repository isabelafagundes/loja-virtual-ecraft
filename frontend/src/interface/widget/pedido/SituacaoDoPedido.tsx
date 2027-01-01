import { type ReactNode, useState } from 'react'
import { Link } from 'react-router'
import { emReais } from '../../../domain/dinheiro'
import { Falha } from '../../../domain/falha'
import { emData, emHora, type Pedido } from '../../../domain/pedido'
import { rota } from '../../configuration/routes/rota'
import { useIrParaPagamento } from '../../util/use-ir-para-pagamento'
import { Flor } from '../icone/Flor'
import { Icone } from '../icone/Icone'

interface Aviso { tom: 'ok' | 'espera' | 'erro'; titulo: string; texto: ReactNode; complemento?: ReactNode }

/** O quadro grande no alto da página do pedido. */
export function SituacaoDoPedido({ pedido }: { pedido: Pedido }) {
  const { tom, titulo, texto, complemento } = descrever(pedido)
  return (
    <section className={`situacao situacao--${tom}`} aria-live="polite">
      <p className="situacao-n">Pedido {pedido.numero} · {emData(pedido.criadoEm)}</p>
      <h1>{titulo}</h1>
      <p>{texto}</p>
      {pedido.devolvidoCentavos > 0 && pedido.situacao !== 'reembolsado' && <p>Já devolvemos <strong>{emReais(pedido.devolvidoCentavos)}</strong> pela mesma forma de pagamento.</p>}
      {complemento}
    </section>
  )
}

function descrever(pedido: Pedido): Aviso {
  const { situacao, primeiroNome, entrega, diasParaPostar, aDevolverCentavos, devolvidoCentavos } = pedido
  switch (situacao) {
    case 'aguardando-pagamento': return descreverEspera(pedido)
    case 'pago': return { tom: 'ok', titulo: `Pagamento confirmado. Obrigada, ${primeiroNome}!`, texto: 'Já recebemos o seu pedido e vamos começar a separar.' }
    case 'em-separacao': return { tom: 'ok', titulo: 'Estamos separando o seu pedido', texto: `Vamos postar em até ${diasParaPostar} ${diasParaPostar === 1 ? 'dia útil' : 'dias úteis'}.` }
    case 'enviado': return { tom: 'ok', titulo: 'Seu pedido está a caminho', texto: <>{entrega.nome}. Código de rastreio: <strong>{entrega.rastreio}</strong></> }
    case 'entregue': return { tom: 'ok', titulo: 'Seu pedido foi entregue', texto: `Esperamos que você goste, ${primeiroNome}. Se algo não estiver certo, fale com a gente em até 7 dias.` }
    case 'cancelado': return {
      tom: 'erro', titulo: 'Este pedido foi cancelado',
      texto: aDevolverCentavos > 0
        ? <>Seu pagamento chegou depois do prazo e o produto já tinha acabado. Vamos devolver <strong>{emReais(aDevolverCentavos)}</strong>.</>
        : devolvidoCentavos > 0 ? 'Seu pagamento chegou depois do prazo.'
        : 'O prazo para pagar acabou e nada foi cobrado. Se ainda quiser os produtos, é só comprar de novo.',
      complemento: <Atalhos><Link className="btn btn--grande" to={rota.produtos}>Ver produtos</Link></Atalhos>,
    }
    case 'reembolsado': return {
      tom: 'espera', titulo: 'Devolvemos o seu dinheiro', texto: 'O valor volta pela mesma forma de pagamento. No cartão, pode aparecer só na próxima fatura.',
      complemento: <Atalhos />,
    }
  }
}

function descreverEspera({ codigo, pagamento, podePagar, vencido, venceEm }: Pedido): Aviso {
  if (vencido) return { tom: 'espera', titulo: 'O prazo para pagar acabou', texto: 'Se você já pagou, espere um pouco: estamos conferindo. Se não pagou, o pedido será cancelado e nada será cobrado.' }
  if (pagamento?.situacao === 'pendente') {
    if (pagamento.forma === 'pix') return {
      tom: 'espera', titulo: 'Falta só pagar o Pix', texto: <>Pague até as <strong>{emHora(venceEm)}</strong> para garantir seus produtos.</>,
      complemento: (
        <div className="codigo">
          <div className="qr" role="img" aria-label="Lugar do QR code do Pix"><Flor /><span>QR code<br />de exemplo</span></div>
          <ol><li>Abra o aplicativo do seu banco.</li><li>Escolha pagar com Pix e aponte para o código.</li><li>Confira o valor e confirme.</li></ol>
        </div>
      ),
    }
    if (pagamento.forma === 'boleto') return {
      tom: 'espera', titulo: 'Falta só pagar o boleto', texto: <>Pague até <strong>{emData(venceEm)}</strong> para garantir seus produtos.</>,
      complemento: <div className="codigo"><ol><li>Abra o boleto que mandamos por e-mail.</li><li>Pague no aplicativo do banco ou na lotérica.</li><li>Avisamos você quando o pagamento cair.</li></ol></div>,
    }
    return { tom: 'espera', titulo: 'Estamos conferindo o pagamento', texto: 'O banco está analisando a compra. Seus produtos continuam guardados.' }
  }
  const recusado = pagamento?.situacao === 'recusado'
  const guardados = <>Eles ficam guardados até <strong>{emData(venceEm)}, {emHora(venceEm)}</strong>.</>
  return {
    tom: 'erro', titulo: recusado ? 'O pagamento não foi aprovado' : 'Falta pagar o pedido',
    texto: recusado
      ? <>Isso pode acontecer por limite ou por segurança do banco. Nada foi cobrado e seus produtos continuam guardados.</>
      : <>É só escolher como pagar os seus produtos. {guardados}</>,
    complemento: <Atalhos>{podePagar && <BotaoPagar codigo={codigo} nome={recusado ? 'Tentar de novo' : 'Pagar agora'} />}</Atalhos>,
  }
}

function Atalhos({ children }: { children?: ReactNode }) {
  return <div className="atalhos">{children}<Link className="btn btn--grande btn--sec" to={rota.ajuda('contato')}>Falar com a gente</Link></div>
}

function BotaoPagar({ codigo, nome }: { codigo: string; nome: string }) {
  const irParaPagamento = useIrParaPagamento()
  const [erro, setErro] = useState('')
  const [abrindo, setAbrindo] = useState(false)
  const abrir = async () => {
    setAbrindo(true)
    setErro('')
    try { await irParaPagamento(codigo) } catch (motivo) {
      setErro(motivo instanceof Falha ? motivo.message : 'Algo deu errado do nosso lado. Tente de novo em instantes.')
      setAbrindo(false)
    }
  }
  return (
    <>
      {erro && <p className="campo-erro" role="alert"><Icone nome="alerta" /><span>{erro}</span></p>}
      <button className="btn btn--grande" type="button" disabled={abrindo} onClick={() => { void abrir() }}>{nome}</button>
    </>
  )
}
