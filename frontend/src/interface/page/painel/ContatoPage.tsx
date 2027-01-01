import { Link } from 'react-router'
import type { DadosDeContato } from '../../../domain/conteudo-do-painel'
import { useModulo } from '../../configuration/module/app.module'
import { rota } from '../../configuration/routes/rota'
import { useFormularioDoPainel } from '../../util/use-formulario-do-painel'
import { usePainel } from '../../util/use-painel'
import { Campo } from '../../widget/formulario/Campo'
import { Carregado } from '../../widget/painel/Carregado'
import { Salvar } from '../../widget/painel/Salvar'

export function ContatoPage() {
  const { painel, painelService } = useModulo()
  const recurso = usePainel(painel.contato, 'contato', () => painelService.obterContato())
  return (
    <>
      <title>Contato e dados da empresa — Painel eCraft</title>
      <Link className="link" to={rota.painel.ajustes}>Voltar para os ajustes</Link>
      <h1 className="titulo-tela">Contato e dados da empresa</h1>
      <p>Aparecem no fim de todas as páginas e nos textos de ajuda. O que ficar em branco aparece como “a definir”.</p>
      <Carregado recurso={recurso}>{(contato) => <Editar key={JSON.stringify(contato)} contato={contato} />}</Carregado>
    </>
  )
}

function Editar({ contato }: { contato: DadosDeContato }) {
  const { painelService } = useModulo()
  const { dados, trocar, gravar, formulario, erros, conferir, ...envio } = useFormularioDoPainel(contato)
  const campo = (nome: keyof DadosDeContato) => ({ nome, valor: dados[nome], erro: erros[nome], mudar: (valor: string) => { trocar({ [nome]: valor }, nome) } })
  return (
    <form ref={formulario} className="cadastro estreito" noValidate onSubmit={(evento) => { evento.preventDefault(); if (conferir({})) gravar(() => painelService.salvarContato(dados)) }}>
      <fieldset className="cartao-form">
        <legend>Para falar com a loja</legend>
        <div className="form">
          <Campo {...campo('whatsapp')} rotulo="WhatsApp" dica="Exemplo: (11) 90000-0000" tipo="tel" maximo={20} />
          <Campo {...campo('email')} rotulo="E-mail da loja" dica="Exemplo: nome@email.com" tipo="email" maximo={254} />
          <Campo {...campo('horario')} rotulo="Horário de atendimento" dica="Exemplo: Segunda a sexta, das 9h às 17h" maximo={120} />
        </div>
      </fieldset>
      <fieldset className="cartao-form">
        <legend>Dados da empresa</legend>
        <p className="campo-dica">A lei pede que a loja mostre estes dados.</p>
        <div className="form">
          <Campo {...campo('razaoSocial')} rotulo="Razão social" maximo={120} />
          <Campo {...campo('cnpj')} rotulo="CNPJ" maximo={18} />
          <Campo {...campo('endereco')} rotulo="Endereço completo" maximo={200} />
        </div>
      </fieldset>
      <Salvar {...envio} />
    </form>
  )
}
