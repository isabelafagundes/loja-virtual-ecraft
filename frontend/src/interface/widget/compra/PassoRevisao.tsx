import { useEffect, useRef, useState } from 'react'
import { Link, useNavigate } from 'react-router'
import { compararComVisto, descreverPrazo, type ResumoCarrinho } from '../../../domain/carrinho'
import { ehDoComprador } from '../../../domain/compra'
import { emReais } from '../../../domain/dinheiro'
import { Falha } from '../../../domain/falha'
import { useModulo } from '../../configuration/module/app.module'
import { rota } from '../../configuration/routes/rota'
import { useIrParaPagamento } from '../../util/use-ir-para-pagamento'
import { useEstado } from '../../util/use-estado'
import { AvisoDeMudancas } from '../carrinho/AvisoDeMudancas'
import { Icone } from '../icone/Icone'
import { Contas } from './Contas'
import { EnderecoDeEntrega } from './EnderecoDeEntrega'
import { ListaDeItens } from './ListaDeItens'
import { TituloDoPasso } from './PassosDaCompra'

export function PassoRevisao({ resumo, atualizando, recalcular }: { resumo: ResumoCarrinho; atualizando: boolean; recalcular: () => void }) {
  const { compra, carrinho, compraService } = useModulo()
  const navegar = useNavigate()
  const irParaPagamento = useIrParaPagamento()
  const { comprador, destino } = useEstado(compra)
  const { itens: guardados, cep } = useEstado(carrinho)
  const [enviando, setEnviando] = useState(false)
  const [erro, setErro] = useState('')
  const aviso = useRef<HTMLDivElement>(null)
  useEffect(() => { if (erro) aviso.current?.focus() }, [erro])

  const entrega = resumo.entrega.opcoes.find(({ id }) => id === resumo.entrega.escolhida)
  // Vai para o pedido exatamente o que está na tela.
  const itens = resumo.itens.filter(({ quantidade }) => quantidade > 0)
  const fora = resumo.itens.filter(({ quantidade }) => quantidade === 0)

  const pagar = async () => {
    if (!entrega || enviando) return
    setEnviando(true)
    setErro('')
    const conteudo = {
      itens: itens.map(({ sku, quantidade }) => ({ sku, quantidade })), servico: entrega.id, comprador, destino: { ...destino, cep }, totalVistoCentavos: resumo.totalCentavos,
    }
    try {
      const { codigo } = await compraService.comprar({ ...conteudo, chave: compra.chavePara(conteudo) })
      // Primeiro a troca de tela: com o carrinho vazio, esta aqui não existe mais.
      // Se a página de pagamento não abrir, o pedido já existe e mostra como tentar de novo.
      try { await irParaPagamento(codigo) } catch { await navegar(rota.pedido(codigo), { replace: true }) }
      compra.concluir(codigo)
      carrinho.esvaziar()
    } catch (motivo) {
      const falha = motivo instanceof Falha ? motivo : new Falha('FALHA_INTERNA', 'Algo deu errado do nosso lado. Tente de novo em instantes.')
      if (falha.campo) {
        void navegar(ehDoComprador(falha.campo) ? rota.compra : rota.entrega, { state: { recusados: { [falha.campo]: falha.message } } })
        return
      }
      setEnviando(false)
      setErro(falha.message)
      if (falha.codigo !== 'SEM_CONEXAO') recalcular()
    }
  }

  return (
    <>
      <TituloDoPasso passo={2} titulo="Confira o seu pedido" texto="Está tudo certo? O próximo passo é o pagamento." />
      <div ref={aviso} tabIndex={-1} role="alert">{erro && <p className="aviso-add aviso-add--atencao">{erro}</p>}</div>
      {!atualizando && <AvisoDeMudancas mudancas={compararComVisto(guardados, resumo.itens)} entendi={() => { carrinho.aceitarMudancas(resumo.itens) }} />}
      {fora.length > 0 && <p className="aviso-add aviso-add--atencao">Acabou o estoque de {fora.map(({ nome }) => nome || 'um produto que saiu da loja').join(', ')}. Não entra na conta.</p>}
      <div className="bloco">
        <h2>Seus dados</h2><Link className="link" to={rota.compra}>Alterar<span className="so-leitor"> seus dados</span></Link>
        <p>{comprador.nome}<br />{comprador.email}<br />{comprador.telefone}</p>
      </div>
      <div className="bloco">
        <h2>Entrega</h2><Link className="link" to={rota.entrega}>Alterar<span className="so-leitor"> a entrega</span></Link>
        <p><EnderecoDeEntrega destino={{ ...destino, cep }} /></p>
        {entrega && <p><strong>{entrega.nome}: {entrega.valorCentavos === 0 ? 'Grátis' : emReais(entrega.valorCentavos)}</strong><br />Chega em {descreverPrazo(entrega)} depois do pagamento.</p>}
      </div>
      <div className="bloco">
        <h2>Produtos</h2><Link className="link" to={rota.carrinho}>Alterar<span className="so-leitor"> os produtos</span></Link>
        <ListaDeItens itens={itens} />
      </div>
      <div className="bloco bloco--total"><Contas {...resumo} entregaCentavos={entrega?.valorCentavos} atualizando={atualizando} /></div>
      <p className="nota"><Icone nome="escudo" /><span>Você vai para a página segura do <strong>Mercado Pago</strong> para pagar com Pix, cartão, boleto ou saldo. Depois, volta para a eCraft.</span></p>
      <button className="btn btn--grande btn--cheio" type="button" disabled={atualizando || enviando || !entrega} onClick={() => { void pagar() }}>
        {enviando ? 'Enviando o pedido…' : 'Ir para o pagamento'}
      </button>
    </>
  )
}
