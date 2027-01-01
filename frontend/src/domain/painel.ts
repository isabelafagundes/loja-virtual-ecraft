import type { BannerDoPainel, DadosDasRegras, DadosDeContato, DadosDoBanner, Regras, Servicos, TermoBuscado, Textos, Vitrines } from './conteudo-do-painel'
import type { DonoDaFoto, Importacao } from './importacao'
import type { AssuntoDaMensagem } from './mensagem'
import type { NovoReembolso, PaginaDePedidos, PedidoDoPainel, PedidoNaLista } from './pedido-do-painel'
import type { Departamento, Foto } from './vitrine'

export interface ItemASeparar { sku: string; nome: string; opcao: string; quantidade: number }
/** Já foi pago e espera alguém montar o pacote. */
export interface PedidoParaSeparar { numero: number; criadoEm: string; nome: string; entrega: string; totalCentavos: number; itens: ItemASeparar[] }

export interface LinhaDoEstoque {
  sku: string
  nome: string
  opcao: string
  foto: Foto
  /** O que está na prateleira, com o que já foi separado para pedidos sem pagamento. */
  saldo: number
  reservado: number
  disponivel: number
  baixo: boolean
}

export interface Movimentacao { em: string; saldoAnterior: number; saldoNovo: number; motivo: string; responsavel: string }
/** O histórico vem do mais novo para o mais antigo. */
export interface EstoqueDoPainel { linha: LinhaDoEstoque; historico: Movimentacao[] }

export const motivosDoAjuste = ['Contagem da prateleira', 'Chegou mercadoria', 'Quebra ou perda', 'Uso da família', 'Outro motivo'] as const

export interface InicioDoPainel { paraSeparar: PedidoParaSeparar[]; estoqueBaixo: LinhaDoEstoque[]; aDevolver: PedidoNaLista[]; mensagens: number }

export interface MensagemRecebida {
  id: number
  nome: string
  email: string
  telefone: string
  assunto: AssuntoDaMensagem
  /** Zero quando não informou. Ninguém conferiu se o pedido é dela. */
  pedido: number
  texto: string
  criadaEm: string
  respondidaEm?: string
  responsavel: string
}

export interface Administrador { email: string; nome: string; criadoEm: string }

/** O que a família faz. O servidor confere, a cada chamada, se a pessoa administra a loja. */
export interface PainelService {
  obterInicio(): Promise<InicioDoPainel>
  obterAdministradores(): Promise<Administrador[]>
  cadastrarAdministrador(email: string, nome: string): Promise<void>
  removerAdministrador(email: string): Promise<void>

  /** antes: o número do último pedido da página anterior, ou zero. */
  obterPedidos(texto: string, situacao: string, antes: number): Promise<PaginaDePedidos>
  obterPedido(numero: string): Promise<PedidoDoPainel>
  separarPedido(numero: number): Promise<PedidoDoPainel>
  gerarEtiqueta(numero: number): Promise<PedidoDoPainel>
  enviarPedido(numero: number, rastreio: string): Promise<PedidoDoPainel>
  corrigirRastreio(numero: number, rastreio: string): Promise<PedidoDoPainel>
  entregarPedido(numero: number): Promise<PedidoDoPainel>
  anotarNota(numero: number, nota: string): Promise<PedidoDoPainel>
  enviarNota(numero: number, pdf: File): Promise<PedidoDoPainel>
  /** Pode voltar com a devolução em andamento, se o provedor não respondeu. */
  reembolsar(numero: number, reembolso: NovoReembolso): Promise<PedidoDoPainel>

  obterProdutos(texto: string, situacao: string): Promise<ProdutoNaLista[]>
  obterProduto(id: string): Promise<ProdutoDoPainel>
  /** Um rascunho igual, com códigos novos. Só existe depois de salvo. */
  copiarProduto(id: string): Promise<ProdutoDoPainel>
  /** Sem id, cria. As quantidades só valem para as opções novas. */
  salvarProduto(produto: DadosDoProduto, quantidades: Record<string, number>): Promise<ProdutoDoPainel>
  mudarSituacao(id: string, versao: number, situacao: Situacao): Promise<ProdutoDoPainel>
  enviarFoto(arquivo: File): Promise<Foto>
  /** Diz de que produto é cada foto, pelo código no nome do arquivo. */
  acharDonosDasFotos(nomes: string[]): Promise<DonoDaFoto[]>
  juntarFotos(id: string, arquivos: string[]): Promise<ProdutoDoPainel>

