import { Link } from 'react-router'
import type { ResumoProduto } from '../../../domain/vitrine'
import { Icone } from '../icone/Icone'
import { CartaoProduto } from '../produto/CartaoProduto'

interface Props { id: string; titulo: string; frase: string; verTodos: string; destino: string; produtos: ResumoProduto[]; painel?: boolean }

export function VitrineProdutos({ id, titulo, frase, verTodos, destino, produtos, painel }: Props) {
  if (produtos.length === 0) return null
  return (
    <section className={painel ? 'secao secao--painel' : 'secao'} aria-labelledby={id}>
      <div className="wrap"><div className={painel ? 'painel' : undefined}>
        <div className="secao-topo">
          <div><h2 id={id}>{titulo}</h2><p>{frase}</p></div>
          <Link className="link-seta" to={destino}>{verTodos} <Icone nome="seta" /></Link>
        </div>
        <div className="produtos-grade">{produtos.map((produto) => <CartaoProduto key={produto.endereco} produto={produto} />)}</div>
      </div></div>
    </section>
  )
}
