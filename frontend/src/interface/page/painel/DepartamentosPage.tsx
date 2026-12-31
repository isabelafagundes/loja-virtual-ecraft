import { Link } from 'react-router'
import { enderecoDaFotoPequena } from '../../../domain/vitrine'
import { useModulo } from '../../configuration/module/app.module'
import { rota } from '../../configuration/routes/rota'
import { usePainel } from '../../util/use-painel'
import { Carregado } from '../../widget/painel/Carregado'

export function DepartamentosPage() {
  const { painel, painelService } = useModulo()
  const recurso = usePainel(painel.departamentos, 'departamentos', () => painelService.obterDepartamentos())
  return (
    <>
      <title>Departamentos — Painel eCraft</title>
      <div className="titulo-e-acao">
        <h1 className="titulo-tela">Departamentos</h1>
        <Link className="btn btn--grande" to={rota.painel.novoDepartamento}>Criar um departamento</Link>
      </div>
      <p>Aparecem no menu da loja nesta ordem.</p>
      <Carregado recurso={recurso}>{(departamentos) => (
        <div className="tabela-caixa"><table className="tabela">
          <thead><tr><th scope="col">Departamento</th><th scope="col">Subdepartamentos</th></tr></thead>
          <tbody>{departamentos.map(({ id, nome, foto, subdepartamentos }) => (
            <tr key={id}>
              <th scope="row"><span className="com-foto"><span className="mini-foto">{foto && <img src={enderecoDaFotoPequena(foto)} alt="" width="54" height="54" loading="lazy" />}</span><Link className="link" to={rota.painel.departamento(id)}>{nome}</Link></span></th>
              <td data-rotulo="Dentro dele">{subdepartamentos.map((sub) => sub.nome).join(', ') || 'Nenhum'}</td>
            </tr>
          ))}</tbody>
        </table></div>
      )}</Carregado>
    </>
  )
}
