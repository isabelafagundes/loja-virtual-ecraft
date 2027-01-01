import type { Erros } from './compra'
import { lerNumero } from './cadastro'
import type { FormaDePagar } from './pedido'

export type SituacaoDoBanner = 'na-loja' | 'programado' | 'encerrado' | 'desligado'
export const nomeDaSituacaoDoBanner: Record<SituacaoDoBanner, string> = { 'na-loja': 'Na loja', programado: 'Programado', encerrado: 'Encerrado', desligado: 'Desligado' }

export interface DadosDoBanner {
  id: string
  etiqueta: string
  titulo: string
  destaque: string
  texto: string
  textoBotao: string
  destino: string
  foto: string
  descricaoFoto: string
  focoX: number
  ativo: boolean
  /** Sem início, vale desde já. Sem fim, não acaba. */
  inicio?: string
  fim?: string
}
export interface BannerDoPainel extends DadosDoBanner { situacao: SituacaoDoBanner }

export const bannerVazio: DadosDoBanner = { id: '', etiqueta: '', titulo: '', destaque: '', texto: '', textoBotao: '', destino: '', foto: '', descricaoFoto: '', focoX: 50, ativo: true }

export interface ProdutoEscolhido { id: string; nome: string; naLoja: boolean }
export interface Vitrines { novidades: ProdutoEscolhido[]; maisVendidos: ProdutoEscolhido[]; comoComprar: boolean }
/** A página inicial mostra 4 produtos em cada vitrine. */
export const MAXIMO_NA_VITRINE = 4

export interface DadosDasRegras {
  freteGratisMinimoCentavos: number
  /** Vazio: o Brasil todo. */
  freteGratisEstados: string[]
  /** Vazio: a entrega mais barata. */
  freteGratisServico: string
  parcelamentoMinimoCentavos: number
  parcelasMaximas: number
  minutosDoPix: number
  diasDoBoleto: number
  diasParaPostar: number
  estoqueBaixo: number
  formas: FormaDePagar[]
}
export interface Regras extends DadosDasRegras { entregas: { id: string; nome: string }[]; estados: string[] }

export interface DadosDeContato { whatsapp: string; email: string; horario: string; razaoSocial: string; cnpj: string; endereco: string }

export interface TextoDoPainel { id: string; titulo: string; corpo: string; provisorio: boolean; mudadoEm?: string; responsavel: string }
export interface Textos { partes: TextoDoPainel[]; valores: { nome: string; texto: string }[] }

export interface TermoBuscado { texto: string; vezes: number; oculto: boolean; ultimaEm: string }

export interface ServicoExterno { id: string; nome: string; simulado: boolean; funcionando: boolean; detalhe: string }
export interface NotificacaoDePagamento {
  id: string
  pagamento: string
  /** Zero quando o aviso não é de nenhum pedido conhecido. */
  pedido: number
  resultado: 'tratado' | 'recusado' | 'falhou'
  detalhe: string
  vezes: number
  primeiraEm: string
  ultimaEm: string
}
export interface Servicos { servicos: ServicoExterno[]; notificacoes: NotificacaoDePagamento[] }

const HORARIO_DE_BRASILIA = new Intl.DateTimeFormat('sv-SE', { timeZone: 'America/Sao_Paulo', dateStyle: 'short', timeStyle: 'short' })

/** Para o campo de data e hora do navegador, sempre no horário de Brasília. */
export const paraCampoDeData = (instante: string | undefined): string => (instante ? HORARIO_DE_BRASILIA.format(new Date(instante)).replace(' ', 'T') : '')
export const deCampoDeData = (texto: string): string | undefined => (texto ? new Date(`${texto.slice(0, 16)}:00-03:00`).toISOString() : undefined)

/** Os números como a pessoa digita. */
export interface RegrasDigitadas {
  freteGratisMinimo: string
  parcelamentoMinimo: string
  parcelasMaximas: string
  reservaPix: string
  reservaBoleto: string
  diasParaPostar: string
  estoqueBaixo: string
}

const emCampo = (centavos: number): string => (centavos / 100).toFixed(2).replace('.', ',')

export const abrirRegras = (regras: DadosDasRegras): RegrasDigitadas => ({
  freteGratisMinimo: emCampo(regras.freteGratisMinimoCentavos), parcelamentoMinimo: emCampo(regras.parcelamentoMinimoCentavos), parcelasMaximas: String(regras.parcelasMaximas),
  reservaPix: String(regras.minutosDoPix), reservaBoleto: String(regras.diasDoBoleto), diasParaPostar: String(regras.diasParaPostar), estoqueBaixo: String(regras.estoqueBaixo),
})

/** Só confere se dá para ler. Os limites são do servidor. */
export function lerRegras(digitadas: RegrasDigitadas): { erros: Erros<string>; numeros: Omit<DadosDasRegras, 'freteGratisEstados' | 'freteGratisServico' | 'formas'> } {
  const erros: Erros<string> = {}
  const ler = (campo: keyof RegrasDigitadas, casas: number, exemplo: string): number => {
    const numero = lerNumero(digitadas[campo], casas)
    if (numero === null) erros[campo] = `Escreva um número. Exemplo: ${exemplo}`
    return numero ?? 0
  }
  return {
    erros,
    numeros: {
      freteGratisMinimoCentavos: ler('freteGratisMinimo', 2, '100,00'), parcelamentoMinimoCentavos: ler('parcelamentoMinimo', 2, '100,00'), parcelasMaximas: ler('parcelasMaximas', 0, '3'),
      minutosDoPix: ler('reservaPix', 0, '30'), diasDoBoleto: ler('reservaBoleto', 0, '3'), diasParaPostar: ler('diasParaPostar', 0, '2'), estoqueBaixo: ler('estoqueBaixo', 0, '5'),
    },
  }
}
