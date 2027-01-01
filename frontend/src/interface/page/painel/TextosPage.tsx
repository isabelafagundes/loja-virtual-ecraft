import { Link } from 'react-router'
import { emDataEHora } from '../../../domain/pedido'
import { useModulo } from '../../configuration/module/app.module'
import { rota } from '../../configuration/routes/rota'
import { usePainel } from '../../util/use-painel'
import { Carregado } from '../../widget/painel/Carregado'

export function TextosPage() {
  const { painel, painelService } = useModulo()
  const recurso = usePainel(painel.textos, 'textos', () => painelService.obterTextos())
  return (
    <>
      <title>Textos de ajuda e políticas — Painel eCraft</title>
      <Link className="link" to={rota.painel.ajustes}>Voltar para os ajustes</Link>
      <h1 className="titulo-tela">Textos de ajuda e políticas</h1>
      <Carregado recurso={recurso}>{({ partes }) => (
        <ul className="ajustes-painel">
          {partes.map(({ id, titulo, provisorio, mudadoEm, responsavel }) => (
            <li key={id}><Link className="link" to={rota.painel.texto(id)}>{titulo}</Link>
              {provisorio && <em className="ruim menor">É um rascunho nosso. Leia, corrija e salve.</em>}
              {mudadoEm && <span className="menor">Mudado por {responsavel} em {emDataEHora(mudadoEm)}</span>}</li>
          ))}
        </ul>
      )}</Carregado>
    </>
  )
}
