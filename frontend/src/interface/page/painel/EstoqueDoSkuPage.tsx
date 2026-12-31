import { useState } from 'react'
import { Link, useParams } from 'react-router'
import { lerNumero } from '../../../domain/cadastro'
import { Falha } from '../../../domain/falha'
import { type EstoqueDoPainel, type Movimentacao, motivosDoAjuste } from '../../../domain/painel'
import { emData, emHora } from '../../../domain/pedido'
import { useModulo } from '../../configuration/module/app.module'
import { rota } from '../../configuration/routes/rota'
import { useEnvio } from '../../util/use-envio'
import { useErros } from '../../util/use-erros'
import { usePainel } from '../../util/use-painel'
import { Aviso } from '../../widget/formulario/Aviso'
import { Campo } from '../../widget/formulario/Campo'
import { Carregado } from '../../widget/painel/Carregado'

export function EstoqueDoSkuPage() {
  const { sku = '' } = useParams()
  const { painel, painelService } = useModulo()
  const recurso = usePainel(painel.estoqueDoSku, sku, () => painelService.obterEstoqueDoSku(sku))
  return (
    <>
      <Link className="link" to={rota.painel.estoque}>Voltar para o estoque</Link>
      <Carregado recurso={recurso}>{({ linha, historico }) => (
        <>
          <title>{`Estoque de ${linha.nome} — Painel eCraft`}</title>
          <h1 className="titulo-tela">{linha.nome}{linha.opcao && `, ${linha.opcao}`}</h1>
          <p>Código {linha.sku}</p>
          <dl className="numeros-painel">
            <div><dt>Na prateleira</dt><dd>{linha.saldo}</dd></div>
            <div><dt>Reservado em pedidos sem pagamento</dt><dd>{linha.reservado}</dd></div>
            <div><dt>Para vender</dt><dd>{linha.disponivel}{linha.baixo && <em className="ruim menor">{linha.disponivel > 0 ? 'Acabando' : 'Esgotado'}</em>}</dd></div>
          </dl>
          <Ajuste linha={linha} atualizar={recurso.tentarDeNovo} />
          <Historico movimentacoes={historico} />
        </>
      )}</Carregado>
    </>
  )
}

function Ajuste({ linha: { sku, saldo }, atualizar }: { linha: EstoqueDoPainel['linha']; atualizar: () => void }) {
  const { painel, painelService } = useModulo()
  const [quantidade, setQuantidade] = useState('')
  const [motivo, setMotivo] = useState<string>(motivosDoAjuste[0])
  const [detalhe, setDetalhe] = useState('')
  const [pronto, setPronto] = useState('')
  const { formulario, erros, conferir, limpar } = useErros<'quantidade' | 'detalhe'>({})
  const { enviando, aviso, enviar } = useEnvio(conferir)
  const outro = motivo === 'Outro motivo'
  return (
    <section className="cartao-form parte estreito" aria-labelledby="titulo-ajuste">
      <h2 id="titulo-ajuste">Ajustar a quantidade</h2>
      <form ref={formulario} className="form" noValidate onSubmit={(evento) => {
        evento.preventDefault()
        setPronto('')
        const novo = lerNumero(quantidade, 0)
        const errado = novo === null ? 'Escreva quantos tem agora. Exemplo: 10' : novo === saldo ? `Já são ${saldo}. Escreva a quantidade nova.` : ''
        if (!conferir({ ...(errado && { quantidade: errado }), ...(outro && !detalhe.trim() && { detalhe: 'Conte o motivo.' }) }) || novo === null) return
        void enviar(async () => {
          try {
            const texto = [outro ? '' : motivo, detalhe.trim()].filter(Boolean).join(': ')
            painel.estoqueDoSku.receber(sku, await painelService.ajustarEstoque(sku, saldo, novo, texto))
          } catch (falha) {
            // Mostra o número novo para a pessoa conferir, sem apagar o que ela digitou.
            if (falha instanceof Falha && falha.codigo === 'ESTOQUE_MUDOU') atualizar()
            throw falha
          }
          setPronto(`Pronto! Agora são ${novo} na prateleira.`)
          setQuantidade('')
          setDetalhe('')
        })
      }}>
        <Campo nome="quantidade" rotulo="Quantos tem na prateleira agora" dica="Conte também os que estão reservados." teclado="numeric" maximo={7} valor={quantidade} erro={erros.quantidade}
          mudar={(nova) => { limpar('quantidade'); setQuantidade(nova) }} />
        <div className="campo">
          <label htmlFor="motivo">Motivo</label>
          <select id="motivo" value={motivo} onChange={({ target }) => { limpar('detalhe'); setMotivo(target.value) }}>
            {motivosDoAjuste.map((nome) => <option key={nome}>{nome}</option>)}
          </select>
        </div>
        <Campo nome="detalhe" rotulo={outro ? 'Qual foi o motivo' : 'Detalhe'} opcional={!outro} maximo={200} valor={detalhe} erro={erros.detalhe} mudar={(novo) => { limpar('detalhe'); setDetalhe(novo) }} />
        <Aviso texto={aviso} />
        <p role="status">{pronto}</p>
        <button className="btn btn--grande" type="submit" disabled={enviando}>Salvar a quantidade</button>
      </form>
    </section>
  )
}

function Historico({ movimentacoes }: { movimentacoes: Movimentacao[] }) {
  return (
    <section className="parte" aria-labelledby="titulo-historico">
      <h2 className="titulo-parte" id="titulo-historico">Histórico</h2>
      {movimentacoes.length === 0 ? <p>Nenhuma mudança ainda.</p> : (
        <div className="tabela-caixa"><table className="tabela">
          <thead><tr><th scope="col">Quando</th><th scope="col">Mudança</th><th scope="col">Por quê</th><th scope="col">Quem</th></tr></thead>
          {/* Só cresce no começo: a distância até o fim identifica cada linha. */}
          <tbody>{movimentacoes.map(({ em, saldoAnterior, saldoNovo, motivo, responsavel }, posicao) => (
            <tr key={movimentacoes.length - posicao}>
              <th scope="row">{emData(em)}, {emHora(em)}</th>
              <td data-rotulo="Mudança">de {saldoAnterior} para {saldoNovo}</td>
              <td data-rotulo="Por quê">{motivo}</td>
              <td data-rotulo="Quem">{responsavel}</td>
            </tr>
          ))}</tbody>
        </table></div>
      )}
    </section>
  )
}
