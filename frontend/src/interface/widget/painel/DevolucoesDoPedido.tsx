import { useState } from 'react'
import { emReais } from '../../../domain/dinheiro'
import { Falha } from '../../../domain/falha'
import { emData, emHora, FORMAS, type SituacaoDoPagamento } from '../../../domain/pedido'
import { aindaNaLoja, conferirDevolucao, type PagamentoDoPedido, podemVoltar, type Reembolso } from '../../../domain/pedido-do-painel'
import { useModulo } from '../../configuration/module/app.module'
import { useEnvio } from '../../util/use-envio'
import { useErros } from '../../util/use-erros'
import { Aviso } from '../formulario/Aviso'
import { Campo } from '../formulario/Campo'
import type { PropsDoPedido } from './AndamentoDoPedido'

const NOMES: Record<SituacaoDoPagamento, string> = { pendente: 'Esperando', aprovado: 'Aprovado', recusado: 'Recusado', cancelado: 'Cancelado', devolvido: 'Devolvido' }

export function DevolucoesDoPedido(props: PropsDoPedido) {
  const { pagamentos, reembolsos } = props.pedido
  const [aberto, setAberto] = useState(false)
  const comDinheiro = pagamentos.filter(({ restanteCentavos }) => restanteCentavos > 0)
  return (
    <section className="parte" aria-labelledby="titulo-pagamento">
      <h2 className="titulo-parte" id="titulo-pagamento">Pagamento e devoluções</h2>
      {pagamentos.length ? <Pagamentos pagamentos={pagamentos} /> : <p>Nenhum pagamento ainda.</p>}
      {reembolsos.length > 0 && <Reembolsos reembolsos={reembolsos} />}
      {comDinheiro.length > 0 && (aberto
        ? <Devolver {...props} comDinheiro={comDinheiro} fechar={() => { setAberto(false) }} />
        : <div className="acoes-painel acoes-painel--fim"><button className="btn btn--sec" type="button" onClick={() => { setAberto(true) }}>Devolver dinheiro</button></div>)}
    </section>
  )
}

function Pagamentos({ pagamentos }: { pagamentos: PagamentoDoPedido[] }) {
  return (
    <div className="tabela-caixa"><table className="tabela">
      <caption className="so-leitor">Pagamentos</caption>
      <thead><tr><th scope="col">Pagamento</th><th scope="col">Situação</th><th scope="col" className="numero">Valor</th><th scope="col" className="numero">Devolvido</th></tr></thead>
      <tbody>{pagamentos.map(({ id, forma, situacao, valorCentavos, devolvidoCentavos, criadoEm }) => (
        <tr key={id}>
          <th scope="row">{FORMAS[forma]}<span className="menor">{emData(criadoEm)}, {emHora(criadoEm)}</span></th>
          <td data-rotulo="Situação">{NOMES[situacao]}</td>
          <td data-rotulo="Valor" className="numero">{emReais(valorCentavos)}</td>
          <td data-rotulo="Devolvido" className="numero">{devolvidoCentavos ? emReais(devolvidoCentavos) : '—'}</td>
        </tr>
      ))}</tbody>
    </table></div>
  )
}

function Reembolsos({ reembolsos }: { reembolsos: Reembolso[] }) {
  return (
    <>
      <h3 className="parte">Devoluções</h3>
      <div className="tabela-caixa"><table className="tabela">
        <caption className="so-leitor">Devoluções</caption>
        <thead><tr><th scope="col">Quando</th><th scope="col">Motivo</th><th scope="col">Quem</th><th scope="col">Situação</th><th scope="col" className="numero">Valor</th></tr></thead>
        <tbody>{reembolsos.map(({ id, em, motivo, responsavel, situacao, recusa, valorCentavos }) => (
          <tr key={id}>
            <th scope="row">{emData(em)}, {emHora(em)}</th>
            <td data-rotulo="Motivo">{motivo}</td>
            <td data-rotulo="Quem">{responsavel}</td>
            <td data-rotulo="Situação"><span>
              {situacao === 'feito' ? 'Devolvido' : situacao === 'andando' ? 'Em andamento' : <em className="ruim">Não deu certo</em>}
              {situacao === 'andando' && <span className="menor">Sem resposta ainda. A loja tenta de novo sozinha.</span>}
              {recusa && <span className="menor">{recusa}</span>}
            </span></td>
            <td data-rotulo="Valor" className="numero">{emReais(valorCentavos)}</td>
          </tr>
        ))}</tbody>
      </table></div>
    </>
  )
}

