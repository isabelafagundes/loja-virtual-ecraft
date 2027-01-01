import { useState } from 'react'
import { MAXIMO_NA_VITRINE, type ProdutoEscolhido, type Vitrines } from '../../../domain/conteudo-do-painel'
import { moverItem } from '../../../domain/cadastro'
import { mensagemDe } from '../../../domain/falha'
import type { ProdutoNaLista } from '../../../domain/painel'
import { useModulo } from '../../configuration/module/app.module'
import { useFormularioDoPainel } from '../../util/use-formulario-do-painel'
import { Aviso } from '../formulario/Aviso'
import { Salvar } from './Salvar'

export function VitrinesDaHome({ vitrines }: { vitrines: Vitrines }) {
  const { painelService } = useModulo()
  const { dados, trocar, gravar, ...formulario } = useFormularioDoPainel(vitrines)
  const ids = (escolhidos: ProdutoEscolhido[]) => escolhidos.map(({ id }) => id)
  return (
    <section aria-labelledby="titulo-vitrines">
      <h2 id="titulo-vitrines">Produtos em destaque</h2>
      <p>A loja escolhe sozinha. Se quiser, escolha até {MAXIMO_NA_VITRINE} produtos para cada lugar, e eles aparecem primeiro.</p>
      {/* As buscas de produto têm o próprio formulário, então ficam fora deste. */}
      <div className="cadastro">
        <Escolha titulo="Novidades" escolhidos={dados.novidades} mudar={(novidades) => { trocar({ novidades }) }} />
        <Escolha titulo="Mais vendidos" escolhidos={dados.maisVendidos} mudar={(maisVendidos) => { trocar({ maisVendidos }) }} />
        <form onSubmit={(evento) => { evento.preventDefault(); gravar(() => painelService.salvarVitrines(ids(dados.novidades), ids(dados.maisVendidos), dados.comoComprar)) }}>
          <label className="marcar"><input type="checkbox" checked={dados.comoComprar} onChange={({ target }) => { trocar({ comoComprar: target.checked }) }} />Mostrar o quadro “Comprar é simples”</label>
          <Salvar {...formulario} />
        </form>
      </div>
    </section>
  )
}

function Escolha({ titulo, escolhidos, mudar }: { titulo: string; escolhidos: ProdutoEscolhido[]; mudar: (escolhidos: ProdutoEscolhido[]) => void }) {
  const { painelService } = useModulo()
  const [texto, setTexto] = useState('')
  const [achados, setAchados] = useState<ProdutoNaLista[] | null>(null)
  const [aviso, setAviso] = useState('')
  const campo = `buscar-${titulo.toLowerCase().replace(' ', '-')}`
  const procurar = async () => {
    setAviso('')
    try { setAchados((await painelService.obterProdutos(texto, 'publicado')).filter(({ id }) => !escolhidos.some((escolhido) => escolhido.id === id)).slice(0, 8)) } catch (motivo) { setAviso(mensagemDe(motivo)) }
  }
  return (
    <fieldset className="cartao-form">
      <legend>{titulo}</legend>
      {escolhidos.length === 0 && <p>Nenhum produto escolhido: a loja escolhe todos.</p>}
      <ol className="escolhidos-painel">
        {escolhidos.map(({ id, nome, naLoja }, posicao) => (
          <li key={id}>
            <span>{nome}{!naLoja && <em className="ruim menor">Fora da loja: a cliente não vê.</em>}</span>
            <span className="acoes-painel">
              {posicao > 0 && <button className="link" type="button" onClick={() => { mudar(moverItem(escolhidos, posicao, posicao - 1)) }}>Subir <span className="so-leitor">{nome}</span></button>}
              <button className="link" type="button" onClick={() => { mudar(escolhidos.filter((outro) => outro.id !== id)) }}>Tirar <span className="so-leitor">{nome}</span></button>
            </span>
          </li>
        ))}
      </ol>
      {escolhidos.length < MAXIMO_NA_VITRINE && (
        <form className="busca-painel" role="search" aria-label={`Procurar produto para ${titulo}`} onSubmit={(evento) => { evento.preventDefault(); void procurar() }}>
          <div className="campo"><label htmlFor={campo}>Nome ou código do produto</label><input id={campo} type="search" value={texto} onChange={({ target }) => { setTexto(target.value) }} /></div>
          <button className="btn btn--sec" type="submit">Procurar</button>
        </form>
      )}
      <Aviso texto={aviso} />
      <div role="status">{achados?.length === 0 && <p>Nenhum produto da loja com esse nome.</p>}</div>
      {achados && achados.length > 0 && (
        <ul className="escolhidos-painel" aria-label={`Produtos encontrados para ${titulo}`}>
          {achados.map(({ id, nome }) => (
            <li key={id}><span>{nome}</span><button className="link" type="button" onClick={() => { mudar([...escolhidos, { id, nome, naLoja: true }]); setAchados(null); setTexto('') }}>Escolher <span className="so-leitor">{nome}</span></button></li>
          ))}
        </ul>
      )}
    </fieldset>
  )
}
