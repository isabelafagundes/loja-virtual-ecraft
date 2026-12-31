// @vitest-environment node
import { afterEach, describe, expect, it, vi } from 'vitest'
import { chamarApi } from './http-client'

const responder = (status: number, corpo: string | null) => {
  const falso = vi.fn<typeof fetch>().mockResolvedValue(new Response(corpo, { status }))
  vi.stubGlobal('fetch', falso)
  return falso
}

describe('chamarApi', () => {
  afterEach(() => { vi.unstubAllGlobals() })

  it('envia e recebe JSON', async () => {
    const falso = responder(200, '{"ok":true}')
    await expect(chamarApi('POST', '/teste', { a: 1 })).resolves.toEqual({ ok: true })
    expect(falso).toHaveBeenCalledWith('/api/teste', expect.objectContaining({ method: 'POST', body: '{"a":1}' }))
  })

  it('aceita resposta sem conteúdo', async () => {
    responder(204, null)
    await expect(chamarApi('DELETE', '/teste')).resolves.toBeUndefined()
  })

  it('repassa a mensagem da API', async () => {
    responder(404, '{"codigo":"PRODUTO","mensagem":"Não achamos."}')
    await expect(chamarApi('GET', '/x')).rejects.toMatchObject({ codigo: 'PRODUTO', message: 'Não achamos.' })
  })

  it.each([[502, '<html>'], [500, '{"stack":"x"}'], [200, '<html>']])('esconde a resposta estranha %d %s', async (status, corpo) => {
    responder(status, corpo)
    await expect(chamarApi('GET', '/x')).rejects.toMatchObject({ codigo: 'FALHA_INTERNA' })
  })

  it('explica a falta de conexão', async () => {
    vi.stubGlobal('fetch', vi.fn().mockRejectedValue(new TypeError('Failed to fetch')))
    await expect(chamarApi('GET', '/x')).rejects.toMatchObject({ codigo: 'SEM_CONEXAO' })
  })
})
