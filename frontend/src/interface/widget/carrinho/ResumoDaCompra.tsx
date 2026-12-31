import { Link } from 'react-router'
import type { ResumoCarrinho } from '../../../domain/carrinho'
import { emReais } from '../../../domain/dinheiro'
import { useModulo } from '../../configuration/module/app.module'
import { rota } from '../../configuration/routes/rota'
import { useEstado } from '../../util/use-estado'
import { Parcela } from '../produto/Parcela'
import { BarraFreteGratis } from './BarraFreteGratis'
import { EscolhaDeEntrega } from './EscolhaDeEntrega'
import { FormularioCep } from './FormularioCep'

export function ResumoDaCompra({ resumo, atualizando, recalcular }: { resumo: ResumoCarrinho; atualizando: boolean; recalcular: () => void }) {
  const { carrinho } = useModulo()
  const { cep, servico } = useEstado(carrinho)
  const { entrega } = resumo
  // A escolha dela aparece na hora, antes da conta voltar.
  const escolhida = entrega.opcoes.some(({ id }) => id === servico) ? servico : entrega.escolhida
  const valorDaEntrega = entrega.opcoes.find(({ id }) => id === entrega.escolhida)?.valorCentavos

  return (
    <aside className="resumo" aria-labelledby="titulo-resumo">
      <h2 id="titulo-resumo">Resumo</h2>
      <BarraFreteGratis freteGratis={resumo.freteGratis} />
      <FormularioCep
        secundario rotulo="CEP para calcular a entrega" cep={cep} aviso={atualizando ? '' : entrega.aviso}
        calcular={(novo) => { if (novo === cep) recalcular(); else carrinho.informarCep(novo) }}
      />
      <EscolhaDeEntrega entrega={entrega} escolhida={escolhida} escolher={(id) => { carrinho.escolherServico(id) }} />
      <dl className={atualizando ? 'contas lista-carregando' : 'contas'} aria-busy={atualizando}>
        <div><dt>Produtos</dt><dd>{emReais(resumo.produtosCentavos)}</dd></div>
        {valorDaEntrega !== undefined && <div><dt>Entrega</dt><dd>{valorDaEntrega === 0 ? 'Grátis' : emReais(valorDaEntrega)}</dd></div>}
        <div className="contas-total"><dt>{valorDaEntrega === undefined ? 'Total sem a entrega' : 'Total'}</dt><dd>{emReais(resumo.totalCentavos)}</dd></div>
      </dl>
      <Parcela parcelamento={resumo.parcelamento} complemento=" no cartão" />
      <Link className="btn btn--grande btn--cheio" to={rota.compra}>Continuar a compra</Link>
      <Link className="link" to={rota.produtos}>Escolher mais produtos</Link>
    </aside>
  )
}
