import { Fragment, useState } from 'react'
import { useParams } from 'react-router'
import type { DetalheProduto } from '../../../domain/vitrine'
import { useModulo } from '../../configuration/module/app.module'
import { rota } from '../../configuration/routes/rota'
import { useMoldura } from '../../util/use-moldura'
import { useRecurso } from '../../util/use-recurso'
import { Comprar } from '../../widget/detalhe/Comprar'
import { Galeria } from '../../widget/detalhe/Galeria'
import { Falhou } from '../../widget/estado/Falhou'
import { CartaoProduto } from '../../widget/produto/CartaoProduto'
import { Migalhas } from '../../widget/produto/Migalhas'

export function ProdutoPage() {
  const { endereco = '' } = useParams()
  const { produto, vitrineService } = useModulo()
  const recurso = useRecurso(produto, endereco, () => vitrineService.obterProduto(endereco))
  if (recurso.situacao === 'falhou') return <div className="tela-vazia"><Falhou {...recurso} /></div>
  if (recurso.situacao === 'carregando') return <p className="carregando" role="status">Carregando…</p>
  return <Detalhe key={endereco} produto={recurso.dado} />
}

function Detalhe({ produto }: { produto: DetalheProduto }) {
  const [escolhido, setEscolhido] = useState('')
  const departamento = useMoldura()?.departamentos.find(({ id }) => id === produto.departamentos[0])
  const { opcoes, fotos, saldao, novo } = produto
  const opcao = opcoes.find(({ sku }) => sku === escolhido)
    ?? opcoes.find(({ principal, disponivel }) => principal && disponivel > 0)
    ?? opcoes.find(({ disponivel }) => disponivel > 0)
    ?? opcoes.find(({ principal }) => principal) ?? opcoes[0]
  if (!opcao) return null

  return (
    <>
      <title>{`${produto.nome} — eCraft`}</title>
      <Migalhas caminho={[...(departamento ? [{ nome: departamento.nome, destino: rota.departamento(departamento.id) }] : []), { nome: produto.nome }]} />
      <div className="pagina-produto">
        <Galeria fotos={fotos} selo={saldao ? <span className="selo selo--saldao">Saldão</span> : novo && <span className="selo">Novo</span>} />
        <Comprar produto={produto} opcao={opcao} escolher={setEscolhido} />
      </div>
      <div className="detalhes">
        <section>
          <h2>Sobre este produto</h2>
          {produto.descricao.split(/\n+/).filter(Boolean).map((paragrafo) => <p key={paragrafo}>{paragrafo}</p>)}
        </section>
        <section>
          <h2>Medidas e detalhes</h2>
          <dl className="medidas">
            {[{ nome: produto.rotuloOpcao, valor: opcao.nome }, ...produto.caracteristicas].map(({ nome, valor }) => <Fragment key={nome + valor}><dt>{nome}</dt><dd>{valor}</dd></Fragment>)}
          </dl>
        </section>
      </div>
      {produto.relacionados.length > 0 && (
        <section className="combina" aria-labelledby="combina">
          <div className="secao-topo"><h2 id="combina">Combine com</h2></div>
          <div className="produtos-grade">{produto.relacionados.map((relacionado) => <CartaoProduto key={relacionado.endereco} produto={relacionado} />)}</div>
        </section>
      )}
    </>
  )
}
