import { useId, useRef, useState } from 'react'
import { Link } from 'react-router'
import { Falha } from '../../../domain/falha'
import { contarAcao, enderecoDoModelo, type Importacao } from '../../../domain/importacao'
import { useModulo } from '../../configuration/module/app.module'
import { rota } from '../../configuration/routes/rota'
import { baixarTexto } from '../../util/baixar-texto'
import { useEnvio } from '../../util/use-envio'
import { Aviso } from '../../widget/formulario/Aviso'
import { LinhasDaImportacao } from '../../widget/painel/LinhasDaImportacao'

interface Previa { arquivo: File; criarDepartamentos: boolean; importacao: Importacao }

export function ImportarPage() {
  const { painelService } = useModulo()
  const id = useId()
  const titulo = useRef<HTMLHeadingElement>(null)
  const [previa, setPrevia] = useState<Previa>()
  const [feita, setFeita] = useState<Importacao>()
  const { enviando, aviso, enviar } = useEnvio()

  const conferir = async (arquivo: File, criarDepartamentos: boolean) => {
    setPrevia({ arquivo, criarDepartamentos, importacao: await painelService.preverImportacao(arquivo, criarDepartamentos) })
  }
  const escolher = (arquivo: File) => {
    setFeita(undefined)
    setPrevia(undefined)
    void enviar(async () => { await conferir(arquivo, false) })
  }
  const gravar = ({ arquivo, criarDepartamentos, importacao }: Previa) => enviar(async () => {
    try {
      setFeita(await painelService.importar(arquivo, criarDepartamentos, importacao.assinatura))
      setPrevia(undefined)
      titulo.current?.focus()
    } catch (falha) {
      if (falha instanceof Falha && falha.codigo === 'PREVIA_ANTIGA') await conferir(arquivo, criarDepartamentos)
      throw falha
    }
  })

  return (
    <>
      <title>Importar produtos — Painel eCraft</title>
      <Link className="link" to={rota.painel.produtos}>Voltar para os produtos</Link>
      <h1 className="titulo-tela" ref={titulo} tabIndex={-1}>Importar produtos</h1>
      <section className="cartao-form parte estreito" aria-labelledby={`${id}-planilha`}>
        <h2 id={`${id}-planilha`}>Escolher a planilha</h2>
        <p>Use uma linha para cada opção do produto. Se o código já existe na loja, o produto é atualizado, e o que ficar vazio não muda.</p>
        <p><a className="link" href={enderecoDoModelo} download>Baixar o modelo de planilha</a></p>
        <div className="enviar-fotos">
          <input id={id} className="so-leitor" type="file" accept=".csv,.txt,text/csv" disabled={enviando} onChange={({ target }) => {
            const [arquivo] = target.files ?? []
            // Permite corrigir e escolher o mesmo arquivo outra vez.
            target.value = ''
            if (arquivo) escolher(arquivo)
          }} />
          <label className="btn btn--sec" htmlFor={id}>Escolher planilha (CSV)</label>
        </div>
        <p role="status">{enviando ? 'Trabalhando na planilha… Pode levar um minuto.' : previa ? `Prévia de ${previa.arquivo.name}. Nada foi gravado ainda.` : ''}</p>
        <Aviso texto={aviso} />
      </section>
      {previa && <Conferencia previa={previa} enviando={enviando} gravar={() => { void gravar(previa) }}
        mudarDepartamentos={(criar) => { void enviar(async () => { await conferir(previa.arquivo, criar) }) }} />}
      {feita && <Resultado importacao={feita} />}
    </>
  )
}

function Conferencia({ previa: { criarDepartamentos, importacao }, enviando, gravar, mudarDepartamentos }: {
  previa: Previa; enviando: boolean; gravar: () => void; mudarDepartamentos: (criar: boolean) => void
}) {
  const { linhas, departamentosNovos, ignoradas, recusadas } = importacao
  const validas = linhas.length - contarAcao(linhas, 'rejeitar')
  return (
    <section className="parte" aria-labelledby="titulo-previa">
      <h2 className="titulo-parte" id="titulo-previa">Confira antes de gravar</h2>
      {ignoradas.length > 0 && <p>Estas colunas não são usadas pela loja: {ignoradas.join(', ')}.</p>}
      {(departamentosNovos.length > 0 || criarDepartamentos) && (
        <div className="cartao-form parte estreito">
          <h3>Departamentos que não existem na loja</h3>
          <ul>{departamentosNovos.map((nome) => <li key={nome}>{nome}</li>)}</ul>
          <p>Se algum nome está errado, corrija na planilha. Os novos aparecem no menu da loja, e a foto deles é escolhida depois, em Departamentos.</p>
          <label className="marcar"><input type="checkbox" checked={criarDepartamentos} disabled={enviando} onChange={({ target }) => { mudarDepartamentos(target.checked) }} />Criar estes departamentos</label>
        </div>
      )}
      <LinhasDaImportacao linhas={linhas} nomes={{ criar: 'Criar', atualizar: 'Atualizar', rejeitar: 'Corrigir' }} />
      <div className="acoes-painel acoes-painel--fim">
        {validas > 0 && <button className="btn btn--grande" type="button" disabled={enviando} onClick={gravar}>{validas === 1 ? 'Gravar 1 linha' : `Gravar ${validas} linhas`}</button>}
        <BaixarRecusadas conteudo={recusadas} />
      </div>
      {validas === 0 && <p>Nenhuma linha pode ser gravada. Corrija a planilha e escolha o arquivo de novo.</p>}
    </section>
  )
}

function Resultado({ importacao: { linhas, recusadas } }: { importacao: Importacao }) {
  return (
    <section className="parte recado" aria-labelledby="titulo-resultado">
      <h2 className="titulo-parte" id="titulo-resultado">Resultado</h2>
      <p role="status">{recusadas ? 'As linhas certas foram gravadas. As outras precisam de correção.' : 'Pronto! Tudo foi gravado.'}</p>
      <p>Os produtos novos ficam como rascunho até terem foto.</p>
      <div className="acoes-painel">
        <Link className="btn btn--grande" to={rota.painel.fotos}>Enviar as fotos</Link>
        <BaixarRecusadas conteudo={recusadas} />
      </div>
      <LinhasDaImportacao linhas={linhas} nomes={{ criar: 'Criadas', atualizar: 'Atualizadas', rejeitar: 'Para corrigir' }} />
    </section>
  )
}

function BaixarRecusadas({ conteudo }: { conteudo: string }) {
  if (!conteudo) return null
  return <button className="link" type="button" onClick={() => { baixarTexto('linhas-para-corrigir.csv', conteudo) }}>Baixar as linhas para corrigir</button>
}
