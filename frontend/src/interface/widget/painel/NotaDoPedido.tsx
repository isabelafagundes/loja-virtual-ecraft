import { useState } from 'react'
import { enderecoDaNota } from '../../../domain/pedido-do-painel'
import { useModulo } from '../../configuration/module/app.module'
import { useEnvio } from '../../util/use-envio'
import { useErros } from '../../util/use-erros'
import { Aviso } from '../formulario/Aviso'
import { Campo } from '../formulario/Campo'
import type { PropsDoPedido } from './AndamentoDoPedido'

export function NotaDoPedido({ pedido: { numero, notaNumero, notaTemArquivo }, receber }: PropsDoPedido) {
  const { painelService } = useModulo()
  const [nota, setNota] = useState(notaNumero)
  const { formulario, erros, conferir, limpar } = useErros<'nota'>({})
  const { enviando, aviso, enviar } = useEnvio(conferir)
  return (
    <section className="cartao-form parte estreito" aria-labelledby="titulo-nota">
      <h2 id="titulo-nota">Nota fiscal</h2>
      <p>Guarde aqui a nota que você emitiu. Só quem cuida da loja vê.</p>
      <form ref={formulario} className="form" noValidate onSubmit={(evento) => {
        evento.preventDefault()
        void enviar(async () => { receber(await painelService.anotarNota(numero, nota), 'Número da nota salvo.') })
      }}>
        <Campo nome="nota" rotulo="Número da nota" maximo={60} valor={nota} erro={erros.nota} mudar={(novo) => { limpar('nota'); setNota(novo) }} />
        <Aviso texto={aviso} />
        <button className="btn btn--sec" type="submit" disabled={enviando}>Salvar o número</button>
      </form>
      <div className="acoes-painel enviar-fotos">
        <input id="pdf-da-nota" className="so-leitor" type="file" accept="application/pdf,.pdf" disabled={enviando} onChange={({ target }) => {
          const [arquivo] = target.files ?? []
          // Permite escolher o mesmo arquivo outra vez.
          target.value = ''
          if (arquivo) void enviar(async () => { receber(await painelService.enviarNota(numero, arquivo), 'PDF da nota guardado.') })
        }} />
        <label className="btn btn--sec" htmlFor="pdf-da-nota">{notaTemArquivo ? 'Trocar o PDF' : 'Enviar o PDF'}</label>
        {notaTemArquivo && <a className="link" href={enderecoDaNota(numero)} download>Baixar o PDF da nota</a>}
      </div>
    </section>
  )
}
