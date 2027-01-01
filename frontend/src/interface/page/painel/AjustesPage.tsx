import { Link } from 'react-router'
import { rota } from '../../configuration/routes/rota'

const ajustes = [
  { nome: 'Página inicial', texto: 'Os banners e os produtos em destaque.', destino: rota.painel.paginaInicial },
  { nome: 'Frete, pagamento e prazos', texto: 'Frete grátis, parcelas, formas de pagamento e aviso de estoque.', destino: rota.painel.regras },
  { nome: 'Contato e dados da empresa', texto: 'WhatsApp, e-mail, horário, CNPJ e endereço.', destino: rota.painel.contato },
  { nome: 'Textos de ajuda e políticas', texto: 'Como comprar, trocas, privacidade e outros.', destino: rota.painel.textos },
  { nome: 'Buscas das clientes', texto: 'O que elas procuram, e o que não deve aparecer nas sugestões.', destino: rota.painel.termos },
  { nome: 'Serviços e avisos de pagamento', texto: 'Veja se o pagamento, o frete e os e-mails estão funcionando.', destino: rota.painel.servicos },
]

export function AjustesPage() {
  return (
    <>
      <title>Ajustes — Painel eCraft</title>
      <h1 className="titulo-tela">Ajustes da loja</h1>
      <ul className="ajustes-painel">
        {ajustes.map(({ nome, texto, destino }) => <li key={destino}><Link className="link" to={destino}>{nome}</Link><span className="menor">{texto}</span></li>)}
      </ul>
    </>
  )
}
