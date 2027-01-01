import { useState } from 'react'
import { emData, emHora } from '../../../domain/pedido'
import { enderecoDaEtiqueta, type PedidoDoPainel } from '../../../domain/pedido-do-painel'
import { useModulo } from '../../configuration/module/app.module'
import { useEnvio } from '../../util/use-envio'
import { useErros } from '../../util/use-erros'
import { Aviso } from '../formulario/Aviso'
import { Campo } from '../formulario/Campo'

export interface PropsDoPedido {
  pedido: PedidoDoPainel
  /** Guarda o pedido que o servidor devolveu e conta o que aconteceu. */
  receber: (novo: PedidoDoPainel, recado: string) => void
  atualizar: () => void
}

/** O que fazer agora com o pedido, um passo por vez. */
export function AndamentoDoPedido(props: PropsDoPedido) {
  const { pedido } = props
  if (pedido.situacao === 'aguardando-pagamento') return <p>Esperando o pagamento até {emData(pedido.venceEm)}, {emHora(pedido.venceEm)}. Se não cair, o pedido é cancelado sozinho e os produtos voltam para a loja.</p>
  if (!pedido.proximo) return null
  return (
    <section className="cartao-form parte estreito" aria-labelledby="titulo-passo">
      <h2 id="titulo-passo">{pedido.proximo === 'separar' ? 'Separar o pedido' : pedido.proximo === 'enviar' ? 'Enviar o pedido' : 'O pedido está a caminho'}</h2>
      {pedido.proximo === 'separar' && <Separar {...props} />}
      {pedido.proximo === 'enviar' && <Enviar {...props} />}
      {pedido.proximo === 'entregar' && <Entregar {...props} />}
    </section>
  )
}

function Separar({ pedido: { numero }, receber }: PropsDoPedido) {
  const { painelService } = useModulo()
  const { enviando, aviso, enviar } = useEnvio()
  return (
    <>
      <p>O pagamento já caiu. Marque quando alguém começar a montar o pacote.</p>
      <Aviso texto={aviso} />
      <button className="btn btn--grande" type="button" disabled={enviando} onClick={() => {
        void enviar(async () => { receber(await painelService.separarPedido(numero), 'Pronto! O pedido está em separação.') })
      }}>Começar a separar</button>
    </>
  )
}

function Enviar({ pedido: { numero, entrega, temEtiqueta, podeGerarEtiqueta }, receber }: PropsDoPedido) {
  const { painelService } = useModulo()
  const { enviando, aviso, enviar } = useEnvio()
  return (
    <>
      <p>Entrega: <strong>{entrega.nome}</strong></p>
      <Aviso texto={aviso} />
      {podeGerarEtiqueta && (
        <button className="btn btn--sec" type="button" disabled={enviando} onClick={() => {
          void enviar(async () => { receber(await painelService.gerarEtiqueta(numero), 'Etiqueta pronta. Imprima e cole no pacote.') })
        }}>Gerar a etiqueta</button>
      )}
      {temEtiqueta && <a className="btn btn--sec" href={enderecoDaEtiqueta(numero)} target="_blank" rel="noreferrer">Imprimir a etiqueta<span className="so-leitor"> (abre em outra aba)</span></a>}
      {/* A etiqueta traz o rastreio: o campo recomeça com ele. */}
      <Rastreio key={entrega.rastreio} inicial={entrega.rastreio} dica={temEtiqueta ? 'Veio com a etiqueta.' : 'Se você postou no balcão, está no comprovante.'} botao="Marcar como enviado" principal
        gravar={async (rastreio) => { receber(await painelService.enviarPedido(numero, rastreio), 'Pronto! A cliente vai receber o rastreio por e-mail.') }} />
    </>
  )
}

function Entregar({ pedido: { numero, entrega }, receber }: PropsDoPedido) {
  const { painelService } = useModulo()
  const { enviando, aviso, enviar } = useEnvio()
  const [corrigir, setCorrigir] = useState(false)
  return (
    <>
      <p>{entrega.nome}. Rastreio: <strong>{entrega.rastreio}</strong></p>
      <Aviso texto={aviso} />
      <div className="atalhos">
        <button className="btn btn--grande" type="button" disabled={enviando} onClick={() => {
          void enviar(async () => { receber(await painelService.entregarPedido(numero), 'Pronto! O pedido foi entregue.') })
        }}>Marcar como entregue</button>
        {!corrigir && <button className="link" type="button" onClick={() => { setCorrigir(true) }}>Corrigir o rastreio</button>}
      </div>
      {corrigir && <Rastreio inicial={entrega.rastreio} dica="A cliente recebe o código novo por e-mail." botao="Salvar o rastreio"
        gravar={async (rastreio) => { receber(await painelService.corrigirRastreio(numero, rastreio), 'Rastreio corrigido.'); setCorrigir(false) }} />}
    </>
  )
}

function Rastreio({ inicial, dica, botao, principal, gravar }: { inicial: string; dica: string; botao: string; principal?: boolean; gravar: (rastreio: string) => Promise<void> }) {
  const [rastreio, setRastreio] = useState(inicial)
  const { formulario, erros, conferir, limpar } = useErros<'rastreio'>({})
  const { enviando, aviso, enviar } = useEnvio(conferir)
  return (
    <form ref={formulario} className="form" noValidate onSubmit={(evento) => {
      evento.preventDefault()
      if (conferir(rastreio.trim() ? {} : { rastreio: 'Escreva o código de rastreio.' })) void enviar(() => gravar(rastreio))
    }}>
      <Campo nome="rastreio" rotulo="Código de rastreio" dica={dica} maximo={60} valor={rastreio} erro={erros.rastreio} mudar={(novo) => { limpar('rastreio'); setRastreio(novo) }} />
      <Aviso texto={aviso} />
      <button className={principal ? 'btn btn--grande' : 'btn btn--sec'} type="submit" disabled={enviando}>{botao}</button>
    </form>
  )
}
