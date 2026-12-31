import { emReaisCurto } from '../../../domain/dinheiro'
import { useMoldura } from '../../util/use-moldura'
import { BotaoTamanhoTexto } from '../botao/BotaoTamanhoTexto'
import { Icone } from '../icone/Icone'

export function FaixaVantagens() {
  const vantagens = useMoldura()?.vantagens
  return (
    <div className="barra-topo"><div className="wrap">
      <ul>
        {vantagens && <li><Icone nome="caminhao" /> Frete grátis a partir de {emReaisCurto(vantagens.freteGratisMinimoCentavos)}{!vantagens.freteGratisNoBrasil && '*'}</li>}
        {vantagens && vantagens.parcelasMaximas > 1 && <li><Icone nome="cartao" /> Até {vantagens.parcelasMaximas}x sem juros</li>}
        <li className="so-desk"><Icone nome="escudo" /> Compra segura</li>
      </ul>
      <BotaoTamanhoTexto />
    </div></div>
  )
}