function Devolver({ pedido, comDinheiro, receber, atualizar, fechar }: PropsDoPedido & { comDinheiro: PagamentoDoPedido[]; fechar: () => void }) {
  const { painelService } = useModulo()
  // Havendo dois, o último é o que veio em dobro.
  const [escolhido, setEscolhido] = useState(comDinheiro.at(-1)?.id ?? '')
  const [digitada, setDigitada] = useState({ tudo: true, valor: '', motivo: '' })
  const [voltam, setVoltam] = useState(aindaNaLoja(pedido))
  const [chave, setChave] = useState('')
  const { formulario, erros, conferir, limpar } = useErros<'valor' | 'motivo'>({})
  const { enviando, aviso, enviar } = useEnvio((achados) => { setChave(''); return conferir(achados) })
  const pagamento = comDinheiro.find(({ id }) => id === escolhido) ?? comDinheiro.at(-1)
  if (!pagamento) return null
  const restante = pagamento.restanteCentavos
  const { centavos, erros: achados } = conferirDevolucao(digitada, restante)
  const perguntar = podemVoltar(pedido, centavos)
  const mudar = (parte: Partial<typeof digitada>) => { limpar('valor', 'motivo'); setDigitada({ ...digitada, ...parte }) }

  if (chave) return (
    <div className="cartao-form parte estreito" role="group" aria-labelledby="titulo-confirmar">
      <h3 id="titulo-confirmar">Devolver {emReais(centavos)}?</h3>
      <p>O dinheiro volta para {pedido.comprador.nome || 'a cliente'} pela mesma forma de pagamento. <strong>Não dá para desfazer.</strong></p>
      {perguntar && <p>{voltam ? 'Os produtos voltam para o estoque.' : 'Os produtos não voltam para o estoque.'}</p>}
      <Aviso texto={aviso} />
      <div className="atalhos">
        <button className="btn btn--grande" type="button" autoFocus disabled={enviando} onClick={() => {
          void enviar(async () => {
            try {
              const novo = await painelService.reembolsar(pedido.numero, { chave, pagamento: pagamento.id, valorCentavos: centavos, restanteVistoCentavos: restante, motivo: digitada.motivo.trim(), voltamPecas: perguntar && voltam })
              const situacao = novo.reembolsos.find(({ id }) => id === chave)?.situacao
              receber(novo, situacao === 'feito' ? `Pronto! Devolvemos ${emReais(centavos)}.` : situacao === 'andando' ? 'A devolução foi pedida, mas ainda não tivemos resposta. A loja tenta de novo sozinha.' : 'A devolução não foi aceita. Veja o motivo na lista de devoluções.')
              fechar()
            } catch (falha) {
              // Outra pessoa mexeu no pedido: mostra os valores novos.
              if (falha instanceof Falha && falha.codigo === 'REEMBOLSO_MUDOU') atualizar()
              throw falha
            }
          })
        }}>Sim, devolver {emReais(centavos)}</button>
        <button className="btn btn--grande btn--sec" type="button" disabled={enviando} onClick={() => { setChave('') }}>Voltar</button>
      </div>
    </div>
  )
  return (
    <div className="cartao-form parte estreito">
      <h3>Devolver dinheiro</h3>
      <form ref={formulario} className="form" noValidate onSubmit={(evento) => {
        evento.preventDefault()
        if (conferir(achados)) setChave(crypto.randomUUID())
      }}>
        {comDinheiro.length > 1 && (
          <div className="campo">
            <label htmlFor="pagamento">Qual pagamento</label>
            <select id="pagamento" value={pagamento.id} onChange={({ target }) => { limpar('valor'); setEscolhido(target.value) }}>
              {comDinheiro.map(({ id, forma, criadoEm, restanteCentavos }) => <option key={id} value={id}>{FORMAS[forma]}, {emData(criadoEm)} {emHora(criadoEm)}, {emReais(restanteCentavos)}</option>)}
            </select>
          </div>
        )}
        <fieldset className="escolha-painel">
          <legend>Quanto devolver</legend>
          <label className="marcar"><input type="radio" name="quanto" checked={digitada.tudo} onChange={() => { mudar({ tudo: true }) }} />Tudo: {emReais(restante)}</label>
          <label className="marcar"><input type="radio" name="quanto" checked={!digitada.tudo} onChange={() => { mudar({ tudo: false }) }} />Só uma parte</label>
        </fieldset>
        {!digitada.tudo && <Campo nome="valor" rotulo="Valor em reais" dica={`Até ${emReais(restante)}.`} teclado="decimal" maximo={12} valor={digitada.valor} erro={erros.valor} mudar={(valor) => { mudar({ valor }) }} />}
        <Campo nome="motivo" rotulo="Motivo" dica="Fica no histórico. A cliente não vê." maximo={200} valor={digitada.motivo} erro={erros.motivo} mudar={(motivo) => { mudar({ motivo }) }} />
        {perguntar && <label className="marcar"><input type="checkbox" checked={voltam} onChange={({ target }) => { setVoltam(target.checked) }} />Colocar os produtos de volta no estoque</label>}
        <Aviso texto={aviso} />
        <div className="atalhos">
          <button className="btn btn--grande" type="submit">Continuar</button>
          <button className="btn btn--grande btn--sec" type="button" onClick={fechar}>Cancelar</button>
        </div>
      </form>
    </div>
  )
}
