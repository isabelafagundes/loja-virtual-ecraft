import { Link } from 'react-router'
import fotoSaldao from '../../../assets/webp/depto-saldao.webp'
import { type Departamento, enderecoDaFotoPequena } from '../../../domain/vitrine'
import { rota } from '../../configuration/routes/rota'
import { Icone } from '../icone/Icone'

export function CartoesDepartamento({ departamentos }: { departamentos: Departamento[] }) {
  return (
    <section className="deptos-secao" aria-labelledby="departamentos-titulo">
      <div className="wrap">
        <div className="secao-topo"><h2 id="departamentos-titulo">Compre por departamento</h2></div>
        <ul className="d-lista">
          {departamentos.map(({ id, nome, foto }) => (
            <li key={id}>
              <Link className="d-card" to={rota.departamento(id)}>
                <span className="d-foto">{foto && <img src={enderecoDaFotoPequena(foto)} alt="" width="480" height="480" loading="lazy" />}</span>
                <span className="d-rodape"><span className="d-nome">{nome}</span></span>
              </Link>
            </li>
          ))}
          <li>
            <Link className="d-card d-card--saldao" to={rota.saldao}>
              <span className="d-foto"><img src={fotoSaldao} alt="" width="480" height="480" loading="lazy" /></span>
              <span className="d-rodape"><span className="d-nome"><Icone nome="etiqueta" />Saldão</span></span>
            </Link>
          </li>
        </ul>
      </div>
    </section>
  )
}
