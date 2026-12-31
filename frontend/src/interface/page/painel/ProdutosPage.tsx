import { Link, useSearchParams } from 'react-router'
import { emReais } from '../../../domain/dinheiro'
import { nomeDaSituacao, type ProdutoNaLista } from '../../../domain/painel'
import { enderecoDaFotoPequena } from '../../../domain/vitrine'
import { useModulo } from '../../configuration/module/app.module'
import { rota } from '../../configuration/routes/rota'
import { usePainel } from '../../util/use-painel'
import { Carregado } from '../../widget/painel/Carregado'
import { Selo } from '../../widget/painel/Selo'

export function ProdutosPage() {
  const { painel, painelService } = useModulo()
  const [busca, setBusca] = useSearchParams()
  const texto = busca.get('q') ?? ''
  const situacao = busca.get('situacao') ?? ''
  const recurso = usePainel(painel.produtos, `${situacao}|${texto}`, () => painelService.obterProdutos(texto, situacao), 'produtos')
  return (
    <>
      <title>Produtos — Painel eCraft</title>
      <div className="titulo-e-acao">
        <h1 className="titulo-tela">Produtos</h1>
        <div className="acoes-painel">
          <Link className="link" to={rota.painel.importar}>Importar planilha</Link>
          <Link className="link" to={rota.painel.fotos}>Enviar fotos pelo código</Link>
          <Link className="btn btn--grande" to={rota.painel.novoProduto}>Cadastrar um produto</Link>
        </div>
      </div>
      <form className="busca-painel" role="search" key={`${situacao}|${texto}`} onSubmit={(evento) => {
        evento.preventDefault()
        const dados = new FormData(evento.currentTarget)
        setBusca(Object.fromEntries(['q', 'situacao'].map((nome) => [nome, String(dados.get(nome)).trim()]).filter(([, valor]) => valor)) as Record<string, string>)
      }}>
        <div className="campo"><label htmlFor="q">Nome ou código</label><input id="q" name="q" type="search" defaultValue={texto} /></div>
        <div className="campo"><label htmlFor="situacao">Situação</label>
          <select id="situacao" name="situacao" defaultValue={situacao}>
            <option value="">Todas</option>
            {Object.entries(nomeDaSituacao).map(([valor, nome]) => <option key={valor} value={valor}>{nome}</option>)}
          </select>
        </div>
        <button className="btn btn--sec" type="submit">Procurar</button>
      </form>
      <Carregado recurso={recurso}>{(produtos) => <Lista produtos={produtos} />}</Carregado>
    </>
  )
}

function Lista({ produtos }: { produtos: ProdutoNaLista[] }) {
  if (!produtos.length) return <p role="status">Nenhum produto encontrado.</p>
  return (
    <>
      <p role="status">{produtos.length === 1 ? '1 produto' : `${produtos.length} produtos`}</p>
      <div className="tabela-caixa"><table className="tabela">
        <thead><tr><th scope="col">Produto</th><th scope="col">Código</th><th scope="col">Opções</th><th scope="col" className="numero">Preço</th><th scope="col">Situação</th></tr></thead>
        <tbody>{produtos.map(({ id, nome, codigo, foto, opcoes, precoCentavos, situacao, saldao }) => (
          <tr key={id}>
            <th scope="row"><span className="com-foto"><span className="mini-foto">{foto.arquivo && <img src={enderecoDaFotoPequena(foto.arquivo)} alt="" width="54" height="54" loading="lazy" />}</span><Link className="link" to={rota.painel.produto(id)}>{nome}</Link></span></th>
            <td data-rotulo="Código">{codigo}</td>
            <td data-rotulo="Opções">{opcoes}</td>
            <td data-rotulo="Preço" className="numero">{emReais(precoCentavos)}</td>
            <td data-rotulo="Situação"><span><Selo situacao={situacao} />{saldao && <span className="menor">No Saldão</span>}</span></td>
          </tr>
        ))}</tbody>
      </table></div>
    </>
  )
}
