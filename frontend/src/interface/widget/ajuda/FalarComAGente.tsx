import { useEffect, useRef, useState } from 'react'
import { formatarTelefone } from '../../../domain/compra'
import { type AssuntoDaMensagem, ASSUNTOS, conferirMensagem, falaDePedido, type MensagemDigitada } from '../../../domain/mensagem'
import { useModulo } from '../../configuration/module/app.module'
import { useEnvio } from '../../util/use-envio'
import { useErros } from '../../util/use-erros'
import { useEstado } from '../../util/use-estado'
import { useMoldura } from '../../util/use-moldura'
import { Aviso } from '../formulario/Aviso'
import { Campo } from '../formulario/Campo'
import { ErroDoGrupo } from '../formulario/ErroDoGrupo'

const FALTA = '(a definir)'

export function FalarComAGente() {
  const contato = useMoldura()?.contato
  return (
    <>
      <dl className="dados-de-contato">
        <div><dt>WhatsApp</dt><dd>{contato?.whatsapp ? <a className="link" href={`https://wa.me/55${contato.whatsapp}`}>{contato.whatsappFormatado}</a> : FALTA}</dd></div>
        <div><dt>E-mail</dt><dd>{contato?.email ? <a className="link" href={`mailto:${contato.email}`}>{contato.email}</a> : FALTA}</dd></div>
        <div><dt>Horário de atendimento</dt><dd>{contato?.horario || FALTA}</dd></div>
      </dl>
      <h3>Escreva para a gente</h3>
      <p>Também serve para pedir troca, devolução ou cancelamento.</p>
      <Formulario />
    </>
  )
}

const VAZIA: MensagemDigitada = { nome: '', email: '', telefone: '', assunto: '', pedido: '', texto: '', site: '' }

function Formulario() {
  const { sessao, vitrineService } = useModulo()
  const { entrou, nome: meuNome, email: meuEmail } = useEstado(sessao)
  const [digitada, setDigitada] = useState<Partial<MensagemDigitada>>({})
  const [enviada, setEnviada] = useState('')
  const { formulario, erros, conferir, limpar } = useErros<string>({})
  const { enviando, aviso, enviar } = useEnvio(conferir)
  const pronto = useRef<HTMLDivElement>(null)
  useEffect(() => { if (enviada) pronto.current?.focus() }, [enviada])

  // Quem entrou na conta não precisa digitar de novo.
  const mensagem = { ...VAZIA, ...(entrou && { nome: meuNome, email: meuEmail }), ...digitada }
  const { assunto, texto, site } = mensagem
  const mudar = (parte: Partial<MensagemDigitada>) => { limpar(...Object.keys(parte)); setDigitada((anterior) => ({ ...anterior, ...parte })) }
  const campo = (nome: 'nome' | 'email' | 'telefone' | 'pedido') => ({ nome, valor: mensagem[nome], erro: erros[nome], mudar: (valor: string) => { mudar({ [nome]: valor }) } })

  if (enviada) {
    return (
      <div ref={pronto} tabIndex={-1} role="status">
        <p className="aviso-add">Recebemos a sua mensagem. A resposta vai para {enviada}.</p>
        <button className="btn btn--sec" type="button" onClick={() => { setEnviada(''); setDigitada({}) }}>Escrever outra mensagem</button>
      </div>
    )
  }
  return (
    <form ref={formulario} noValidate onSubmit={(evento) => {
      evento.preventDefault()
      if (!conferir(conferirMensagem(mensagem))) return
      void enviar(async () => {
        await vitrineService.enviarMensagem({ ...mensagem, pedido: falaDePedido(assunto) ? Number(mensagem.pedido) : 0 })
        setEnviada(mensagem.email.trim())
      })
    }}>
      <div className="form">
        <Campo {...campo('nome')} rotulo="Seu nome" completar="name" maximo={120} />
        <Campo {...campo('email')} rotulo="Seu e-mail" dica="Exemplo: nome@email.com" tipo="email" completar="email" maximo={254} largura="meio" />
        <Campo {...campo('telefone')} rotulo="Celular" dica="Exemplo: (11) 90000-0000" opcional tipo="tel" completar="tel-national" formatar={formatarTelefone} maximo={15} largura="meio" />
        <div className="campo">
          <label htmlFor="assunto">Assunto</label>
          <select id="assunto" value={assunto} aria-invalid={erros.assunto ? true : undefined} aria-describedby="assunto-erro" onChange={({ target }) => { mudar({ assunto: target.value as AssuntoDaMensagem | '' }) }}>
            <option value="">Escolha o assunto</option>
            {Object.entries(ASSUNTOS).map(([id, nome]) => <option key={id} value={id}>{nome}</option>)}
          </select>
          <ErroDoGrupo id="assunto-erro" texto={erros.assunto} />
        </div>
        {falaDePedido(assunto) && <Campo {...campo('pedido')} rotulo="Número do pedido" dica="Está no e-mail que mandamos." opcional teclado="numeric" maximo={9} />}
        <div className="campo">
          <label htmlFor="texto">Sua mensagem</label>
          <textarea id="texto" rows={6} maxLength={3000} value={texto} aria-invalid={erros.texto ? true : undefined} aria-describedby="texto-erro" onChange={({ target }) => { mudar({ texto: target.value }) }} />
          <ErroDoGrupo id="texto-erro" texto={erros.texto} />
        </div>
      </div>
      {/* Só um programa acha e preenche este campo. */}
      <div className="isca" aria-hidden="true"><label htmlFor="site">Não preencha</label><input id="site" name="site" tabIndex={-1} autoComplete="off" value={site} onChange={({ target }) => { mudar({ site: target.value }) }} /></div>
      <Aviso texto={aviso} />
      <button className="btn btn--grande" type="submit" disabled={enviando}>{enviando ? 'Enviando…' : 'Enviar mensagem'}</button>
    </form>
  )
}
