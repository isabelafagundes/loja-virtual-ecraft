import { useEffect, useRef, useState } from 'react'
import { Link } from 'react-router'
import carrinhoVazio from '../../../assets/webp/carrinho-vazio.webp'
import { compararComVisto, type ItemGuardado, mesmoSku, montarPedido } from '../../../domain/carrinho'
import { useModulo } from '../../configuration/module/app.module'
import { rota } from '../../configuration/routes/rota'
import { useEstado } from '../../util/use-estado'
import { useRecurso } from '../../util/use-recurso'
import { AvisoDeMudancas } from '../../widget/carrinho/AvisoDeMudancas'
import { ItemDoCarrinho } from '../../widget/carrinho/ItemDoCarrinho'
import { ResumoDaCompra } from '../../widget/carrinho/ResumoDaCompra'
import { Falhou } from '../../widget/estado/Falhou'
import { Vazio } from '../../widget/estado/Vazio'
import { Migalhas } from '../../widget/produto/Migalhas'

interface Removido { item: ItemGuardado; posicao: number; nome: string }

export function CarrinhoPage() {
  const { carrinho, calculo, carrinhoService } = useModulo()
  const guardado = useEstado(carrinho)
  const pedido = montarPedido(guardado)
  const recurso = useRecurso(calculo, JSON.stringify(pedido), () => carrinhoService.calcular(pedido), 'carrinho')
  const [removido, setRemovido] = useState<Removido>()
  const [devolvido, setDevolvido] = useState('')
  const desfazer = useRef<HTMLButtonElement>(null)

  useEffect(() => { if (removido) desfazer.current?.focus() }, [removido])

  const resumo = recurso.situacao === 'pronto' ? recurso.dado : recurso.situacao === 'carregando' ? recurso.anterior : undefined
  const itens = guardado.itens.flatMap(({ sku, quantidade }) => {
    const calculado = resumo?.itens.find((item) => mesmoSku(item.sku, sku))
    return calculado ? [{ calculado, quantidade }] : []
  })
  const topo = <><title>Seu carrinho — eCraft</title><Migalhas caminho={[{ nome: 'Carrinho' }]} /></>
  const avisoRemovido = removido && (
    <div className="desfazer" role="status">
      <span>Item removido: {removido.nome}.</span>
      <button ref={desfazer} className="btn btn--sec" type="button" onClick={() => { carrinho.devolver(removido); setDevolvido(removido.item.sku); setRemovido(undefined) }}>Desfazer</button>
    </div>
  )

  if (guardado.itens.length === 0) {
    return (
      <>
        {topo}{avisoRemovido}
        <Vazio principal desenho={carrinhoVazio} titulo="Seu carrinho está vazio" texto="Que tal começar pelos nossos stencils?">
          <Link className="btn btn--grande" to={rota.produtos}>Ver produtos</Link>
        </Vazio>
      </>
    )
  }
  if (recurso.situacao === 'falhou') return <>{topo}<Falhou {...recurso} /></>

  const atualizando = recurso.situacao === 'carregando'
  const remover = (sku: string, nome: string) => {
    const saiu = carrinho.remover(sku)
    setDevolvido('')
    if (saiu) setRemovido({ ...saiu, nome })
  }
  return (
    <>
      {topo}
      <h1 className="titulo-tela">Seu carrinho</h1>
      {avisoRemovido}
      {!resumo && <p className="carregando" role="status">Carregando…</p>}
      {resumo && (
        <>
          {/* Enquanto a conta não volta, comparar com a antiga daria aviso falso. */}
          {!atualizando && <AvisoDeMudancas mudancas={compararComVisto(guardado.itens, resumo.itens)} entendi={() => { carrinho.aceitarMudancas(resumo.itens) }} />}
          <div className="duas">
            <ul className="itens">
              {itens.map(({ calculado, quantidade }) => (
                <ItemDoCarrinho
                  key={calculado.sku} item={calculado} pedida={quantidade} voltou={mesmoSku(calculado.sku, devolvido)}
                  mudar={(nova) => { setRemovido(undefined); carrinho.mudarQuantidade(calculado.sku, nova) }}
                  remover={() => { remover(calculado.sku, calculado.nome || 'produto que saiu da loja') }}
                />
              ))}
            </ul>
            {resumo.quantidade > 0 && <ResumoDaCompra resumo={resumo} atualizando={atualizando} recalcular={recurso.tentarDeNovo} />}
          </div>
        </>
      )}
    </>
  )
}
