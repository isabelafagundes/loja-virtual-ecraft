import { type Cadastro, marcarDepartamento } from '../../../domain/cadastro'
import type { DepartamentoDoPainel } from '../../../domain/painel'
import { Icone } from '../icone/Icone'

interface Props { cadastro: Cadastro; departamentos: DepartamentoDoPainel[]; erro: string | undefined; mudar: (cadastro: Cadastro) => void }

export function EscolhaDeDepartamentos({ cadastro, departamentos, erro, mudar }: Props) {
  return (
    <fieldset className="cartao-form" aria-describedby="departamentos-erro">
      <legend>Onde aparece</legend>
      <p className="campo-erro" id="departamentos-erro">{erro && <><Icone nome="alerta" /><span>{erro}</span></>}</p>
      {departamentos.map(({ id, nome, subdepartamentos }, posicao) => {
        const marcado = cadastro.departamentos.includes(id)
        return (
          <div key={id}>
            <label className="marcar"><input type="checkbox" checked={marcado} aria-invalid={erro && posicao === 0 ? true : undefined} onChange={() => { mudar(marcarDepartamento(cadastro, id, !marcado)) }} />{nome}</label>
            {marcado && subdepartamentos.length > 0 && (
              <div className="subs-painel" role="group" aria-label={`Dentro de ${nome}`}>
                {subdepartamentos.map((sub) => {
                  const chave = `${id}/${sub.id}`
                  const escolhido = cadastro.subdepartamentos.includes(chave)
                  return (
                    <label key={chave} className="marcar"><input type="checkbox" checked={escolhido} onChange={() => {
                      mudar({ ...cadastro, subdepartamentos: escolhido ? cadastro.subdepartamentos.filter((outro) => outro !== chave) : [...cadastro.subdepartamentos, chave] })
                    }} />{sub.nome}</label>
                  )
                })}
              </div>
            )}
          </div>
        )
      })}
      <label className="marcar"><input type="checkbox" checked={cadastro.saldao} onChange={() => { mudar({ ...cadastro, saldao: !cadastro.saldao }) }} />Mostrar também no Saldão</label>
    </fieldset>
  )
}
