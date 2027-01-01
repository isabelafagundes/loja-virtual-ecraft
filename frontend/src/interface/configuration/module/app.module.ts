import { createContext, useContext } from 'react'
import { AberturaState } from '../../../application/state/abertura.state'
import { CarrinhoState } from '../../../application/state/carrinho.state'
import { CompraState } from '../../../application/state/compra.state'
import { CookiesState } from '../../../application/state/cookies.state'
import { PainelState } from '../../../application/state/painel.state'
import { RecursoState } from '../../../application/state/recurso.state'
import { SessaoState } from '../../../application/state/sessao.state'
import { TamanhoTextoState } from '../../../application/state/tamanho-texto.state'
import type { CarrinhoService, ResumoCarrinho } from '../../../domain/carrinho'
import type { CompraService } from '../../../domain/compra'
import type { Conta, ContaService } from '../../../domain/conta'
import type { Listagem } from '../../../domain/listagem'
import type { PainelService } from '../../../domain/painel'
import type { Pedido } from '../../../domain/pedido'
import type { DetalheProduto, Home, Moldura, ParteDaAjuda, ResumoProduto, VitrineService } from '../../../domain/vitrine'
import { CarrinhoApiService } from '../../../infrastructure/service/api/carrinho-api.service'
import { CompraApiService } from '../../../infrastructure/service/api/compra-api.service'
import { ContaApiService } from '../../../infrastructure/service/api/conta-api.service'
import { PainelApiService } from '../../../infrastructure/service/api/painel-api.service'
import { VitrineApiService } from '../../../infrastructure/service/api/vitrine-api.service'
import { CarrinhoMockService } from '../../../infrastructure/service/mock/carrinho-mock.service'
import { CompraMockService } from '../../../infrastructure/service/mock/compra-mock.service'
import { ContaMockService } from '../../../infrastructure/service/mock/conta-mock.service'
import { PainelMockService } from '../../../infrastructure/service/mock/painel-mock.service'
import { VitrineMockService } from '../../../infrastructure/service/mock/vitrine-mock.service'

export interface AppModule {
  tamanhoTexto: TamanhoTextoState
  cookies: CookiesState
  menu: AberturaState
  ajuda: AberturaState
  moldura: RecursoState<Moldura>
  home: RecursoState<Home>
  textosDaAjuda: RecursoState<ParteDaAjuda[]>
  listagem: RecursoState<Listagem>
  produto: RecursoState<DetalheProduto>
  carrinho: CarrinhoState
  /** A conta da tela do carrinho. */
  calculo: RecursoState<ResumoCarrinho>
  /** O frete na página do produto. */
  cotacao: RecursoState<ResumoCarrinho>
  compra: CompraState
  pedido: RecursoState<Pedido>
  sessao: SessaoState
  conta: RecursoState<Conta>
  favoritos: RecursoState<ResumoProduto[]>
  painel: PainelState
  painelService: PainelService
  vitrineService: VitrineService
  carrinhoService: CarrinhoService
  compraService: CompraService
  contaService: ContaService
}

/** Único lugar que escolhe entre a API e os dados simulados. */
export function criarModulo(simulado: boolean): AppModule {
  return {
    tamanhoTexto: new TamanhoTextoState(() => localStorage),
    cookies: new CookiesState(() => localStorage),
    menu: new AberturaState(),
    ajuda: new AberturaState(),
    moldura: new RecursoState(),
    home: new RecursoState(),
    textosDaAjuda: new RecursoState(),
    listagem: new RecursoState(),
    produto: new RecursoState(),
    carrinho: new CarrinhoState(() => localStorage),
    calculo: new RecursoState(),
    cotacao: new RecursoState(),
    compra: new CompraState(() => sessionStorage, () => crypto.randomUUID()),
    pedido: new RecursoState(),
    sessao: new SessaoState(() => localStorage),
    conta: new RecursoState(),
    favoritos: new RecursoState(),
    painel: new PainelState(),
    painelService: simulado ? new PainelMockService() : new PainelApiService(),
    contaService: simulado ? new ContaMockService() : new ContaApiService(),
    compraService: simulado ? new CompraMockService() : new CompraApiService(),
    carrinhoService: simulado ? new CarrinhoMockService() : new CarrinhoApiService(),
    vitrineService: simulado ? new VitrineMockService() : new VitrineApiService(),
  }
}

export const ModuloContext = createContext<AppModule | null>(null)

export function useModulo(): AppModule {
  const modulo = useContext(ModuloContext)
  if (!modulo) throw new Error('A tela precisa estar dentro de ModuloContext')
  return modulo
}
