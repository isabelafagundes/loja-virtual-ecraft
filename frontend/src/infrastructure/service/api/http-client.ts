import { Falha } from '../../../domain/falha'

const SEM_CONEXAO = new Falha('SEM_CONEXAO', 'A conexão caiu. Confira sua internet e tente de novo.')
const INTERNA = new Falha('FALHA_INTERNA', 'Algo deu errado do nosso lado. Tente de novo em instantes.')
const LIMITE_MS = 15_000
// Uma foto demora mais para subir pelo celular.
const LIMITE_DO_ARQUIVO_MS = 60_000

export async function chamarApi<Resposta>(metodo: 'GET' | 'POST' | 'PUT' | 'DELETE', caminho: string, corpo?: unknown): Promise<Resposta> {
  let resposta: Response
  try {
    resposta = await fetch(`/api${caminho}`, {
      method: metodo,
      signal: AbortSignal.timeout(corpo instanceof Blob ? LIMITE_DO_ARQUIVO_MS : LIMITE_MS),
      // Favoritar e sair da página na mesma hora não pode perder a escolha.
      keepalive: metodo !== 'GET' && corpo === undefined,
      ...emPedido(corpo),
    })
  } catch {
    throw SEM_CONEXAO
  }
  if (resposta.status === 204) return undefined as Resposta
  const conteudo: unknown = await resposta.json().catch(() => { throw INTERNA })
  if (resposta.ok) return conteudo as Resposta
  throw ehErroDaApi(conteudo) ? new Falha(conteudo.codigo, conteudo.mensagem, conteudo.campo) : INTERNA
}

function emPedido(corpo: unknown): RequestInit {
  if (corpo === undefined) return {}
  if (corpo instanceof Blob) return { body: corpo }
  return { headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(corpo) }
}

function ehErroDaApi(conteudo: unknown): conteudo is { codigo: string; mensagem: string; campo?: string } {
  return typeof conteudo === 'object' && conteudo !== null
    && 'codigo' in conteudo && typeof conteudo.codigo === 'string'
    && 'mensagem' in conteudo && typeof conteudo.mensagem === 'string'
    && (!('campo' in conteudo) || typeof conteudo.campo === 'string')
}
