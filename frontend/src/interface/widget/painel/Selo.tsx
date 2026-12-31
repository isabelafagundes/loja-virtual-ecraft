import { nomeDaSituacao, type Situacao } from '../../../domain/painel'

export function Selo({ situacao }: { situacao: Situacao }) {
  return <span className={`selo-painel selo-painel--${situacao}`}>{nomeDaSituacao[situacao]}</span>
}
