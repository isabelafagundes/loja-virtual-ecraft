import { Link } from 'react-router'
import { emData } from '../../../domain/pedido'
import { useModulo } from '../../configuration/module/app.module'
import { rota } from '../../configuration/routes/rota'
import { useEnvio } from '../../util/use-envio'
import { usePainel } from '../../util/use-painel'
import { Aviso } from '../../widget/formulario/Aviso'
import { Carregado } from '../../widget/painel/Carregado'

export function TermosPage() {
  const { painel, painelService } = useModulo()
  const recurso = usePainel(painel.termos, 'termos', () => painelService.obterTermos())
  const { enviando, aviso, enviar } = useEnvio()
  return (
    <>
      <title>Buscas das clientes — Painel eCraft</title>
      <Link className="link" to={rota.painel.ajustes}>Voltar para os ajustes</Link>
      <h1 className="titulo-tela">Buscas das clientes</h1>
      <p>As mais buscadas aparecem como sugestão na busca da loja. Esconda as que não devem aparecer.</p>
      <Aviso texto={aviso} />
      <Carregado recurso={recurso}>{(termos) => (termos.length === 0 ? <p>Ninguém buscou nada ainda.</p> : (
        <div className="tabela-caixa"><table className="tabela">
          <thead><tr><th scope="col">Busca</th><th scope="col" className="numero">Vezes</th><th scope="col">Última vez</th><th scope="col">Nas sugestões</th></tr></thead>
          <tbody>{termos.map(({ texto, vezes, oculto, ultimaEm }) => (
            <tr key={texto}>
              <th scope="row">{texto}</th>
              <td data-rotulo="Vezes" className="numero">{vezes}</td>
              <td data-rotulo="Última vez">{emData(ultimaEm)}</td>
              <td data-rotulo="Sugestões"><span>{oculto ? 'Escondida' : 'Pode aparecer'} · <button className="link" type="button" disabled={enviando} onClick={() => { void enviar(async () => { await painelService.ocultarTermo(texto, !oculto); recurso.tentarDeNovo() }) }}>{oculto ? 'Mostrar' : 'Esconder'} <span className="so-leitor">{texto}</span></button></span></td>
            </tr>
          ))}</tbody>
        </table></div>
      ))}</Carregado>
    </>
  )
}
