import { Link } from 'react-router'
import foto from '../../../assets/webp/como-comprar.webp'
import { descreverFormas } from '../../../domain/pedido'
import { rota } from '../../configuration/routes/rota'
import { useMoldura } from '../../util/use-moldura'

export function ComoComprar() {
  const formas = useMoldura()?.vantagens.formas
  return (
    <section className="como" aria-labelledby="como-titulo">
      <div className="wrap">
        <figure className="como-foto">
          <img src={foto} alt="Senhora sorrindo ao fazer uma compra pelo celular, com o cartão na mão, em seu ateliê" width="900" height="900" loading="lazy" />
        </figure>
        <div className="como-corpo">
          <div>
            <h2 id="como-titulo">Comprar é simples</h2>
            <p>Em 3 passos. Se tiver dúvida, o botão de ajuda está sempre no canto da tela.</p>
            <Link className="btn" to={rota.ajuda('comprar')}>Ver o passo a passo</Link>
          </div>
          <ol className="passos">
            <li><strong>Escolha</strong><span>Procure o produto e a opção, como cor ou tamanho.</span></li>
            <li><strong>Confira o frete</strong><span>Digite o CEP e veja o valor e o prazo antes de pagar.</span></li>
            <li><strong>Pague</strong><span>{formas ? `${descreverFormas(formas.filter((forma) => forma !== 'saldo' || formas.length === 1))}, em` : 'Em'} ambiente seguro do Mercado Pago.</span></li>
          </ol>
        </div>
      </div>
    </section>
  )
}
