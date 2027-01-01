import { Link, useParams } from 'react-router'
import type { TextoDoPainel, Textos } from '../../../domain/conteudo-do-painel'
import { useModulo } from '../../configuration/module/app.module'
import { rota } from '../../configuration/routes/rota'
import { useFormularioDoPainel } from '../../util/use-formulario-do-painel'
import { usePainel } from '../../util/use-painel'
import { TextoDaLoja } from '../../widget/ajuda/TextoDaLoja'
import { Vazio } from '../../widget/estado/Vazio'
import { ErroDoGrupo } from '../../widget/formulario/ErroDoGrupo'
import { Carregado } from '../../widget/painel/Carregado'
import { Salvar } from '../../widget/painel/Salvar'

export function TextoPage() {
  const { id } = useParams()
  const { painel, painelService } = useModulo()
  const recurso = usePainel(painel.textos, 'textos', () => painelService.obterTextos())
  return (
    <>
      <Link className="link" to={rota.painel.textos}>Voltar para os textos</Link>
      <Carregado recurso={recurso}>{({ partes, valores }) => {
        const parte = partes.find((outra) => outra.id === id)
        if (!parte) return <Vazio principal titulo="Não achamos este texto" texto="Escolha um texto da lista."><title>Texto — Painel eCraft</title></Vazio>
        return <Editar key={JSON.stringify(parte)} parte={parte} valores={valores} />
      }}</Carregado>
    </>
  )
}

function Editar({ parte: { id, titulo, corpo, provisorio }, valores }: { parte: TextoDoPainel; valores: Textos['valores'] }) {
  const { painelService } = useModulo()
  const { dados, trocar, gravar, formulario, erros, conferir, ...envio } = useFormularioDoPainel({ corpo })
  const preenchido = valores.reduce((texto, valor) => texto.replaceAll(`{${valor.nome}}`, valor.texto), dados.corpo)
  return (
    <>
      <title>{`${titulo} — Painel eCraft`}</title>
      <h1 className="titulo-tela">{titulo}</h1>
      {provisorio && !envio.salvo && <p className="aviso-painel">Este texto é um rascunho nosso, e a loja avisa isso à cliente. Leia, corrija o que for preciso e salve para tirar o aviso.</p>}
      <form ref={formulario} className="cadastro" noValidate onSubmit={(evento) => {
        evento.preventDefault()
        if (conferir(dados.corpo.trim() ? {} : { corpo: 'Escreva o texto.' })) gravar(() => painelService.salvarTexto(id, dados.corpo))
      }}>
        <div className="texto-e-previa">
          <div className="cartao-form campo">
            <label htmlFor="corpo">Texto</label>
            <textarea id="corpo" rows={16} maxLength={12_000} value={dados.corpo} aria-invalid={erros.corpo ? true : undefined} aria-describedby="corpo-erro" onChange={({ target }) => { trocar({ corpo: target.value }, 'corpo') }} />
            <ErroDoGrupo id="corpo-erro" texto={erros.corpo} />
          </div>
          <section className="cartao-form texto-da-loja" aria-labelledby="titulo-previa">
            <h2 id="titulo-previa">Como fica na loja</h2>
            <TextoDaLoja corpo={preenchido} />
          </section>
        </div>
        <details className="cartao-form">
          <summary>Como fazer listas, títulos e valores automáticos</summary>
          <ul>
            <li>Deixe uma linha vazia para começar outro parágrafo.</li>
            <li>Para um título, comece a linha com <code>## </code></li>
            <li>Para uma lista, comece cada linha com <code>- </code></li>
            <li>Para um passo a passo, comece cada linha com <code>1. </code>, <code>2. </code>…</li>
            <li>Para uma pergunta, comece com <code>? </code> e escreva a resposta na linha de baixo.</li>
          </ul>
          <p>Escreva o nome entre chaves, e a loja põe o valor de hoje:</p>
          <dl className="dados-painel">{valores.map(({ nome, texto }) => <div key={nome}><dt><code>{`{${nome}}`}</code></dt><dd>{texto}</dd></div>)}</dl>
        </details>
        <Salvar {...envio} />
      </form>
    </>
  )
}
