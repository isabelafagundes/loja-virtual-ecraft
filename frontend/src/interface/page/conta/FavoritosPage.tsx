import { Link } from 'react-router'
import desenho from '../../../assets/webp/favoritos-vazio.webp'
import { useModulo } from '../../configuration/module/app.module'
import { rota } from '../../configuration/routes/rota'
import { useEstado } from '../../util/use-estado'
import { useRecurso } from '../../util/use-recurso'
import { Falhou } from '../../widget/estado/Falhou'
import { Vazio } from '../../widget/estado/Vazio'
import { CartaoProduto } from '../../widget/produto/CartaoProduto'
import { Migalhas } from '../../widget/produto/Migalhas'

export function FavoritosPage() {
  const { sessao } = useModulo()
  const { carregando, entrou, email } = useEstado(sessao)
  if (carregando) return <p className="carregando" role="status">Carregando…</p>
  return (
    <>
      <title>Seus favoritos — eCraft</title>
      <Migalhas caminho={[{ nome: 'Seus favoritos' }]} />
      {entrou ? <Lista email={email} /> : (
        <Vazio principal desenho={desenho} titulo="Entre para ver seus favoritos" texto="Com a sua conta, você guarda os produtos de que gostou.">
          <Link className="btn btn--grande" to={rota.entrar(rota.favoritos)}>Entrar</Link>
        </Vazio>
      )}
    </>
  )
}

/** Quem perde o coração continua aqui até ela sair da página, para dar tempo de voltar atrás. */
function Lista({ email }: { email: string }) {
  const { favoritos, contaService } = useModulo()
  const recurso = useRecurso(favoritos, email, () => contaService.obterFavoritos())
  if (recurso.situacao === 'falhou') return <Falhou {...recurso} />
  if (recurso.situacao === 'carregando') return <p className="carregando" role="status">Carregando…</p>
  if (recurso.dado.length === 0) {
    return (
      <Vazio principal desenho={desenho} titulo="Você ainda não tem favoritos" texto="Toque no coração de um produto para guardar aqui.">
        <Link className="btn btn--grande" to={rota.produtos}>Ver produtos</Link>
      </Vazio>
    )
  }
  return (
    <>
      <h1 className="titulo-tela">Seus favoritos</h1>
      <h2 className="so-leitor">Produtos</h2>
      <div className="produtos-grade">{recurso.dado.map((produto) => <CartaoProduto key={produto.endereco} produto={produto} />)}</div>
    </>
  )
}
