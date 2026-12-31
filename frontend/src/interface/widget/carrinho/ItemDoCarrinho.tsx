import { Link } from 'react-router'
import type { ItemCalculado } from '../../../domain/carrinho'
import { emReais } from '../../../domain/dinheiro'
import { enderecoDaFotoPequena } from '../../../domain/vitrine'
import { rota } from '../../configuration/routes/rota'
import { Quantidade } from './Quantidade'

interface Props {
  item: ItemCalculado
  pedida: number
  /** Acabou de voltar pelo Desfazer: recebe o foco. */
  voltou: boolean
  mudar: (quantidade: number) => void
  remover: () => void
}

export function ItemDoCarrinho({ item, pedida, voltou, mudar, remover }: Props) {
  const nome = item.nome || 'Produto que saiu da loja'
  const naLoja = item.situacao !== 'fora-da-loja'
  const compravel = naLoja && item.disponivel > 0
  const quantidade = Math.min(pedida, item.disponivel)
  return (
    <li className={compravel ? 'item' : 'item item--sem'}>
      <div className="item-foto">
        {item.foto.arquivo && <img src={enderecoDaFotoPequena(item.foto.arquivo)} alt="" width="160" height="160" />}
      </div>
      <div className="item-nome">
        {naLoja ? <Link to={rota.produto(item.endereco)}>{nome}</Link> : <strong>{nome}</strong>}
        {item.opcao && <p>{item.rotuloOpcao}: {item.opcao}</p>}
        {compravel ? <p>{emReais(item.precoCentavos)} cada</p>
          : <p className="item-aviso">{naLoja ? 'Acabou o estoque. Não entra na conta.' : 'Não vendemos mais. Não entra na conta.'}</p>}
      </div>
      <div className="item-acoes">
        {compravel && <Quantidade rotulo={`Quantidade de ${nome}, ${item.opcao}`} valor={quantidade} maximo={item.disponivel} mudar={mudar} />}
        <button className="link" type="button" autoFocus={voltou} aria-label={`Remover ${nome}, ${item.opcao}`} onClick={remover}>Remover</button>
        {compravel && quantidade >= item.disponivel && <p className="estoque">É tudo o que temos em estoque.</p>}
      </div>
      {compravel && <p className="item-preco">{emReais(item.totalCentavos)}</p>}
    </li>
  )
}
