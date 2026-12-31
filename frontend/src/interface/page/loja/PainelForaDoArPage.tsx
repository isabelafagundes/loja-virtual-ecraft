import { Vazio } from '../../widget/estado/Vazio'

/** O código do painel não veio: a internet caiu ou a loja foi atualizada com a tela aberta. */
export function PainelForaDoArPage() {
  return (
    <main className="wrap tela-vazia" id="conteudo" tabIndex={-1}>
      <title>Painel — eCraft</title>
      <Vazio principal titulo="Não conseguimos abrir o painel" texto="Confira a internet e carregue a página de novo.">
        <button className="btn btn--grande" type="button" onClick={() => { window.location.reload() }}>Carregar de novo</button>
      </Vazio>
    </main>
  )
}
