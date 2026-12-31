import { useCallback, useRef, useState } from 'react'
import { abrirCadastro, type Cadastro, conferirCadastro, fecharCadastro } from '../../../domain/cadastro'
import type { DadosDoProduto, DepartamentoDoPainel, ProdutoDoPainel, Situacao } from '../../../domain/painel'
import { useAvisoAoSair } from '../../util/use-aviso-ao-sair'
import { useEnvio } from '../../util/use-envio'
import { useErros } from '../../util/use-erros'
import { Aviso } from '../formulario/Aviso'
import { Campo } from '../formulario/Campo'
import { EscolhaDeDepartamentos } from './EscolhaDeDepartamentos'
import { FotosDoProduto } from './FotosDoProduto'
import { OpcoesDoProduto } from './OpcoesDoProduto'

export interface Gravacao {
  /** Vazio quando nada foi digitado e só a situação muda. */
  dados?: { produto: DadosDoProduto; quantidades: Record<string, number> }
  situacao?: Situacao
  /** Chamado depois de salvar, para sair da tela sem pergunta. */
  salvou: () => void
}

interface Props { atual: ProdutoDoPainel; departamentos: DepartamentoDoPainel[]; gravar: (gravacao: Gravacao) => Promise<void> }

export function FormularioProduto({ atual, departamentos, gravar }: Props) {
  const [cadastro, setCadastro] = useState<Cadastro>(() => abrirCadastro(atual))
  const mudou = useRef(false)
  useAvisoAoSair(useCallback(() => mudou.current, []))
  const { formulario, erros, conferir, limpar } = useErros<string>({})
  const { enviando, aviso, enviar } = useEnvio(conferir)
  const trocar = (parte: Partial<Cadastro> | ((atual: Cadastro) => Cadastro)) => {
    mudou.current = true
    setCadastro((anterior) => (typeof parte === 'function' ? parte(anterior) : { ...anterior, ...parte }))
  }
  const { id, situacao, nome, descricao, caracteristicas, opcoes, rotuloOpcao, fotos } = cadastro
  const salvar = (nova?: Situacao) => {
    const precisaSalvar = !id || mudou.current || !nova
    if (precisaSalvar && !conferir(conferirCadastro(cadastro))) return
    void enviar(() => gravar({ ...(precisaSalvar && { dados: fecharCadastro(cadastro) }), ...(nova && { situacao: nova }), salvou: () => { mudou.current = false } }))
  }
  const escrever = (campo: 'nome' | 'codigo' | 'marca', valor: string) => { limpar(campo); trocar({ [campo]: valor }) }

  return (
    <form ref={formulario} className="cadastro" noValidate aria-label={nome || 'Novo produto'} onSubmit={(evento) => { evento.preventDefault(); salvar() }}>
      <fieldset className="cartao-form">
        <legend>O produto</legend>
        <div className="form">
          <Campo nome="nome" valor={cadastro.nome} erro={erros.nome} mudar={(novo) => { escrever('nome', novo) }} rotulo="Nome" maximo={120} />
          <Campo nome="codigo" valor={cadastro.codigo} erro={erros.codigo} mudar={(novo) => { escrever('codigo', novo) }} rotulo="Código do produto" dica="Exemplo: ST-010" maximo={40} largura="meio" />
          <Campo nome="marca" valor={cadastro.marca} erro={erros.marca} mudar={(novo) => { escrever('marca', novo) }} rotulo="Marca" dica="Exemplo: eCraft" opcional maximo={60} largura="meio" />
          <div className="campo">
            <label htmlFor="descricao">Descrição</label>
            <textarea id="descricao" rows={6} maxLength={10_000} value={descricao} onChange={({ target }) => { trocar({ descricao: target.value }) }} />
          </div>
        </div>
      </fieldset>
      <FotosDoProduto fotos={fotos} mudar={(mudar) => { trocar((anterior) => ({ ...anterior, fotos: mudar(anterior.fotos) })) }} />
      <OpcoesDoProduto opcoes={opcoes} disponiveis={atual.disponiveis} rotuloOpcao={rotuloOpcao} erros={erros} limpar={limpar}
        mudar={(novas) => { trocar({ opcoes: novas }) }} mudarRotulo={(novo) => { limpar('rotuloOpcao'); trocar({ rotuloOpcao: novo }) }} />
      <EscolhaDeDepartamentos cadastro={cadastro} departamentos={departamentos} erro={erros.departamentos} mudar={(novo) => { limpar('departamentos'); trocar(novo) }} />
      <fieldset className="cartao-form">
        <legend>Características</legend>
        <p className="campo-dica">Aparecem numa lista na página do produto. Exemplo: Material, acetato.</p>
        {caracteristicas.map((item, posicao) => {
          const mudar = (parte: Partial<typeof item>) => { trocar({ caracteristicas: caracteristicas.map((outra, indice) => (indice === posicao ? { ...outra, ...parte } : outra)) }) }
          return (
            // A posição é o que identifica: a lista não muda de ordem.
            <div key={posicao} className="caracteristica" role="group" aria-label={`Característica ${posicao + 1}`}>
              <Campo nome={`caracteristica-${posicao}-nome`} rotulo="Nome" maximo={60} valor={item.nome} erro={undefined} mudar={(novo) => { mudar({ nome: novo }) }} />
              <Campo nome={`caracteristica-${posicao}-valor`} rotulo="Valor" maximo={255} valor={item.valor} erro={undefined} mudar={(novo) => { mudar({ valor: novo }) }} />
              <button className="link" type="button" onClick={() => { trocar({ caracteristicas: caracteristicas.filter((_, indice) => indice !== posicao) }) }}>Tirar <span className="so-leitor">a característica {posicao + 1}</span></button>
            </div>
          )
        })}
        <button className="btn btn--sec" type="button" onClick={() => { trocar({ caracteristicas: [...caracteristicas, { nome: '', valor: '' }] }) }}>Acrescentar uma característica</button>
      </fieldset>
      <Aviso texto={aviso || (Object.values(erros).some(Boolean) ? 'Confira os campos marcados acima.' : '')} />
      <div className="acoes-painel acoes-painel--fim">
        <button className="btn btn--grande" type="submit" disabled={enviando}>{situacao === 'publicado' ? 'Salvar na loja' : 'Salvar'}</button>
        {situacao !== 'publicado' && <button className="btn btn--sec btn--grande" type="button" disabled={enviando} onClick={() => { salvar('publicado') }}>Salvar e publicar</button>}
        {id && situacao !== 'rascunho' && <button className="link" type="button" disabled={enviando} onClick={() => { salvar('rascunho') }}>{situacao === 'publicado' ? 'Tirar da loja' : 'Voltar para rascunho'}</button>}
        {id && situacao !== 'arquivado' && <button className="link" type="button" disabled={enviando} onClick={() => { salvar('arquivado') }}>Arquivar</button>}
      </div>
    </form>
  )
}
