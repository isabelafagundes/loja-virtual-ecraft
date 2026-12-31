import { useState } from 'react'
import { useNavigate, useParams } from 'react-router'
import { cepCompleto, formatarCep } from '../../../domain/cep'
import { conferirDestino, type Destino } from '../../../domain/compra'
import type { EnderecoDaConta } from '../../../domain/conta'
import { Falha } from '../../../domain/falha'
import { useModulo } from '../../configuration/module/app.module'
import { rota } from '../../configuration/routes/rota'
import { useBuscaDeCep } from '../../util/use-busca-de-cep'
import { useDadosDaConta } from '../../util/use-conta'
import { useEnvio } from '../../util/use-envio'
import { useErros } from '../../util/use-erros'
import { Falhou } from '../../widget/estado/Falhou'
import { Aviso } from '../../widget/formulario/Aviso'
import { CamposDoEndereco } from '../../widget/formulario/CamposDoEndereco'
import { Migalhas } from '../../widget/produto/Migalhas'

const NOVO: EnderecoDaConta = { id: '', cep: '', rua: '', numero: '', complemento: '', bairro: '', cidade: '', estado: '', principal: false }
const SUMIU = new Falha('ENDERECO_NAO_ENCONTRADO', 'Não achamos esse endereço na sua conta.')

export function EnderecoPage() {
  const { id = '' } = useParams()
  const recurso = useDadosDaConta()
  if (recurso.situacao === 'falhou') return <Falhou {...recurso} />
  if (recurso.situacao === 'carregando') return <p className="carregando" role="status">Carregando…</p>
  const { enderecos } = recurso.dado
  const achado = id === 'novo' ? NOVO : enderecos.find((endereco) => endereco.id === id)
  return achado ? <Formulario key={id} inicial={achado} unico={enderecos.length === 0} /> : <Falhou falha={SUMIU} tentarDeNovo={recurso.tentarDeNovo} />
}

function Formulario({ inicial, unico }: { inicial: EnderecoDaConta; unico: boolean }) {
  const { contaService } = useModulo()
  const navegar = useNavigate()
  const [endereco, setEndereco] = useState({ ...inicial, cep: formatarCep(inicial.cep) })
  const { formulario, erros, conferir, limpar } = useErros<keyof Destino | 'cep'>({})
  const { enviando, aviso, enviar } = useEnvio(conferir)
  const mudar = (mudanca: Partial<EnderecoDaConta>) => { setEndereco((atual) => ({ ...atual, ...mudanca })) }
  const busca = useBuscaDeCep(formulario, (local) => { limpar('rua', 'bairro', 'cidade', 'estado'); mudar(local) })
  const titulo = inicial.id ? 'Mudar o endereço' : 'Adicionar endereço'
  const concluir = (gravar: () => Promise<void>) => enviar(async () => { await gravar(); await navegar(rota.conta) })
  return (
    <div className="uma">
      <title>{`${titulo} — eCraft`}</title>
      <Migalhas caminho={[{ nome: 'Minha conta', destino: rota.conta }, { nome: titulo }]} />
      <section className="cartao-form">
        <h1>{titulo}</h1>
        <form ref={formulario} className="form" noValidate onSubmit={(evento) => {
          evento.preventDefault()
          if (conferir(conferirDestino(endereco.cep, endereco))) void concluir(() => contaService.guardarEndereco(endereco))
        }}>
          <CamposDoEndereco cep={endereco.cep} destino={endereco} erros={erros} situacao={busca.situacao} mudar={(campo, valor) => { limpar(campo); mudar({ [campo]: valor }) }} mudarCep={(cep) => {
            limpar('cep')
            busca.parar()
            mudar({ cep })
            if (cepCompleto(cep) && cep !== endereco.cep) busca.buscar(cep, true)
          }} />
          {!inicial.principal && !unico && (
            <label className="marcar"><input type="checkbox" checked={endereco.principal} onChange={({ target }) => { mudar({ principal: target.checked }) }} /> Usar este como principal</label>
          )}
          <Aviso texto={aviso} />
          <button className="btn btn--grande btn--cheio" type="submit" disabled={enviando}>Salvar</button>
          {inicial.id && <button className="link" type="button" disabled={enviando} onClick={() => { void concluir(() => contaService.excluirEndereco(inicial.id)) }}>Apagar este endereço</button>}
        </form>
      </section>
    </div>
  )
}
