import { useState } from 'react'
import { emReais } from '../../../domain/dinheiro'
import { type AcaoDaLinha, comErrosPrimeiro, contarAcao, type LinhaDaPrevia } from '../../../domain/importacao'

const LINHAS_NA_TELA = 50

export function LinhasDaImportacao({ linhas, nomes }: { linhas: LinhaDaPrevia[]; nomes: Record<AcaoDaLinha, string> }) {
  const [todas, setTodas] = useState(false)
  const ordenadas = comErrosPrimeiro(linhas)
  return (
    <>
      <dl className="numeros-painel">
        {(['criar', 'atualizar', 'rejeitar'] as const).map((acao) => <div key={acao}><dt>{nomes[acao]}</dt><dd>{contarAcao(linhas, acao)}</dd></div>)}
      </dl>
      <div className="tabela-caixa"><table className="tabela">
        <thead><tr><th scope="col">Linha</th><th scope="col">Produto</th><th scope="col">Situação</th><th scope="col" className="numero">Preço</th><th scope="col" className="numero">Estoque</th></tr></thead>
        <tbody>{(todas ? ordenadas : ordenadas.slice(0, LINHAS_NA_TELA)).map(({ numero, nome, opcao, sku, acao, motivo, precoCentavos, saldoAtual, saldo }) => {
          const recusada = acao === 'rejeitar'
          return (
            <tr key={numero}>
              <td data-rotulo="Linha">{numero}</td>
              <th scope="row">{nome || 'Sem nome'}{opcao && `, ${opcao}`}<span className="menor">{sku || 'Sem SKU'}</span></th>
              <td data-rotulo="Situação"><span><strong className={recusada ? 'ruim' : undefined}>{nomes[acao]}</strong>{motivo && <span className="menor">{motivo}</span>}</span></td>
              <td data-rotulo="Preço" className="numero">{recusada ? '—' : emReais(precoCentavos)}</td>
              <td data-rotulo="Estoque" className="numero">{recusada ? '—' : acao === 'atualizar' && saldo !== saldoAtual ? `de ${saldoAtual} para ${saldo}` : saldo}</td>
            </tr>
          )
        })}</tbody>
      </table></div>
      {!todas && linhas.length > LINHAS_NA_TELA && <button className="link" type="button" onClick={() => { setTodas(true) }}>Mostrar todas as {linhas.length} linhas</button>}
    </>
  )
}
