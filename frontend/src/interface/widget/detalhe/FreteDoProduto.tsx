import { descreverPrazo, mesmoSku, montarPedido } from '../../../domain/carrinho'
import { emReais } from '../../../domain/dinheiro'
import { useModulo } from '../../configuration/module/app.module'
import { useEstado } from '../../util/use-estado'
import { useRecurso } from '../../util/use-recurso'
import { BarraFreteGratis } from '../carrinho/BarraFreteGratis'
import { FormularioCep } from '../carrinho/FormularioCep'
import { Icone } from '../icone/Icone'

/** Calcula com o que já está no carrinho, porque tudo vai na mesma caixa. */
export function FreteDoProduto({ sku, quantidade, diasParaPostar }: { sku: string; quantidade: number; diasParaPostar: number }) {
  const { carrinho, cotacao, carrinhoService } = useModulo()
  const guardado = useEstado(carrinho)
  const pedido = montarPedido(guardado)
  const repetido = pedido.itens.find((item) => mesmoSku(item.sku, sku))
  if (repetido) repetido.quantidade += quantidade
  else pedido.itens.push({ sku, quantidade })

  const recurso = useRecurso(cotacao, JSON.stringify(pedido), () => carrinhoService.calcular(pedido), sku)
  const resumo = recurso.situacao === 'pronto' ? recurso.dado : recurso.situacao === 'carregando' ? recurso.anterior : undefined
  const aviso = recurso.situacao === 'falhou' ? recurso.falha.message : recurso.situacao === 'pronto' ? recurso.dado.entrega.aviso : ''
  const opcoes = resumo?.entrega.opcoes ?? []

  return (
    <section className="frete" aria-labelledby="titulo-frete">
      <h2 id="titulo-frete"><Icone nome="caminhao" /> Calcule o frete e o prazo</h2>
      <FormularioCep
        rotulo="Seu CEP" cep={guardado.cep} aviso={aviso}
        calcular={(cep) => { if (cep === guardado.cep) recurso.tentarDeNovo(); else carrinho.informarCep(cep) }}
      />
      <div role="status" aria-busy={recurso.situacao === 'carregando'}>
        {opcoes.length > 0 && (
          <ul className="fretes">
            {opcoes.map((opcao) => (
              <li key={opcao.id}>
                <span><strong>{opcao.nome}</strong>Chega em {descreverPrazo(opcao)}</span>
                <b className={opcao.valorCentavos === 0 ? 'gratis' : undefined}>{opcao.valorCentavos === 0 ? 'Grátis' : emReais(opcao.valorCentavos)}</b>
              </li>
            ))}
          </ul>
        )}
      </div>
      {resumo && <BarraFreteGratis freteGratis={resumo.freteGratis} />}
      {guardado.itens.length > 0 && <p className="dica">Contando o que já está no seu carrinho.</p>}
      <p className="dica">Postamos em até {diasParaPostar} {diasParaPostar === 1 ? 'dia útil' : 'dias úteis'}. O prazo mostrado já conta isso.</p>
    </section>
  )
}
