import type { Etapa } from '../../../domain/pedido'

export function LinhaDoTempo({ etapas }: { etapas: Etapa[] }) {
  return (
    <ol className="linha-tempo">
      {etapas.map(({ nome, estado }, posicao) => (
        <li key={nome} className={estado === 'depois' ? undefined : estado} aria-current={estado === 'atual' ? 'step' : undefined}>
          <b>{estado === 'feita' ? '✓' : posicao + 1}</b>
          <span><strong>{nome}</strong>{estado === 'feita' ? 'Feito' : estado === 'atual' && (posicao === 0 ? 'Esperando o pagamento' : 'É aqui que o seu pedido está')}</span>
        </li>
      ))}
    </ol>
  )
}
