import { useId, useState } from 'react'
import { Link } from 'react-router'
import { descreverFiltros, faixasDePreco, type FaixaDePreco, type Filtros, type Listagem, type Opcao, type Ordem, ordens } from '../../../domain/listagem'
import type { Subdepartamento } from '../../../domain/vitrine'
import { useTelaLarga } from '../../util/use-tela-larga'

interface Props {
  filtros: Filtros
  opcoes: Listagem['opcoes']
  subs: Subdepartamento[]
  sub: string
  enderecoDoTipo: (sub: string) => string
  mudar: (mudanca: Partial<Filtros>) => void
}

/** No computador é uma coluna. No celular, um botão que abre os filtros e fecha depois da escolha. */
export function Filtrar({ filtros, opcoes, subs, sub, enderecoDoTipo, mudar }: Props) {
  const larga = useTelaLarga()
  const [aberto, setAberto] = useState(false)
  const idOrdem = useId()
  const idTipo = useId()
  const escolher = (mudanca: Partial<Filtros>) => { mudar(mudanca); setAberto(false) }
  const quantos = (id: string) => opcoes.tipos.find(({ valor }) => valor === id)?.quantidade ?? 0
  const tipos = subs.filter(({ id }) => id === sub || quantos(id) > 0)
  const nomeDoSub = subs.find(({ id }) => id === sub)?.nome

  return (
    <details className="lateral" open={larga || aberto} onToggle={(evento) => { if (!larga) setAberto(evento.currentTarget.open) }}>
      <summary><span>Filtrar e ordenar</span><b>{descreverFiltros(filtros, nomeDoSub)}</b></summary>
      <div className="filtros">
        <div className="ordem">
          <label htmlFor={idOrdem}>Ordenar por</label>
          <select id={idOrdem} value={filtros.ordem} onChange={(evento) => { escolher({ ordem: evento.target.value as Ordem }) }}>
            {Object.entries(ordens).map(([valor, nome]) => <option key={valor} value={valor}>{nome}</option>)}
          </select>
        </div>
        {tipos.length > 0 && (
          <nav aria-labelledby={idTipo}>
            <h2 id={idTipo}>Tipo</h2>
            <ul>
              {[{ id: '', nome: 'Todos' }, ...tipos].map(({ id, nome }) => (
                <li key={id}>
                  <Link to={enderecoDoTipo(id)} replace preventScrollReset aria-current={id === sub ? 'page' : undefined} onClick={() => { setAberto(false) }}>
                    <span>{nome}</span>{id && <Quantidade valor={quantos(id)} />}
                  </Link>
                </li>
              ))}
            </ul>
          </nav>
        )}
        <Grupo
          titulo="Preço" escolhida={filtros.preco} escolher={(preco) => { escolher({ preco: preco as FaixaDePreco | '' }) }}
          opcoes={Object.entries(faixasDePreco).map(([valor, nome]) => ({ valor, nome }))}
        />
        <Grupo titulo="Cor" escolhida={filtros.cor} opcoes={opcoes.cores} escolher={(cor) => { escolher({ cor }) }} />
        <Grupo titulo="Tamanho" escolhida={filtros.tamanho} opcoes={opcoes.tamanhos} escolher={(tamanho) => { escolher({ tamanho }) }} />
        <Grupo titulo="Marca" escolhida={filtros.marca} opcoes={opcoes.marcas} escolher={(marca) => { escolher({ marca }) }} />
      </div>
    </details>
  )
}

function Grupo({ titulo, opcoes, escolhida, escolher }: { titulo: string; opcoes: (Pick<Opcao, 'valor'> & { nome?: string; quantidade?: number })[]; escolhida: string; escolher: (valor: string) => void }) {
  const id = useId()
  // Com uma opção só não há o que escolher, a não ser desfazer a escolha.
  if (opcoes.length < 2 && !escolhida) return null
  const igual = (valor: string) => valor.toLowerCase() === escolhida.toLowerCase()
  return (
    <div role="group" aria-labelledby={id}>
      <h2 id={id}>{titulo}</h2>
      <ul>
        {[{ valor: '', nome: 'Todos' }, ...opcoes].map((opcao) => (
          <li key={opcao.valor}>
            <button type="button" aria-pressed={igual(opcao.valor)} onClick={() => { escolher(opcao.valor) }}>
              <span>{opcao.nome ?? opcao.valor}</span>{'quantidade' in opcao && opcao.quantidade !== undefined && <Quantidade valor={opcao.quantidade} />}
            </button>
          </li>
        ))}
      </ul>
    </div>
  )
}

function Quantidade({ valor }: { valor: number }) {
  return <small>{valor}<span className="so-leitor"> {valor === 1 ? 'produto' : 'produtos'}</span></small>
}
