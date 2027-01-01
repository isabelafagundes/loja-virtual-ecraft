import { Link } from 'react-router'
import { abrirRegras, lerRegras, type Regras, type RegrasDigitadas } from '../../../domain/conteudo-do-painel'
import { type FormaDePagar, FORMAS } from '../../../domain/pedido'
import { useModulo } from '../../configuration/module/app.module'
import { rota } from '../../configuration/routes/rota'
import { useFormularioDoPainel } from '../../util/use-formulario-do-painel'
import { usePainel } from '../../util/use-painel'
import { Campo } from '../../widget/formulario/Campo'
import { ErroDoGrupo } from '../../widget/formulario/ErroDoGrupo'
import { Carregado } from '../../widget/painel/Carregado'
import { Salvar } from '../../widget/painel/Salvar'

export function RegrasPage() {
  const { painel, painelService } = useModulo()
  const recurso = usePainel(painel.regras, 'regras', () => painelService.obterRegras())
  return (
    <>
      <title>Frete, pagamento e prazos — Painel eCraft</title>
      <Link className="link" to={rota.painel.ajustes}>Voltar para os ajustes</Link>
      <h1 className="titulo-tela">Frete, pagamento e prazos</h1>
      <p>As mudanças valem para as próximas compras. Os pedidos já feitos não mudam.</p>
      <Carregado recurso={recurso}>{(regras) => <Editar key={JSON.stringify(regras)} regras={regras} />}</Carregado>
    </>
  )
}

const alternar = <Item,>(lista: Item[], item: Item) => (lista.includes(item) ? lista.filter((outro) => outro !== item) : [...lista, item])

function Editar({ regras }: { regras: Regras }) {
  const { painelService } = useModulo()
  const { dados, trocar, gravar, formulario, erros, conferir, ...envio } = useFormularioDoPainel({
    ...abrirRegras(regras), estados: regras.freteGratisEstados, soAlguns: regras.freteGratisEstados.length > 0, servico: regras.freteGratisServico, formas: regras.formas,
  })
  const { estados, soAlguns, servico, formas } = dados
  const campo = (nome: keyof RegrasDigitadas) => ({ nome, valor: dados[nome], erro: erros[nome], mudar: (valor: string) => { trocar({ [nome]: valor }, nome) } })
  return (
    <form ref={formulario} className="cadastro estreito" noValidate onSubmit={(evento) => {
      evento.preventDefault()
      const { erros: achados, numeros } = lerRegras(dados)
      if (soAlguns && !estados.length) achados.freteGratisEstados = 'Marque pelo menos um estado.'
      if (!formas.length) achados.formas = 'Deixe pelo menos uma forma de pagamento ligada.'
      if (conferir(achados)) gravar(() => painelService.salvarRegras({ ...numeros, freteGratisEstados: soAlguns ? estados : [], freteGratisServico: servico, formas }))
    }}>
      <fieldset className="cartao-form">
        <legend>Frete grátis</legend>
        <div className="form">
          <Campo {...campo('freteGratisMinimo')} rotulo="A partir de quantos reais em produtos" teclado="decimal" maximo={12} />
          <div className="campo">
            <label htmlFor="servico">Qual entrega fica grátis</label>
            <p className="campo-dica" id="servico-dica">Se ela não atender o CEP da cliente, a mais barata fica grátis.</p>
            <select id="servico" value={servico} aria-describedby="servico-dica servico-erro" aria-invalid={erros.freteGratisServico ? true : undefined} onChange={({ target }) => { trocar({ servico: target.value }, 'freteGratisServico') }}>
              <option value="">A mais barata</option>
              {regras.entregas.map(({ id, nome }) => <option key={id} value={id}>{nome}</option>)}
            </select>
            <ErroDoGrupo id="servico-erro" texto={erros.freteGratisServico} />
          </div>
        </div>
        <div role="radiogroup" aria-label="Para onde vale o frete grátis">
          <label className="marcar"><input type="radio" name="onde" checked={!soAlguns} onChange={() => { trocar({ soAlguns: false }, 'freteGratisEstados') }} />Para o Brasil todo</label>
          <label className="marcar"><input type="radio" name="onde" checked={soAlguns} onChange={() => { trocar({ soAlguns: true }) }} />Só para alguns estados</label>
        </div>
        {soAlguns && (
          <div className="estados-painel" role="group" aria-label="Estados com frete grátis" aria-describedby="estados-erro">
            {regras.estados.map((estado, posicao) => <label key={estado} className="marcar"><input type="checkbox" aria-invalid={erros.freteGratisEstados && posicao === 0 ? true : undefined} checked={estados.includes(estado)} onChange={() => { trocar({ estados: alternar(estados, estado) }, 'freteGratisEstados') }} />{estado}</label>)}
          </div>
        )}
        <ErroDoGrupo id="estados-erro" texto={erros.freteGratisEstados} />
      </fieldset>
      <fieldset className="cartao-form" aria-describedby="formas-erro">
        <legend>Pagamento</legend>
        {(Object.keys(FORMAS) as FormaDePagar[]).map((forma, posicao) => (
          <label key={forma} className="marcar"><input type="checkbox" aria-invalid={erros.formas && posicao === 0 ? true : undefined} checked={formas.includes(forma)} onChange={() => { trocar({ formas: alternar(formas, forma) }, 'formas') }} />{FORMAS[forma]}</label>
        ))}
        <ErroDoGrupo id="formas-erro" texto={erros.formas} />
        <div className="form">
          <Campo {...campo('parcelasMaximas')} rotulo="Máximo de parcelas" dica="Sem juros, no cartão." teclado="numeric" maximo={2} largura="meio" />
          <Campo {...campo('parcelamentoMinimo')} rotulo="Parcelar a partir de" dica="Em reais, só de produtos." teclado="decimal" maximo={12} largura="meio" />
          <Campo {...campo('reservaPix')} rotulo="Minutos para pagar o Pix" dica="Os produtos ficam guardados até lá." teclado="numeric" maximo={5} largura="meio" />
          <Campo {...campo('reservaBoleto')} rotulo="Dias para pagar o boleto" dica="Os produtos ficam guardados até lá." teclado="numeric" maximo={3} largura="meio" />
        </div>
      </fieldset>
      <fieldset className="cartao-form">
        <legend>Envio e estoque</legend>
        <div className="form">
          <Campo {...campo('diasParaPostar')} rotulo="Dias úteis para postar" dica="Somados ao prazo da entrega." teclado="numeric" maximo={3} largura="meio" />
          <Campo {...campo('estoqueBaixo')} rotulo="Avisar quando restarem" dica="Peças no estoque." teclado="numeric" maximo={5} largura="meio" />
        </div>
      </fieldset>
      <Salvar {...envio} />
    </form>
  )
}
