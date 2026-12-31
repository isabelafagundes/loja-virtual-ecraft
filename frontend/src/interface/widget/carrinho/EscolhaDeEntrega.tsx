import { descreverPrazo, type ResumoCarrinho } from '../../../domain/carrinho'
import { emReais } from '../../../domain/dinheiro'

export function EscolhaDeEntrega({ entrega: { opcoes }, escolhida, escolher }: { entrega: ResumoCarrinho['entrega']; escolhida: string; escolher: (id: string) => void }) {
  if (opcoes.length === 0) return null
  return (
    <fieldset className="escolhas">
      <legend>Escolha a entrega</legend>
      {opcoes.map((opcao) => (
        <label className="escolha" key={opcao.id}>
          <input type="radio" name="servico" checked={opcao.id === escolhida} onChange={() => { escolher(opcao.id) }} />
          <span><strong>{opcao.nome}</strong><span>Chega em {descreverPrazo(opcao)}</span></span>
          <b className={opcao.valorCentavos === 0 ? 'gratis' : undefined}>{opcao.valorCentavos === 0 ? 'Grátis' : emReais(opcao.valorCentavos)}</b>
        </label>
      ))}
    </fieldset>
  )
}
