import { Link } from 'react-router'
import { emReais } from '../../../domain/dinheiro'
import { enderecoDaFoto, type ResumoProduto, tamanhosDaFoto } from '../../../domain/vitrine'
import { rota } from '../../configuration/routes/rota'
import { Icone } from '../icone/Icone'
import { Favoritar } from './Favoritar'
import { Parcela } from './Parcela'

export function CartaoProduto({ produto }: { produto: ResumoProduto }) {
  const { endereco, titulo, foto, precoCentavos, parcelamento, saldao, novo, semEstoque } = produto
  return (
    <article className="produto">
      <div className="foto foto--img">
        {semEstoque ? <span className="selo selo--sem">Sem estoque</span>
          : saldao ? <span className="selo selo--saldao">Saldão</span>
          : novo && <span className="selo">Novo</span>}
        <img
          src={enderecoDaFoto(foto.arquivo)} srcSet={tamanhosDaFoto(foto.arquivo)} sizes="(max-width: 56rem) 46vw, 18rem"
          alt={foto.descricao} width="640" height="640" loading="lazy"
        />
      </div>
      <div className="info">
        <h3><Link to={rota.produto(endereco)}>{titulo}</Link></h3>
        <p className="preco">{emReais(precoCentavos)}</p>
        <Parcela parcelamento={parcelamento} />
      </div>
      <Favoritar endereco={endereco} titulo={titulo} />
      <span className="ver-opcoes" aria-hidden="true">Ver opções <Icone nome="seta" /></span>
    </article>
  )
}
