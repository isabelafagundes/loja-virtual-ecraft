import { useCallback, useRef, useState } from 'react'
import { Link, useNavigate, useParams } from 'react-router'
import type { DepartamentoDoPainel } from '../../../domain/painel'
import { enderecoDaFotoPequena } from '../../../domain/vitrine'
import { useModulo } from '../../configuration/module/app.module'
import { rota } from '../../configuration/routes/rota'
import { useAvisoAoSair } from '../../util/use-aviso-ao-sair'
import { useEnvio } from '../../util/use-envio'
import { useErros } from '../../util/use-erros'
import { usePainel } from '../../util/use-painel'
import { Vazio } from '../../widget/estado/Vazio'
import { Aviso } from '../../widget/formulario/Aviso'
import { Campo } from '../../widget/formulario/Campo'
import { Icone } from '../../widget/icone/Icone'
import { Carregado } from '../../widget/painel/Carregado'
import { EnviarFotos } from '../../widget/painel/EnviarFotos'

export function DepartamentoPage() {
  const { id = 'novo' } = useParams()
  const { painel, painelService } = useModulo()
  const recurso = usePainel(painel.departamentos, 'departamentos', () => painelService.obterDepartamentos())
  return (
    <>
      <Link className="link" to={rota.painel.departamentos}>Voltar para os departamentos</Link>
      <Carregado recurso={recurso}>{(todos) => {
        const ultimo = Math.max(0, ...todos.map(({ ordem }) => ordem))
        const atual = id === 'novo' ? { id: '', nome: '', frase: '', foto: '', ordem: ultimo + 1, subdepartamentos: [] } : todos.find((item) => item.id === id)
        if (!atual) return <Vazio principal titulo="Não achamos este departamento" texto="Ele pode ter sido excluído."><title>Departamento — Painel eCraft</title></Vazio>
        return <Editar key={JSON.stringify(atual)} atual={atual} />
      }}</Carregado>
    </>
  )
}

function Editar({ atual }: { atual: DepartamentoDoPainel }) {
  const { painelService } = useModulo()
  const navegar = useNavigate()
  const [dados, setDados] = useState(atual)
  const [ordem, setOrdem] = useState(String(atual.ordem))
  const [excluindo, setExcluindo] = useState(false)
  const mudou = useRef(false)
  useAvisoAoSair(useCallback(() => mudou.current, []))
  const { formulario, erros, conferir, limpar } = useErros<string>({})
  const { enviando, aviso, enviar } = useEnvio(conferir)
  const trocar = (parte: Partial<DepartamentoDoPainel>) => { mudou.current = true; setDados((anterior) => ({ ...anterior, ...parte })) }
  const { nome, frase, foto, subdepartamentos } = dados
  const terminar = async (gravar: Promise<void>) => {
    await gravar
    mudou.current = false
    await navegar(rota.painel.departamentos)
  }
  return (
    <>
      <title>{`${atual.nome || 'Novo departamento'} — Painel eCraft`}</title>
      <h1 className="titulo-tela">{atual.nome || 'Novo departamento'}</h1>
      <form ref={formulario} className="cadastro estreito" noValidate onSubmit={(evento) => {
        evento.preventDefault()
        const achados: Record<string, string> = {}
        if (!nome.trim()) achados.nome = 'Escreva o nome do departamento.'
        if (!foto) achados.foto = 'Escolha uma foto para o departamento.'
        if (!/^\d{1,3}$/.test(ordem.trim())) achados.ordem = 'Escreva um número. Exemplo: 1'
        subdepartamentos.forEach((sub, posicao) => { if (!sub.nome.trim()) achados[`sub-${posicao}`] = 'Escreva o nome ou tire da lista.' })
        if (conferir(achados)) void enviar(() => terminar(painelService.salvarDepartamento({ ...dados, ordem: Number(ordem) })))
      }}>
        <fieldset className="cartao-form">
          <legend>O departamento</legend>
          <div className="form">
            <Campo nome="nome" rotulo="Nome" maximo={60} valor={nome} erro={erros.nome} mudar={(novo) => { limpar('nome'); trocar({ nome: novo }) }} />
            <Campo nome="frase" rotulo="Frase da página" opcional maximo={200} valor={frase} erro={undefined} mudar={(nova) => { trocar({ frase: nova }) }} />
            <Campo nome="ordem" rotulo="Posição no menu" teclado="numeric" maximo={3} largura="meio" valor={ordem} erro={erros.ordem} mudar={(nova) => { limpar('ordem'); mudou.current = true; setOrdem(nova) }} />
            <div className="com-foto">
              {foto && <img src={enderecoDaFotoPequena(foto)} alt="Foto do departamento" width="120" height="120" />}
              <div>
                <EnviarFotos rotulo={foto ? 'Trocar a foto' : 'Escolher a foto'} receber={({ arquivo }) => { limpar('foto'); trocar({ foto: arquivo }) }} />
                <p className="campo-erro">{erros.foto && <><Icone nome="alerta" /><span>{erros.foto}</span></>}</p>
              </div>
            </div>
          </div>
        </fieldset>
        <fieldset className="cartao-form">
          <legend>Subdepartamentos</legend>
          {subdepartamentos.map((sub, posicao) => (
            <div key={posicao} className="caracteristica">
              <Campo nome={`sub-${posicao}`} rotulo={`Nome ${posicao + 1}`} maximo={60} valor={sub.nome} erro={erros[`sub-${posicao}`]}
                mudar={(novo) => { limpar(`sub-${posicao}`); trocar({ subdepartamentos: subdepartamentos.map((outro, indice) => (indice === posicao ? { ...outro, nome: novo } : outro)) }) }} />
              <button className="link" type="button" onClick={() => { trocar({ subdepartamentos: subdepartamentos.filter((_, indice) => indice !== posicao) }) }}>Tirar <span className="so-leitor">{sub.nome || `o nome ${posicao + 1}`}</span></button>
            </div>
          ))}
          <button className="btn btn--sec" type="button" onClick={() => { trocar({ subdepartamentos: [...subdepartamentos, { id: '', nome: '' }] }) }}>Acrescentar um subdepartamento</button>
        </fieldset>
        <Aviso texto={aviso} />
        <div className="acoes-painel acoes-painel--fim">
          <button className="btn btn--grande" type="submit" disabled={enviando}>Salvar</button>
          {atual.id && !excluindo && <button className="link" type="button" onClick={() => { setExcluindo(true) }}>Excluir o departamento</button>}
          {excluindo && (
            <div className="acoes-painel" role="group" aria-label={`Excluir ${atual.nome}?`}>
              <button className="btn" type="button" autoFocus disabled={enviando} onClick={() => { void enviar(() => terminar(painelService.excluirDepartamento(atual.id))) }}>Sim, excluir {atual.nome}</button>
              <button className="btn btn--sec" type="button" onClick={() => { setExcluindo(false) }}>Cancelar</button>
            </div>
          )}
        </div>
      </form>
    </>
  )
}
