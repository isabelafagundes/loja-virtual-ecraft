export type AcaoDaLinha = 'criar' | 'atualizar' | 'rejeitar'

export interface LinhaDaPrevia {
  /** A linha no arquivo da pessoa. */
  numero: number
  codigo: string
  sku: string
  nome: string
  opcao: string
  acao: AcaoDaLinha
  /** Por que foi recusada. */
  motivo: string
  precoCentavos: number
  saldoAtual: number
  saldo: number
}

/** Serve para a prévia e para o resultado. */
export interface Importacao {
  linhas: LinhaDaPrevia[]
  departamentosNovos: string[]
  /** Colunas que a loja não conhece. */
  ignoradas: string[]
  assinatura: string
  /** A planilha com as linhas para corrigir. Vazia quando não há nenhuma. */
  recusadas: string
}

/** Sem produto, o id vem vazio. */
export interface DonoDaFoto { nome: string; produto: string; nomeDoProduto: string; posicao: number }

export const enderecoDoModelo = '/api/painel/importacao/modelo'

export const contarAcao = (linhas: LinhaDaPrevia[], acao: AcaoDaLinha): number => linhas.filter((linha) => linha.acao === acao).length

/** As que precisam de correção vêm primeiro. */
export const comErrosPrimeiro = (linhas: LinhaDaPrevia[]): LinhaDaPrevia[] =>
  [...linhas].sort((a, b) => Number(b.acao === 'rejeitar') - Number(a.acao === 'rejeitar'))

/** Junta as fotos de cada produto, na ordem do número no nome. */
export function fotosPorProduto(donos: DonoDaFoto[]): { id: string; nome: string; fotos: string[] }[] {
  const produtos = new Map<string, { id: string; nome: string; fotos: string[] }>()
  for (const { nome, produto, nomeDoProduto } of [...donos].sort((a, b) => a.posicao - b.posicao)) {
    if (!produto) continue
    const atual = produtos.get(produto) ?? { id: produto, nome: nomeDoProduto, fotos: [] }
    atual.fotos.push(nome)
    produtos.set(produto, atual)
  }
  return [...produtos.values()]
}
