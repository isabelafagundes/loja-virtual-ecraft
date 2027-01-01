import { Link } from 'react-router'
import { moverItem } from '../../../domain/cadastro'
import { type BannerDoPainel, nomeDaSituacaoDoBanner } from '../../../domain/conteudo-do-painel'
import { emDataEHora } from '../../../domain/pedido'
import { enderecoDaFotoPequena } from '../../../domain/vitrine'
import { useModulo } from '../../configuration/module/app.module'
import { rota } from '../../configuration/routes/rota'
import { useEnvio } from '../../util/use-envio'
import { usePainel } from '../../util/use-painel'
import { Aviso } from '../../widget/formulario/Aviso'
import { Carregado } from '../../widget/painel/Carregado'
import { VitrinesDaHome } from '../../widget/painel/VitrinesDaHome'

export function PaginaInicialPage() {
  const { painel, painelService } = useModulo()
  const banners = usePainel(painel.banners, 'banners', () => painelService.obterBanners())
  const vitrines = usePainel(painel.vitrines, 'vitrines', () => painelService.obterVitrines())
  return (
    <>
      <title>Página inicial — Painel eCraft</title>
      <Link className="link" to={rota.painel.ajustes}>Voltar para os ajustes</Link>
      <h1 className="titulo-tela">Página inicial da loja</h1>
      <section aria-labelledby="titulo-banners">
        <div className="titulo-e-acao">
          <h2 id="titulo-banners">Banners</h2>
          <Link className="btn btn--sec" to={rota.painel.banner('novo')}>Criar um banner</Link>
        </div>
        <Carregado recurso={banners}>{(lista) => <Banners banners={lista} atualizar={banners.tentarDeNovo} />}</Carregado>
      </section>
      <Carregado recurso={vitrines}>{(atuais) => <VitrinesDaHome key={JSON.stringify(atuais)} vitrines={atuais} />}</Carregado>
    </>
  )
}

function Banners({ banners, atualizar }: { banners: BannerDoPainel[]; atualizar: () => void }) {
  const { painelService } = useModulo()
  const { enviando, aviso, enviar } = useEnvio()
  const mover = (de: number, para: number) => {
    void enviar(async () => { await painelService.ordenarBanners(moverItem(banners, de, para).map(({ id }) => id)); atualizar() })
  }
  if (!banners.length) return <p>Nenhum banner. A página inicial começa direto nos departamentos.</p>
  return (
    <>
      <p>Aparecem no alto da página, nesta ordem.</p>
      <ol className="fotos-painel">
        {banners.map(({ id, titulo, destaque, foto, situacao, inicio, fim }, posicao) => (
          <li key={id}>
            <img src={enderecoDaFotoPequena(foto)} alt="" width="160" height="90" loading="lazy" />
            <div>
              <Link className="link" to={rota.painel.banner(id)}>{titulo} {destaque}</Link>
              <p><span className={situacao === 'na-loja' ? 'selo-painel selo-painel--publicado' : 'selo-painel'}>{nomeDaSituacaoDoBanner[situacao]}</span>
                {inicio && <span className="menor">Começa em {emDataEHora(inicio)}</span>}{fim && <span className="menor">Termina em {emDataEHora(fim)}</span>}</p>
              <div className="acoes-painel">
                {posicao > 0 && <button className="link" type="button" disabled={enviando} onClick={() => { mover(posicao, posicao - 1) }}>Subir <span className="so-leitor">o banner {titulo}</span></button>}
                {posicao < banners.length - 1 && <button className="link" type="button" disabled={enviando} onClick={() => { mover(posicao, posicao + 1) }}>Descer <span className="so-leitor">o banner {titulo}</span></button>}
              </div>
            </div>
          </li>
        ))}
      </ol>
      <Aviso texto={aviso} />
    </>
  )
}
