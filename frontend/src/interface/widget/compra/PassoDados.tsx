import { useEffect, useEffectEvent } from 'react'
import { Link, useNavigate } from 'react-router'
import { type Comprador, conferirComprador, type Erros, formatarCpf, formatarTelefone } from '../../../domain/compra'
import { useModulo } from '../../configuration/module/app.module'
import { rota } from '../../configuration/routes/rota'
import { useErros } from '../../util/use-erros'
import { useEstado } from '../../util/use-estado'
import { Campo } from '../formulario/Campo'
import { TituloDoPasso } from './PassosDaCompra'

export function PassoDados({ recusados }: { recusados: Erros<string> }) {
  const { compra, sessao, contaService } = useModulo()
  const { entrou } = useEstado(sessao)
  const navegar = useNavigate()
  const { comprador } = useEstado(compra)
  const completar = useEffectEvent(async () => {
    // Se a conta não responder, ela preenche como quem não tem conta.
    const conta = await contaService.obterConta().catch(() => undefined)
    if (conta) compra.completarComprador({ ...conta, telefone: formatarTelefone(conta.telefone) })
  })
  useEffect(() => { if (entrou) void completar() }, [entrou])
  const { formulario, erros, conferir, limpar } = useErros<keyof Comprador>(recusados)
  const campo = (nome: keyof Comprador) => ({
    nome, valor: comprador[nome], erro: erros[nome], mudar: (valor: string) => { limpar(nome); compra.preencherComprador({ [nome]: valor }) },
  })
  return (
    <>
      <TituloDoPasso passo={0} titulo="Seus dados" texto={entrou ? 'Confira se está tudo certo.' : 'Você não precisa criar conta para comprar.'} />
      {!entrou && <p className="ja-tem-conta">Já tem conta? <Link to={rota.entrar(rota.compra)}>Entrar</Link></p>}
      <form ref={formulario} className="form" noValidate onSubmit={(evento) => {
        evento.preventDefault()
        if (conferir(conferirComprador(comprador))) void navegar(rota.entrega)
      }}>
        <Campo {...campo('nome')} rotulo="Nome completo" completar="name" maximo={120} />
        <Campo {...campo('email')} rotulo="E-mail" tipo="email" completar="email" maximo={254} dica="Vamos mandar as novidades do pedido para ele." />
        <Campo {...campo('telefone')} rotulo="Celular com DDD" tipo="tel" completar="tel-national" formatar={formatarTelefone} largura="meio" />
        <Campo {...campo('cpf')} rotulo="CPF" teclado="numeric" formatar={formatarCpf} largura="meio" />
        <p className="campo-dica">Pedimos o CPF porque a transportadora precisa dele para entregar.</p>
        <button className="btn btn--grande btn--cheio" type="submit">Continuar para a entrega</button>
      </form>
    </>
  )
}
