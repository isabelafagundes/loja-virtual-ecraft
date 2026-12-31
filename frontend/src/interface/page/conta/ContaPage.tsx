import { useState } from 'react'
import { Link } from 'react-router'
import { type Conta, type PedidoDaConta, primeiroNome } from '../../../domain/conta'
import { formatarTelefone } from '../../../domain/compra'
import { emReais } from '../../../domain/dinheiro'
import { mensagemDe } from '../../../domain/falha'
import { emData, nomeDaSituacao } from '../../../domain/pedido'
import { enderecoDaFotoPequena } from '../../../domain/vitrine'
import { useModulo } from '../../configuration/module/app.module'
import { rota } from '../../configuration/routes/rota'
import { useConta, useDadosDaConta } from '../../util/use-conta'
import { useEstado } from '../../util/use-estado'
import { EnderecoDeEntrega } from '../../widget/compra/EnderecoDeEntrega'
import { Falhou } from '../../widget/estado/Falhou'
import { Vazio } from '../../widget/estado/Vazio'
import { Aviso } from '../../widget/formulario/Aviso'
import { Icone } from '../../widget/icone/Icone'
import { Migalhas } from '../../widget/produto/Migalhas'

export function ContaPage() {
  const recurso = useDadosDaConta()
  if (recurso.situacao === 'falhou') return <Falhou {...recurso} />
  if (recurso.situacao === 'carregando') return <p className="carregando" role="status">Carregando…</p>
  const conta = recurso.dado
  return (
    <>
      <title>Minha conta — eCraft</title>
      <Migalhas caminho={[{ nome: 'Minha conta' }]} />
      <h1 className="titulo-tela">Olá{conta.nome && `, ${primeiroNome(conta.nome)}`}!</h1>
      <div className="duas">
        <div>
          <section aria-labelledby="titulo-pedidos">
            <h2 className="titulo-parte" id="titulo-pedidos">Seus pedidos</h2>
            {conta.pedidos.length > 0 ? <ul className="pedidos">{conta.pedidos.map((pedido) => <Linha key={pedido.codigo} {...pedido} />)}</ul> : (
              <Vazio titulo="Nenhum pedido ainda" texto="Quando você comprar com este e-mail, o pedido aparece aqui."><Link className="btn" to={rota.produtos}>Ver produtos</Link></Vazio>
            )}
          </section>
          <Enderecos conta={conta} />
        </div>
        <Dados conta={conta} />
      </div>
    </>
  )
}

function Linha({ numero, codigo, situacao, criadoEm, totalCentavos, pecas, foto, pagamento }: PedidoDaConta) {
  const recusado = situacao === 'aguardando-pagamento' && pagamento?.situacao === 'recusado'
  return (
    <li>
      <Link to={rota.pedido(codigo)}>
        <span className="mini-foto"><img src={enderecoDaFotoPequena(foto.arquivo)} alt="" width="54" height="54" loading="lazy" /></span>
        <span>
          <strong>Pedido {numero}</strong>
          {emData(criadoEm)} · {pecas} {pecas === 1 ? 'produto' : 'produtos'} · {emReais(totalCentavos)}
          <em className={recusado ? 'ruim' : undefined}>{recusado ? 'Pagamento não aprovado' : nomeDaSituacao(situacao)}</em>
        </span>
        <span className="ver">Ver pedido <Icone nome="seta" /></span>
      </Link>
    </li>
  )
}

function Enderecos({ conta: { enderecos } }: { conta: Conta }) {
  return (
    <section className="cartao-form parte" aria-labelledby="titulo-enderecos">
      <h2 id="titulo-enderecos">Seus endereços</h2>
      {enderecos.length === 0 && <p>Guarde seu endereço para ele já vir preenchido na próxima compra.</p>}
      <ul className="enderecos">
        {enderecos.map((endereco) => (
          <li key={endereco.id}>
            <p>{endereco.principal && <strong>Principal</strong>}<EnderecoDeEntrega destino={endereco} /></p>
            <Link className="link" to={rota.endereco(endereco.id)}>Mudar{' '}<span className="so-leitor">o endereço {endereco.rua}, {endereco.numero}</span></Link>
          </li>
        ))}
      </ul>
      <Link className="btn btn--sec" to={rota.endereco('novo')}>Adicionar endereço</Link>
    </section>
  )
}

function Dados({ conta: { nome, email, telefone } }: { conta: Conta }) {
  const { sessao } = useModulo()
  const { favoritos, administra } = useEstado(sessao)
  const { sair } = useConta()
  const [aviso, setAviso] = useState('')
  return (
    <aside className="resumo" aria-labelledby="titulo-dados">
      <h2 id="titulo-dados">Seus dados</h2>
      {nome && <p className="resumo-linha"><strong>Nome</strong>{nome}</p>}
      <p className="resumo-linha"><strong>E-mail</strong>{email}</p>
      {telefone && <p className="resumo-linha"><strong>Celular</strong>{formatarTelefone(telefone)}</p>}
      <div className="botoes">
        {administra && <Link className="btn btn--cheio" to={rota.painel.inicio}>Abrir o painel da loja</Link>}
        <Link className="btn btn--sec btn--cheio" to={rota.meusDados}>Mudar meus dados</Link>
        <Link className="btn btn--sec btn--cheio" to={rota.favoritos}><Icone nome="coracao" /> Ver favoritos ({favoritos.length})</Link>
        <Aviso texto={aviso} />
        <button className="link" type="button" onClick={() => { sair().catch((motivo: unknown) => { setAviso(mensagemDe(motivo)) }) }}>Sair da conta</button>
        <Link className="link" to={rota.excluirConta}>Excluir minha conta</Link>
      </div>
    </aside>
  )
}
