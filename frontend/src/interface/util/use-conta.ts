import { useEffect, useEffectEvent } from 'react'
import { useNavigate } from 'react-router'
import { CHAVE_DA_CONTA } from '../../application/state/sessao.state'
import { type Conta, type Entrada, type ItemDaConta, VISITANTE } from '../../domain/conta'
import { useModulo } from '../configuration/module/app.module'
import { useEstado } from './use-estado'
import { useRecurso } from './use-recurso'

const ESPERA_MS = 400

const semPreco = (itens: ItemDaConta[]): ItemDaConta[] => itens.map(({ sku, quantidade }) => ({ sku, quantidade }))

/** Entrar e sair, com o carrinho junto. */
export function useConta() {
  const { sessao, carrinho, compra, contaService } = useModulo()
  const navegar = useNavigate()
  /** Tira deste navegador tudo que é dela. */
  const esquecer = () => {
    carrinho.esvaziar()
    compra.esquecer()
    sessao.receber(VISITANTE)
  }
  return {
    esquecer,
    entrar: async (chamar: (itens: ItemDaConta[]) => Promise<Entrada>) => {
      carrinho.reler()
      const { sessao: nova, volta } = await chamar(semPreco(carrinho.atual().itens))
      carrinho.adotar(nova.carrinho)
      sessao.enviado(carrinho.atual().itens)
      sessao.receber(nova)
      await navegar(volta, { replace: true })
    },
    /** O carrinho fica guardado na conta, e não no navegador, que pode ser de outra pessoa. */
    sair: async () => {
      if (sessao.faltaEnviar(carrinho.atual().itens)) await contaService.guardarCarrinho(semPreco(carrinho.atual().itens))
      await contaService.sair()
      esquecer()
    },
  }
}

/** Os dados completos de quem entrou. Sempre busca de novo ao abrir a página. */
export function useDadosDaConta() {
  const { sessao, conta, contaService } = useModulo()
  const { email } = useEstado(sessao)
  return useRecurso<Conta>(conta, email, async () => {
    try { return await contaService.obterConta() } catch (motivo) {
      sessao.perdeu(motivo)
      throw motivo
    }
  })
}

/** Descobre quem entrou e mantém o carrinho da conta igual ao do navegador. Fica na Raiz. */
export function useSincronizarConta(): void {
  const { sessao, carrinho, contaService } = useModulo()
  const { entrou } = useEstado(sessao)
  const { itens } = useEstado(carrinho)

  const conferir = useEffectEvent(async () => {
    const aindaVale = sessao.comecar()
    try {
      const atual = await contaService.obterSessao()
      if (!aindaVale()) return
      const local = carrinho.atual().itens
      // O que ela mudou aqui e não chegou ao servidor vale mais do que o guardado.
      if (atual.entrou && !(sessao.jaConhece() && sessao.faltaEnviar(local))) {
        carrinho.adotar(atual.carrinho)
        sessao.enviado(carrinho.atual().itens)
      }
      sessao.receber(atual)
    } catch {
      if (aindaVale()) sessao.desistir()
    }
  })
  useEffect(() => {
    void conferir()
    const outraAba = ({ key }: StorageEvent) => { if (key === CHAVE_DA_CONTA && sessao.jaConhece() !== sessao.atual().entrou) void conferir() }
    window.addEventListener('storage', outraAba)
    return () => { window.removeEventListener('storage', outraAba) }
  }, [sessao])

  useEffect(() => {
    if (!entrou || !sessao.faltaEnviar(itens)) return
    const relogio = setTimeout(() => {
      contaService.guardarCarrinho(semPreco(itens)).then(() => { sessao.enviado(itens) }, (erro: unknown) => { sessao.perdeu(erro) })
    }, ESPERA_MS)
    return () => { clearTimeout(relogio) }
  }, [entrou, itens, sessao, contaService])
}
