import { useRef, useState } from 'react'
import { Link } from 'react-router'
import type { Adicionado } from '../../../application/state/carrinho.state'
import { emReais } from '../../../domain/dinheiro'
import type { DetalheProduto, OpcaoDoProduto } from '../../../domain/vitrine'
import { useModulo } from '../../configuration/module/app.module'
import { rota } from '../../configuration/routes/rota'
import { Quantidade } from '../carrinho/Quantidade'
import { Icone } from '../icone/Icone'
import { Favoritar } from '../produto/Favoritar'
import { Parcela } from '../produto/Parcela'
import { BarraDeCompra } from './BarraDeCompra'
import { FreteDoProduto } from './FreteDoProduto'

interface Props { produto: DetalheProduto; opcao: OpcaoDoProduto; escolher: (sku: string) => void }

export function Comprar({ produto, opcao, escolher }: Props) {
  const { carrinho } = useModulo()
  const [quantidade, setQuantidade] = useState(1)
  const [adicao, setAdicao] = useState<{ pedidas: number; entraram: Adicionado }>()
  const botao = useRef<HTMLButtonElement>(null)
  const temEstoque = opcao.disponivel > 0
  const adicionar = () => {
    setAdicao({ pedidas: quantidade, entraram: carrinho.adicionar(opcao.sku, quantidade, opcao.disponivel, opcao.precoCentavos) })
    setQuantidade(1)
  }

  return (
    <div className="info-produto">
      <p className="cod">Código {produto.codigo}{produto.marca && (produto.marca === 'eCraft' ? ' · Feito pela eCraft' : ` · ${produto.marca}`)}</p>
      <h1>{produto.nome}</h1>
      <p className="preco">{emReais(opcao.precoCentavos)}</p>
      <Parcela parcelamento={opcao.parcelamento} />
      <p className="pagto">O mesmo preço no Pix, no cartão e no boleto.</p>

      <div className="grupo">
        <p className="titulo">{produto.rotuloOpcao}: <span>{opcao.nome}</span></p>
        <div className="opcoes" role="group" aria-label={`Escolha: ${produto.rotuloOpcao}`}>
          {produto.opcoes.map(({ sku, nome, disponivel }) => (
            <button
              key={sku} className="opcao" type="button" aria-pressed={sku === opcao.sku} disabled={disponivel === 0} aria-label={disponivel === 0 ? `${nome}, indisponível` : undefined}
              onClick={() => { escolher(sku); setQuantidade(1); setAdicao(undefined) }}
            >
              {nome}{disponivel === 0 && <small>Indisponível</small>}
            </button>
          ))}
        </div>
      </div>

      {temEstoque && (
        <div className="grupo">
          <p className="titulo">Quantidade</p>
          <Quantidade rotulo="Quantidade" valor={quantidade} maximo={opcao.disponivel} mudar={(nova) => { setQuantidade(nova); setAdicao(undefined) }} />
          {opcao.ultimas && <p className="estoque">Só {opcao.disponivel} {opcao.disponivel === 1 ? 'unidade' : 'unidades'} em estoque.</p>}
        </div>
      )}

      <button ref={botao} className="btn btn--grande btn--cheio add" type="button" disabled={!temEstoque} onClick={adicionar}>
        {!temEstoque ? 'Sem estoque no momento'
          : adicao && adicao.entraram !== 'cheio' && adicao.entraram > 0 ? '✓ Adicionado ao carrinho'
          : <><Icone nome="carrinho" /> Adicionar ao carrinho</>}
      </button>
      <div role="status">{adicao && <Aviso key={JSON.stringify(adicao)} {...adicao} departamento={produto.departamentos[0]} />}</div>

      <div className="fav-linha"><Favoritar endereco={produto.endereco} titulo={produto.nome} /></div>

      {temEstoque && <FreteDoProduto sku={opcao.sku} quantidade={quantidade} diasParaPostar={produto.diasParaPostar} />}
      {temEstoque && <BarraDeCompra botao={botao} precoCentavos={opcao.precoCentavos} opcao={opcao.nome} adicionar={adicionar} />}
    </div>
  )
}

function Aviso({ pedidas, entraram, departamento }: { pedidas: number; entraram: Adicionado; departamento: string | undefined }) {
  const tudo = entraram === pedidas
  return (
    // A barra do pé da tela também adiciona: o aviso pode estar fora da vista.
    <div className={tudo ? 'aviso-add' : 'aviso-add aviso-add--atencao'} ref={(aviso) => { aviso?.scrollIntoView({ block: 'nearest' }) }}>
      <p>
        {tudo ? <><strong>Pronto!</strong> Está no seu carrinho.</>
          : entraram === 'cheio' ? 'Seu carrinho já tem 50 produtos diferentes. Tire algum para colocar este.'
          : entraram === 0 ? 'Você já colocou no carrinho todas as unidades que temos.'
          : <><strong>Só temos mais {entraram}.</strong> Colocamos {entraram === 1 ? 'essa unidade' : 'essas unidades'} no seu carrinho.</>}
      </p>
      <div>
        <Link className="btn" to={rota.carrinho}>Ver carrinho</Link>
        <Link className="btn btn--sec" to={departamento ? rota.departamento(departamento) : rota.produtos}>Continuar comprando</Link>
      </div>
    </div>
  )
}
