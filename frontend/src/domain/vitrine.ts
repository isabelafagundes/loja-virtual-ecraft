import type { FormaDePagar } from './pedido'
import type { NovaMensagem } from './mensagem'
import type { Contexto, Filtros, Listagem } from './listagem'

export interface Subdepartamento { id: string; nome: string }
export interface Departamento { id: string; nome: string; frase: string; foto: string; subdepartamentos: Subdepartamento[] }
export interface Vantagens {
  freteGratisMinimoCentavos: number
  freteGratisNoBrasil: boolean
  parcelamentoMinimoCentavos: number
  parcelasMaximas: number
  /** As formas de pagamento ligadas hoje. */
  formas: FormaDePagar[]
}
/** Vazio enquanto a família não preencher. */
export interface Contato { whatsapp: string; whatsappFormatado: string; email: string; horario: string; razaoSocial: string; cnpj: string; endereco: string }
/** O que aparece no topo de todas as telas. */
export interface Moldura { departamentos: Departamento[]; vantagens: Vantagens; contato: Contato }

export interface Foto { arquivo: string; descricao: string }
export interface Parcelamento { vezes: number; valorCentavos: number }
export interface ResumoProduto {
  endereco: string
  titulo: string
  foto: Foto
  precoCentavos: number
  parcelamento: Parcelamento
  saldao: boolean
  novo: boolean
  semEstoque: boolean
}

export interface OpcaoDoProduto {
  sku: string
  nome: string
  precoCentavos: number
  parcelamento: Parcelamento
  disponivel: number
  /** Resta pouco no estoque. */
  ultimas: boolean
  principal: boolean
}
export interface DetalheProduto {
  endereco: string
  codigo: string
  nome: string
  titulo: string
  descricao: string
  marca: string
  departamentos: string[]
  rotuloOpcao: string
  opcoes: OpcaoDoProduto[]
  fotos: Foto[]
  caracteristicas: { nome: string; valor: string }[]
  saldao: boolean
  novo: boolean
  diasParaPostar: number
  relacionados: ResumoProduto[]
}

export interface Banner {
  etiqueta: string
  titulo: string
  /** Fim do título, em outra cor. */
  destaque: string
  texto: string
  textoBotao: string
  destino: string
  foto: Foto
  focoX: number
}
export interface Home { banners: Banner[]; novidades: ResumoProduto[]; maisVendidos: ResumoProduto[]; comoComprar: boolean }

/** provisorio: um rascunho que a família ainda não revisou. */
export interface ParteDaAjuda { id: string; titulo: string; corpo: string; provisorio: boolean }

export interface VitrineService {
  obterAjuda(): Promise<ParteDaAjuda[]>
  enviarMensagem(mensagem: NovaMensagem): Promise<void>
  obterHome(): Promise<Home>
  obterMoldura(): Promise<Moldura>
  listar(contexto: Contexto, filtros: Filtros): Promise<Listagem>
  obterProduto(endereco: string): Promise<DetalheProduto>
  sugerir(texto: string): Promise<ResumoProduto[]>
  obterMaisBuscados(): Promise<string[]>
  /** Conta a busca para os mais buscados. */
  registrarBusca(texto: string): Promise<void>
}

export const enderecoDaFoto = (arquivo: string): string => `/fotos/${encodeURIComponent(arquivo)}`

/** Cópia com 400 pontos de largura. Se ela não existir, o servidor manda a grande. */
export const enderecoDaFotoPequena = (arquivo: string): string => `/fotos/pequenas/${encodeURIComponent(arquivo)}`

/** O navegador escolhe pelo tamanho da tela. */
export const tamanhosDaFoto = (arquivo: string): string => `${enderecoDaFotoPequena(arquivo)} 400w, ${enderecoDaFoto(arquivo)} 800w`
