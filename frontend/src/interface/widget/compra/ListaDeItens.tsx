import { emReais } from '../../../domain/dinheiro'
import type { ItemComprado } from '../../../domain/pedido'
import { enderecoDaFotoPequena } from '../../../domain/vitrine'

export function ListaDeItens({ itens }: { itens: ItemComprado[] }) {
  return (
    <ul className="mini-itens">
      {itens.map(({ sku, nome, rotuloOpcao, opcao, foto, quantidade, totalCentavos }) => (
        <li key={sku}>
          <span className="mini-foto">{foto.arquivo && <img src={enderecoDaFotoPequena(foto.arquivo)} alt="" width="58" height="58" />}</span>
          <span><strong>{nome}</strong><span>{opcao && `${rotuloOpcao}: ${opcao} · `}{quantidade} {quantidade === 1 ? 'unidade' : 'unidades'}</span></span>
          <b>{emReais(totalCentavos)}</b>
        </li>
      ))}
    </ul>
  )
}
