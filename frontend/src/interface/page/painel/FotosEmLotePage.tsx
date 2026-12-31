import { useCallback, useId, useState } from 'react'
import { Link } from 'react-router'
import { mensagemDe } from '../../../domain/falha'
import { fotosPorProduto } from '../../../domain/importacao'
import type { ProdutoDoPainel } from '../../../domain/painel'
import { useModulo } from '../../configuration/module/app.module'
import { rota } from '../../configuration/routes/rota'
import { useAvisoAoSair } from '../../util/use-aviso-ao-sair'
import { Aviso } from '../../widget/formulario/Aviso'
import { Selo } from '../../widget/painel/Selo'

const prontoParaPublicar = ({ produto, pendencias }: ProdutoDoPainel) => produto.situacao === 'rascunho' && pendencias.length === 0

export function FotosEmLotePage() {
  const { painelService } = useModulo()
  const id = useId()
  const [andamento, setAndamento] = useState('')
  const [aviso, setAviso] = useState('')
  const [recusadas, setRecusadas] = useState<string[]>([])
  const [produtos, setProdutos] = useState<ProdutoDoPainel[]>([])
  const trabalhando = andamento.endsWith('…')
  useAvisoAoSair(useCallback(() => trabalhando, [trabalhando]))

  const trocar = (novo: ProdutoDoPainel) => {
    setProdutos((atuais) => (atuais.some(({ produto }) => produto.id === novo.produto.id) ? atuais.map((atual) => (atual.produto.id === novo.produto.id ? novo : atual)) : [...atuais, novo]))
  }
  const recusar = (texto: string) => { setRecusadas((atuais) => [...atuais, texto]) }

  const enviar = async (arquivos: File[]) => {
    setAviso('')
    setRecusadas([])
    setAndamento('Procurando os produtos…')
    try {
      const donos = await painelService.acharDonosDasFotos(arquivos.map(({ name }) => name))
      for (const { nome, produto } of donos) if (!produto) recusar(`${nome}: nenhum produto tem este código.`)
      const porNome = new Map(arquivos.map((arquivo) => [arquivo.name, arquivo]))
      const total = donos.filter(({ produto }) => produto).length
      let enviadas = 0
      let certas = 0
      for (const { id: produto, nome, fotos } of fotosPorProduto(donos)) {
        const prontas: string[] = []
        for (const foto of fotos) {
          setAndamento(`Enviando a foto ${++enviadas} de ${total}…`)
          const arquivo = porNome.get(foto)
          if (!arquivo) continue
          try { prontas.push((await painelService.enviarFoto(arquivo)).arquivo) } catch (motivo) { recusar(`${foto}: ${mensagemDe(motivo)}`) }
        }
        if (!prontas.length) continue
        try {
          trocar(await painelService.juntarFotos(produto, prontas))
          certas += prontas.length
        } catch (motivo) { recusar(`${nome}: ${mensagemDe(motivo)}`) }
      }
      setAndamento(certas === 1 ? '1 foto enviada.' : `${certas} fotos enviadas.`)
    } catch (motivo) {
      setAndamento('')
      setAviso(mensagemDe(motivo))
    }
  }

  const prontos = produtos.filter(prontoParaPublicar)
  const publicar = async () => {
    setRecusadas([])
    let publicados = 0
    for (const { produto: { id: produto, versao, nome } } of prontos) {
      setAndamento(`Publicando ${nome}…`)
      try {
        trocar(await painelService.mudarSituacao(produto, versao, 'publicado'))
        publicados++
      } catch (motivo) { recusar(`${nome}: ${mensagemDe(motivo)}`) }
    }
    setAndamento(publicados === 1 ? '1 produto está na loja.' : `${publicados} produtos estão na loja.`)
  }

  return (
    <>
      <title>Enviar fotos — Painel eCraft</title>
      <Link className="link" to={rota.painel.produtos}>Voltar para os produtos</Link>
      <h1 className="titulo-tela">Enviar fotos pelo código</h1>
      <section className="cartao-form parte estreito" aria-labelledby={`${id}-titulo`}>
        <h2 id={`${id}-titulo`}>Escolher as fotos</h2>
        <p>Dê a cada foto o nome do código do produto, como <strong>ST-001.jpg</strong>. Se houver mais de uma, numere: <strong>ST-001_2.jpg</strong>, <strong>ST-001_3.jpg</strong>.</p>
        <div className="enviar-fotos">
          <input id={id} className="so-leitor" type="file" accept="image/*" multiple disabled={trabalhando} onChange={({ target }) => {
            const arquivos = [...target.files ?? []]
            target.value = ''
            if (arquivos.length) void enviar(arquivos)
          }} />
          <label className="btn btn--sec" htmlFor={id}>Escolher fotos</label>
        </div>
        <p role="status">{andamento}</p>
        <Aviso texto={aviso} />
        {recusadas.length > 0 && <div role="alert"><p className="ruim">Para resolver:</p><ul>{recusadas.map((texto) => <li key={texto}>{texto}</li>)}</ul></div>}
      </section>
      {produtos.length > 0 && (
        <section className="parte" aria-labelledby={`${id}-produtos`}>
          <div className="titulo-e-acao">
            <h2 className="titulo-parte" id={`${id}-produtos`}>Produtos com fotos novas</h2>
            {prontos.length > 0 && <button className="btn btn--grande" type="button" disabled={trabalhando} onClick={() => { void publicar() }}>{prontos.length === 1 ? 'Publicar 1 produto' : `Publicar ${prontos.length} produtos`}</button>}
          </div>
          <div className="tabela-caixa"><table className="tabela">
            <thead><tr><th scope="col">Produto</th><th scope="col">Código</th><th scope="col" className="numero">Fotos</th><th scope="col">Situação</th></tr></thead>
            <tbody>{produtos.map(({ produto: { id: produto, nome, codigo, fotos, situacao }, pendencias }) => (
              <tr key={produto}>
                <th scope="row"><Link className="link" to={rota.painel.produto(produto)}>{nome}</Link></th>
                <td data-rotulo="Código">{codigo}</td>
                <td data-rotulo="Fotos" className="numero">{fotos.length}</td>
                <td data-rotulo="Situação"><span><Selo situacao={situacao} />{pendencias.length > 0 && <span className="menor">Falta: {pendencias.join('; ')}</span>}</span></td>
              </tr>
            ))}</tbody>
          </table></div>
        </section>
      )}
    </>
  )
}
