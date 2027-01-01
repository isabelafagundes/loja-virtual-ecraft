import { Link } from 'react-router'
import logo from '../../../assets/webp/logo.webp'
import { descreverFormas } from '../../../domain/pedido'
import { useModulo } from '../../configuration/module/app.module'
import { rota } from '../../configuration/routes/rota'
import { useMoldura } from '../../util/use-moldura'

export function Rodape() {
  const { cookies } = useModulo()
  const moldura = useMoldura()
  const contato = moldura?.contato
  return (
    <footer className="rodape">
      <div className="wrap">
        <div>
          <Link className="logo" to={rota.home}><img src={logo} alt="eCraft, página inicial" width="1086" height="362" /></Link>
          <p>Stencils feitos por nós e tudo para o seu artesanato: canetas de tecido, pincéis e termocolantes.</p>
        </div>
        <div>
          <h2>Departamentos</h2>
          <ul>
            {moldura?.departamentos.map(({ id, nome }) => <li key={id}><Link to={rota.departamento(id)}>{nome}</Link></li>)}
            <li><Link to={rota.saldao}>Saldão</Link></li>
          </ul>
        </div>
        <div>
          <h2>Ajuda</h2>
          <ul>
            <li><Link to={rota.ajuda('comprar')}>Como comprar</Link></li>
            <li><Link to={rota.ajuda('entregas')}>Entregas e prazos</Link></li>
            <li><Link to={rota.ajuda('trocas')}>Trocas e devoluções</Link></li>
            <li><Link to={rota.ajuda('duvidas')}>Dúvidas frequentes</Link></li>
            <li><Link to={rota.ajuda('quem-somos')}>Quem somos</Link></li>
          </ul>
        </div>
        <div>
          <h2>Fale com a gente</h2>
          <ul>
            <li>{contato?.whatsapp ? <a href={`https://wa.me/55${contato.whatsapp}`}>WhatsApp: {contato.whatsappFormatado}</a> : <Link to={rota.ajuda('contato')}>WhatsApp: (a definir)</Link>}</li>
            <li>{contato?.email ? <a href={`mailto:${contato.email}`}>E-mail: {contato.email}</a> : <Link to={rota.ajuda('contato')}>E-mail: (a definir)</Link>}</li>
          </ul>
          <p><Link to={rota.ajuda('contato')}>Mandar uma mensagem</Link></p>
          {contato?.horario && <p>{contato.horario}</p>}
          {moldura && <p>Pague com: {descreverFormas(moldura.vantagens.formas)}.</p>}
        </div>
      </div>
      <div className="wrap base">
        <span>© {new Date().getFullYear()} eCraft. {contato?.razaoSocial || 'Razão social: a definir'}. CNPJ: {contato?.cnpj || 'a definir'}. {contato?.endereco}</span>
        <span className="base-links">
          <Link to={rota.ajuda('privacidade')}>Privacidade</Link>
          <Link to={rota.ajuda('termos')}>Termos de uso</Link>
          <button className="link" type="button" onClick={() => { cookies.perguntarDeNovo() }}>Cookies</button>
        </span>
      </div>
      {moldura && !moldura.vantagens.freteGratisNoBrasil && <p className="wrap base">* Frete grátis só para alguns estados. Digite o CEP no carrinho para conferir.</p>}
    </footer>
  )
}
