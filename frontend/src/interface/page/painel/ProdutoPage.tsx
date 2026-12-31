import { useEffect, useRef, useState } from 'react'
import { Link, useNavigate, useParams, useSearchParams } from 'react-router'
import { produtoVazio } from '../../../domain/cadastro'
import { mensagemDe } from '../../../domain/falha'
import type { DepartamentoDoPainel, ProdutoDoPainel, Situacao } from '../../../domain/painel'
import { useModulo } from '../../configuration/module/app.module'
import { rota } from '../../configuration/routes/rota'
import { usePainel } from '../../util/use-painel'
import { Aviso } from '../../widget/formulario/Aviso'
import { Carregado } from '../../widget/painel/Carregado'
import { FormularioProduto, type Gravacao } from '../../widget/painel/FormularioProduto'
import { Selo } from '../../widget/painel/Selo'

const feito: Record<Situacao, string> = { publicado: 'Pronto! O produto está na loja.', rascunho: 'Pronto! O produto saiu da loja e virou rascunho.', arquivado: 'Pronto! O produto foi arquivado.' }

/** Vale só para o produto que foi salvo: duplicar abre outro. */
interface Recado { produto: string; pronto: string; aviso: string }

export function ProdutoPage() {
  const { id = 'novo' } = useParams()
  const copia = useSearchParams()[0].get('copia') ?? ''
  const { painel, painelService } = useModulo()
  const novo = id === 'novo'
  // Fica aqui, e não no formulário, porque salvar um produto novo troca o endereço da página.
  const [recado, setRecado] = useState<Recado>({ produto: '', pronto: '', aviso: '' })
  const recurso = usePainel(painel.produto, novo ? `copia-${copia}` : id, () => {
    if (!novo) return painelService.obterProduto(id)
    return copia ? painelService.copiarProduto(copia) : Promise.resolve(produtoVazio)
  })
  const departamentos = usePainel(painel.departamentos, 'departamentos', () => painelService.obterDepartamentos())
  return (
    <>
      <Link className="link" to={rota.painel.produtos}>Voltar para os produtos</Link>
      <Carregado recurso={departamentos}>{(lista) => <Carregado recurso={recurso}>{(atual) => <Editar atual={atual} departamentos={lista} recado={recado} setRecado={setRecado} />}</Carregado>}</Carregado>
    </>
  )
}

interface Props { atual: ProdutoDoPainel; departamentos: DepartamentoDoPainel[]; recado: Recado; setRecado: (recado: Recado) => void }

function Editar({ atual, departamentos, recado, setRecado }: Props) {
  const { painel, painelService } = useModulo()
  const navegar = useNavigate()
  const { produto: { id, nome, endereco, situacao, versao, codigo }, pendencias } = atual
  const { pronto, aviso } = id && recado.produto === id ? recado : { pronto: '', aviso: '' }
  const caixa = useRef<HTMLDivElement>(null)
  // A tela é longa, e o botão de salvar fica no fim. A versão muda a cada vez que salva.
  useEffect(() => { if (pronto || aviso) caixa.current?.focus() }, [pronto, aviso, versao])

  const gravar = async ({ dados, situacao: nova, salvou }: Gravacao) => {
    let ultimo = atual
    let [pronto, aviso] = ['', '']
    if (dados) {
      ultimo = await painelService.salvarProduto(dados.produto, dados.quantidades)
      pronto = 'Pronto! O produto foi salvo.'
    }
    if (nova) {
      // O que foi digitado já está salvo: falta só a situação.
      try {
        ultimo = await painelService.mudarSituacao(ultimo.produto.id, ultimo.produto.versao, nova)
        pronto = feito[nova]
      } catch (motivo) { aviso = mensagemDe(motivo) }
    }
    salvou()
    setRecado({ produto: ultimo.produto.id, pronto, aviso })
    painel.produto.receber(ultimo.produto.id, ultimo)
    if (!id) await navegar(rota.painel.produto(ultimo.produto.id), { replace: true })
  }

  return (
    <>
      <title>{`${nome || 'Novo produto'} — Painel eCraft`}</title>
      <h1 className="titulo-tela">{id ? nome : 'Novo produto'}</h1>
      {id && (
        <div className="acoes-painel">
          <Selo situacao={situacao} />
          {situacao === 'publicado' && <Link className="link" to={rota.produto(endereco)}>Ver na loja</Link>}
          <Link className="link" to={rota.painel.copiarProduto(id)}>Duplicar</Link>
        </div>
      )}
      <div ref={caixa} tabIndex={-1} className="recado">
        <p role="status">{pronto}</p>
        <Aviso texto={aviso} />
      </div>
      {id && pendencias.length > 0 && !aviso && <p className="aviso-add aviso-add--atencao">Para publicar, falta: {pendencias.join('; ')}.</p>}
      {/* Depois de salvar, o formulário recomeça do que ficou guardado. */}
      <FormularioProduto key={`${id}-${versao}-${codigo}`} atual={atual} departamentos={departamentos} gravar={gravar} />
    </>
  )
}
