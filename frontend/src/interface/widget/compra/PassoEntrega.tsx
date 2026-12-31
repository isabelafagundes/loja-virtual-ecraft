import { useEffect, useEffectEvent, useState } from 'react'
import { useNavigate } from 'react-router'
import type { ResumoCarrinho } from '../../../domain/carrinho'
import { cepCompleto, formatarCep } from '../../../domain/cep'
import type { EnderecoDaConta } from '../../../domain/conta'
import { conferirDestino, type Destino, type Erros } from '../../../domain/compra'
import { useModulo } from '../../configuration/module/app.module'
import { rota } from '../../configuration/routes/rota'
import { useBuscaDeCep } from '../../util/use-busca-de-cep'
import { useErros } from '../../util/use-erros'
import { useEstado } from '../../util/use-estado'
import { EscolhaDeEntrega } from '../carrinho/EscolhaDeEntrega'
import { CamposDoEndereco } from '../formulario/CamposDoEndereco'
import { Icone } from '../icone/Icone'
import { EnderecosGuardados } from './EnderecosGuardados'
import { TituloDoPasso } from './PassosDaCompra'

interface Props { resumo: ResumoCarrinho | undefined; atualizando: boolean; recalcular: () => void; recusados: Erros<string> }

export function PassoEntrega({ resumo, atualizando, recalcular, recusados }: Props) {
  const { compra, carrinho, sessao } = useModulo()
  const { entrou } = useEstado(sessao)
  const navegar = useNavigate()
  const { destino, cepBuscado } = useEstado(compra)
  const { cep: cepDoCarrinho, servico } = useEstado(carrinho)
  // O CEP pela metade fica só aqui: o carrinho recebe quando estiver completo.
  const [cep, setCep] = useState(cepDoCarrinho)
  // Ela já tinha dado o CEP no carrinho.
  const [buscarAoAbrir] = useState(cepCompleto(cep) && cep !== cepBuscado && !destino.rua)
  const [semFrete, setSemFrete] = useState(false)
  const { formulario, erros, conferir, limpar } = useErros<keyof Destino | 'cep'>(recusados)
  const busca = useBuscaDeCep(formulario, (local, achado) => {
    compra.preencherDestino(local, achado)
    limpar('rua', 'bairro', 'cidade', 'estado')
  }, buscarAoAbrir)
  const aoAbrir = useEffectEvent(() => { if (buscarAoAbrir) busca.buscar(cep, false) })
  useEffect(() => { aoAbrir() }, [])

  const mudarCep = (novo: string) => {
    limpar('cep')
    setCep(novo)
    busca.parar()
    if (!cepCompleto(novo)) return
    carrinho.informarCep(formatarCep(novo))
    if (novo !== cepBuscado) busca.buscar(novo, true)
  }
  const usarGuardado = ({ cep: guardado, rua, numero, complemento, bairro, cidade, estado }: EnderecoDaConta) => {
    busca.parar()
    limpar('cep', 'rua', 'numero', 'complemento', 'bairro', 'cidade', 'estado')
    setCep(formatarCep(guardado))
    carrinho.informarCep(formatarCep(guardado))
    compra.preencherDestino({ rua, numero, complemento, bairro, cidade, estado }, formatarCep(guardado))
  }
  const entrega = cepCompleto(cep) ? resumo?.entrega : undefined
  const opcoes = entrega?.opcoes ?? []
  const escolhida = opcoes.some(({ id }) => id === servico) ? servico : entrega?.escolhida ?? ''
  const aviso = atualizando ? '' : entrega?.aviso ?? ''

  return (
    <>
      <TituloDoPasso passo={1} titulo="Onde vamos entregar?" texto="Digite o CEP e a gente completa a rua para você." />
      <form ref={formulario} className="form" noValidate onSubmit={(evento) => {
        evento.preventDefault()
        const certo = conferir(conferirDestino(cep, destino))
        setSemFrete(certo && opcoes.length === 0)
        if (!certo || opcoes.length === 0) return
        carrinho.escolherServico(escolhida)
        void navegar(rota.revisao)
      }}>
        {entrou && <EnderecosGuardados cep={cep} destino={destino} usar={usarGuardado} />}
        <CamposDoEndereco cep={cep} destino={destino} erros={erros} situacao={busca.situacao} mudarCep={mudarCep} mudar={(campo, valor) => { limpar(campo); compra.preencherDestino({ [campo]: valor }) }} />
        <div>
          <EscolhaDeEntrega entrega={{ opcoes, escolhida, aviso }} escolhida={escolhida} escolher={(id) => { carrinho.escolherServico(id) }} />
          <div role="alert">
            {opcoes.length === 0 && (aviso || (semFrete && !atualizando)) && (
              <div className="campo-erro"><Icone nome="alerta" /><span>{aviso || 'Não conseguimos calcular a entrega.'} <button className="link" type="button" onClick={recalcular}>Calcular de novo</button></span></div>
            )}
          </div>
        </div>
        <button className="btn btn--grande btn--cheio" type="submit">Continuar para a revisão</button>
      </form>
    </>
  )
}
