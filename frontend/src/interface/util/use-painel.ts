import type { RecursoState } from '../../application/state/recurso.state'
import { useModulo } from '../configuration/module/app.module'
import { useRecurso } from './use-recurso'

/** Busca os dados de uma tela do painel. Se a entrada venceu, a pessoa vai entrar de novo e volta. */
export function usePainel<Dado>(state: RecursoState<Dado>, chave: string, buscar: () => Promise<Dado>, grupo = chave) {
  const { sessao } = useModulo()
  return useRecurso(state, chave, async () => {
    try { return await buscar() } catch (motivo) {
      sessao.perdeu(motivo)
      throw motivo
    }
  }, grupo)
}
