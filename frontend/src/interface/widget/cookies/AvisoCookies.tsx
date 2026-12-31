import { useRef } from 'react'
import { Link } from 'react-router'
import { useModulo } from '../../configuration/module/app.module'
import { rota } from '../../configuration/routes/rota'
import { useAlturaNoPe } from '../../util/use-altura-no-pe'
import { useEstado } from '../../util/use-estado'

export function AvisoCookies() {
  const { cookies } = useModulo()
  return useEstado(cookies) === 'perguntar' ? <Aviso /> : null
}

function Aviso() {
  const { cookies } = useModulo()
  const aviso = useRef<HTMLElement>(null)
  useAlturaNoPe(aviso, '--pe-cookies')
  return (
    <section ref={aviso} className="cookies" aria-label="Aviso de cookies">
      <p>
        A loja guarda no seu navegador só o necessário, como o carrinho.
        Com a sua permissão, também podemos medir quais páginas ajudam mais. <Link to={rota.ajuda('privacidade')}>Saiba mais</Link>
      </p>
      <div>
        <button className="btn btn--sec" type="button" onClick={() => { cookies.escolher('essenciais') }}>Só o necessário</button>
        <button className="btn btn--sec" type="button" onClick={() => { cookies.escolher('todos') }}>Permitir</button>
      </div>
    </section>
  )
}
