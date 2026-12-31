import { useState } from 'react'
import { Link } from 'react-router'
import { SoComConta } from '../../configuration/guards/SoComConta'
import { useModulo } from '../../configuration/module/app.module'
import { rota } from '../../configuration/routes/rota'
import { useConta } from '../../util/use-conta'
import { useEnvio } from '../../util/use-envio'
import { useEstado } from '../../util/use-estado'
import { Vazio } from '../../widget/estado/Vazio'
import { Aviso } from '../../widget/formulario/Aviso'
import { Migalhas } from '../../widget/produto/Migalhas'

/** A despedida aparece quando ela já não tem conta, por isso a conferência fica aqui dentro. */
export function ExcluirContaPage() {
  const [excluida, setExcluida] = useState(false)
  if (!excluida) return <SoComConta><Confirmar excluida={() => { setExcluida(true) }} /></SoComConta>
  return (
    <div className="tela-vazia">
      <title>Conta excluída — eCraft</title>
      <Vazio principal titulo="Sua conta foi excluída" texto="Apagamos os seus dados. Se quiser voltar um dia, será um prazer."><Link className="btn btn--grande" to={rota.home}>Ir para o início</Link></Vazio>
    </div>
  )
}

function Confirmar({ excluida }: { excluida: () => void }) {
  const { sessao, contaService } = useModulo()
  const { email } = useEstado(sessao)
  const { esquecer } = useConta()
  const { enviando, aviso, enviar } = useEnvio()
  return (
    <div className="uma">
      <title>Excluir minha conta — eCraft</title>
      <Migalhas caminho={[{ nome: 'Minha conta', destino: rota.conta }, { nome: 'Excluir minha conta' }]} />
      <section className="cartao-form excluir">
        <h1>Excluir minha conta</h1>
        <p>Vamos apagar a conta de <strong>{email}</strong>. Não dá para voltar atrás.</p>
        <ul>
          <li>Seus dados, endereços, favoritos e carrinho são apagados na hora.</li>
          <li>Os links dos pedidos que já terminaram deixam de abrir.</li>
          <li>Se há um pedido a caminho, ele chega normalmente. Apagamos seu e-mail e telefone depois da entrega.</li>
          <li>A lei nos obriga a guardar os dados das compras pagas: nome, CPF, endereço e valores.</li>
        </ul>
        <Aviso texto={aviso} />
        <div className="atalhos">
          <Link className="btn btn--grande" to={rota.conta}>Ficar com a conta</Link>
          <button className="btn btn--grande btn--sec" type="button" disabled={enviando} onClick={() => {
            void enviar(async () => { await contaService.excluir(); excluida(); esquecer() })
          }}>Excluir para sempre</button>
        </div>
      </section>
    </div>
  )
}
