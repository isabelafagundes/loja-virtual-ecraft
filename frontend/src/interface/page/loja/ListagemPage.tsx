import { useParams, useSearchParams } from 'react-router'
import { type Contexto, escreverFiltros, type Filtros, lerFiltros, semFiltros, temFiltro } from '../../../domain/listagem'
import type { Departamento } from '../../../domain/vitrine'
import { useModulo } from '../../configuration/module/app.module'
import { rota } from '../../configuration/routes/rota'
import { useMoldura } from '../../util/use-moldura'
import { useRecurso } from '../../util/use-recurso'
import { Falhou } from '../../widget/estado/Falhou'
import { Vazio } from '../../widget/estado/Vazio'
import { Filtrar } from '../../widget/listagem/Filtrar'
import { NadaEncontrado } from '../../widget/listagem/NadaEncontrado'
import { CartaoProduto } from '../../widget/produto/CartaoProduto'
import { type Migalha, Migalhas } from '../../widget/produto/Migalhas'

/** Departamento, subdepartamento, Saldão, novidades, busca e todos os produtos. */
export function ListagemPage({ secao }: { secao?: 'saldao' | 'novidades' }) {
  const { departamento, sub } = useParams()
  const [parametros, setParametros] = useSearchParams()
  const busca = parametros.get('q')?.trim()
  const contexto: Contexto = { ...(departamento && { departamento }), ...(sub && { sub }), ...(secao && { secao }), ...(busca && { busca }) }
  // Busca vazia mostraria a loja inteira como se fosse resultado.
  if (busca === '') return <div className="tela-vazia"><title>Busca — eCraft</title><NadaEncontrado busca="" /></div>

  const mudar = (mudanca: Partial<Filtros>) => {
    setParametros((atuais) => {
      const novos = escreverFiltros({ ...lerFiltros(atuais), paginas: 1, ...mudanca })
      if (busca) novos.set('q', busca)
      return novos
    }, { replace: true, preventScrollReset: true })
  }
  return <Produtos contexto={contexto} filtros={lerFiltros(parametros)} mudar={mudar} />
}

function Produtos({ contexto, filtros, mudar }: { contexto: Contexto; filtros: Filtros; mudar: (mudanca: Partial<Filtros>) => void }) {
  const { listagem, vitrineService } = useModulo()
  const departamento = useMoldura()?.departamentos.find(({ id }) => id === contexto.departamento)
  const { sub = '', busca = '' } = contexto
  const recurso = useRecurso(listagem, JSON.stringify([contexto, filtros]), () => vitrineService.listar(contexto, filtros), JSON.stringify({ ...contexto, sub: '' }))
  const { titulo, frase, caminho } = descrever(contexto, departamento)

  if (recurso.situacao === 'falhou') return <div className="tela-vazia"><Falhou {...recurso} /></div>
  const dado = recurso.situacao === 'pronto' ? recurso.dado : recurso.anterior
  const carregando = recurso.situacao === 'carregando'
  if (dado?.total === 0 && busca && !temFiltro(filtros) && !carregando) {
    return <div className="tela-vazia"><title>{`${titulo} — eCraft`}</title><NadaEncontrado busca={busca} /></div>
  }

  const enderecoDoTipo = (tipo: string) => {
    const consulta = escreverFiltros({ ...filtros, paginas: 1 }).toString()
    return rota.departamento(contexto.departamento ?? '', tipo) + (consulta && `?${consulta}`)
  }
  return (
    <>
      <title>{`${titulo} — eCraft`}</title>
      <Migalhas caminho={caminho} />
      <div className="lista-corpo">
        <Filtrar
          filtros={filtros} opcoes={dado?.opcoes ?? { tipos: [], marcas: [], cores: [], tamanhos: [] }} subs={departamento?.subdepartamentos ?? []}
          sub={sub} enderecoDoTipo={enderecoDoTipo} mudar={mudar}
        />
        <div>
          <header className="lista-topo"><h1>{titulo}</h1>{frase && <p>{frase}</p>}</header>
          <p className="lista-n" role="status">{carregando ? 'Carregando…' : dado && `${dado.total} ${dado.total === 1 ? 'produto' : 'produtos'}`}</p>
          <div className={carregando ? 'lista-carregando' : undefined} aria-busy={carregando}>
            {dado && dado.total > 0 && <div className="produtos-grade">{dado.produtos.map((produto) => <CartaoProduto key={produto.endereco} produto={produto} />)}</div>}
            {dado?.total === 0 && (temFiltro(filtros)
              ? (
                <Vazio titulo="Nenhum produto com esses filtros" texto="Tente tirar algum filtro para ver mais.">
                  <button className="btn" type="button" onClick={() => { mudar({ ...semFiltros, ordem: filtros.ordem }) }}>Limpar filtros</button>
                </Vazio>
              )
              : <Vazio titulo="Ainda não há produtos aqui" texto="Estamos preparando novidades. Enquanto isso, veja os outros departamentos." />)}
          </div>
          {dado?.temMais && (
            <button className="btn btn--sec btn--grande ver-mais" type="button" disabled={carregando} onClick={() => { mudar({ paginas: filtros.paginas + 1 }) }}>
              Ver mais produtos
            </button>
          )}
        </div>
      </div>
    </>
  )
}

function descrever({ departamento, sub, secao, busca }: Contexto, achado?: Departamento): { titulo: string; frase: string; caminho: Migalha[] } {
  const simples = (titulo: string, frase: string) => ({ titulo, frase, caminho: [{ nome: titulo }] })
  if (secao === 'saldao') return simples('Saldão', 'Últimas peças, sempre com preço baixo.')
  if (secao === 'novidades') return simples('Novidades', 'Chegaram há pouco na loja.')
  if (busca) return simples(`Resultados para “${busca}”`, '')
  if (!departamento) return simples('Todos os produtos', 'Stencils feitos por nós e tudo para o seu artesanato.')
  const nome = achado?.nome ?? 'Produtos'
  if (!sub) return simples(nome, achado?.frase ?? '')
  const nomeDoSub = achado?.subdepartamentos.find(({ id }) => id === sub)?.nome ?? nome
  return { titulo: nomeDoSub, frase: `Em ${nome}`, caminho: [{ nome, destino: rota.departamento(departamento) }, { nome: nomeDoSub }] }
}