  /** Não grava nada. */
  preverImportacao(planilha: File, criarDepartamentos: boolean): Promise<Importacao>
  /** A assinatura é a da prévia: se a loja mudou depois dela, o servidor recusa. */
  importar(planilha: File, criarDepartamentos: boolean, assinatura: string): Promise<Importacao>

  obterEstoque(texto: string, soBaixo: boolean): Promise<LinhaDoEstoque[]>
  obterEstoqueDoSku(sku: string): Promise<EstoqueDoPainel>
  /** O saldo visto é o que estava na tela: se houve venda depois, o servidor recusa. */
  ajustarEstoque(sku: string, saldoVisto: number, saldo: number, motivo: string): Promise<EstoqueDoPainel>

  obterDepartamentos(): Promise<DepartamentoDoPainel[]>
  salvarDepartamento(departamento: DepartamentoDoPainel): Promise<void>
  excluirDepartamento(id: string): Promise<void>

  /** As sem resposta vêm primeiro. */
  obterMensagens(): Promise<MensagemRecebida[]>
  marcarMensagem(id: number, respondida: boolean): Promise<void>
  excluirMensagem(id: number): Promise<void>

  obterBanners(): Promise<BannerDoPainel[]>
  /** Sem id, cria no fim do carrossel. */
  salvarBanner(banner: DadosDoBanner): Promise<void>
  excluirBanner(id: string): Promise<void>
  /** Todos os ids, na ordem nova. */
  ordenarBanners(ids: string[]): Promise<void>
  obterVitrines(): Promise<Vitrines>
  salvarVitrines(novidades: string[], maisVendidos: string[], comoComprar: boolean): Promise<void>
  obterRegras(): Promise<Regras>
  salvarRegras(regras: DadosDasRegras): Promise<void>
  obterContato(): Promise<DadosDeContato>
  salvarContato(contato: DadosDeContato): Promise<void>
  obterTextos(): Promise<Textos>
  salvarTexto(id: string, corpo: string): Promise<void>
  obterTermos(): Promise<TermoBuscado[]>
  ocultarTermo(texto: string, oculto: boolean): Promise<void>
  /** Chama cada serviço de fora na hora: pode levar alguns segundos. */
  conferirServicos(): Promise<Servicos>
}

export type Situacao = 'rascunho' | 'publicado' | 'arquivado'
export const nomeDaSituacao: Record<Situacao, string> = { rascunho: 'Rascunho', publicado: 'Na loja', arquivado: 'Arquivado' }

export interface ProdutoNaLista {
  id: string
  codigo: string
  nome: string
  foto: Foto
  precoCentavos: number
  opcoes: number
  situacao: Situacao
  saldao: boolean
}

export interface Variacao {
  sku: string
  opcao: string
  precoCentavos: number
  pesoGramas: number
  larguraMm: number
  alturaMm: number
  comprimentoMm: number
  principal: boolean
}

export interface DadosDoProduto {
  id: string
  codigo: string
  endereco: string
  nome: string
  descricao: string
  marca: string
  departamentos: string[]
  /** No formato "departamento/sub". */
  subdepartamentos: string[]
  rotuloOpcao: string
  variacoes: Variacao[]
  fotos: Foto[]
  caracteristicas: { nome: string; valor: string }[]
  saldao: boolean
  situacao: Situacao
  /** O servidor recusa quem salva em cima de uma versão antiga. */
  versao: number
}

export interface ProdutoDoPainel {
  produto: DadosDoProduto
  /** O que falta para publicar. */
  pendencias: string[]
  disponiveis: Record<string, number>
}

export interface DepartamentoDoPainel extends Departamento { ordem: number }
