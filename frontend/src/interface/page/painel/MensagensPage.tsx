import { useState } from 'react'
import { Link } from 'react-router'
import { formatarTelefone } from '../../../domain/compra'
import { ASSUNTOS } from '../../../domain/mensagem'
import type { MensagemRecebida } from '../../../domain/painel'
import { emDataEHora } from '../../../domain/pedido'
import { useModulo } from '../../configuration/module/app.module'
import { rota } from '../../configuration/routes/rota'
import { useEnvio } from '../../util/use-envio'
import { usePainel } from '../../util/use-painel'
import { Aviso } from '../../widget/formulario/Aviso'
import { Carregado } from '../../widget/painel/Carregado'

export function MensagensPage() {
  const { painel, painelService } = useModulo()
  const recurso = usePainel(painel.mensagens, 'mensagens', () => painelService.obterMensagens())
  return (
    <>
      <title>Mensagens — Painel eCraft</title>
      <h1 className="titulo-tela">Mensagens</h1>
      <p>O que as clientes escrevem em “Falar com a gente”. Responda pelo e-mail ou pelo WhatsApp e depois marque como respondida.</p>
      <Carregado recurso={recurso}>{(mensagens) => (mensagens.length === 0 ? <p>Nenhuma mensagem ainda.</p> : (
        <ul className="ajustes-painel">{mensagens.map((mensagem) => <Mensagem key={mensagem.id} mensagem={mensagem} atualizar={recurso.tentarDeNovo} />)}</ul>
      ))}</Carregado>
    </>
  )
}

function Mensagem({ mensagem: { id, nome, email, telefone, assunto, pedido, texto, criadaEm, respondidaEm, responsavel }, atualizar }: { mensagem: MensagemRecebida; atualizar: () => void }) {
  const { painelService } = useModulo()
  const { enviando, aviso, enviar } = useEnvio()
  const [excluindo, setExcluindo] = useState(false)
  const fazer = (chamar: () => Promise<void>) => { void enviar(async () => { await chamar(); atualizar() }) }
  return (
    <li>
      <h2 className="titulo-parte">{ASSUNTOS[assunto]}, de {nome}</h2>
      <p className="menor">{emDataEHora(criadaEm)}{respondidaEm && `. Respondida por ${responsavel} em ${emDataEHora(respondidaEm)}`}</p>
      {pedido > 0 && <p><Link className="link" to={rota.painel.pedido(pedido)}>Pedido {pedido}</Link> <span className="menor">O número foi escrito pela pessoa. Confira se o pedido é dela.</span></p>}
      <p className="texto-recebido">{texto}</p>
      <div className="acoes-painel">
        <a className="link" href={`mailto:${email}?${new URLSearchParams({ subject: `eCraft: ${ASSUNTOS[assunto]}` }).toString().replaceAll('+', '%20')}`}>{email}</a>
        {telefone && <a className="link" href={`https://wa.me/55${telefone}`}>WhatsApp {formatarTelefone(telefone)}</a>}
      </div>
      <Aviso texto={aviso} />
      <div className="acoes-painel">
        <button className="btn btn--sec" type="button" disabled={enviando} onClick={() => { fazer(() => painelService.marcarMensagem(id, !respondidaEm)) }}>{respondidaEm ? 'Voltar para sem resposta' : 'Marcar como respondida'}<span className="so-leitor"> a mensagem de {nome}</span></button>
        {excluindo ? (
          <div className="acoes-painel" role="group" aria-label={`Excluir a mensagem de ${nome}?`}>
            <button className="btn" type="button" autoFocus disabled={enviando} onClick={() => { fazer(() => painelService.excluirMensagem(id)) }}>Sim, excluir</button>
            <button className="btn btn--sec" type="button" onClick={() => { setExcluindo(false) }}>Cancelar</button>
          </div>
        ) : <button className="link" type="button" onClick={() => { setExcluindo(true) }}>Excluir<span className="so-leitor"> a mensagem de {nome}</span></button>}
      </div>
    </li>
  )
}
