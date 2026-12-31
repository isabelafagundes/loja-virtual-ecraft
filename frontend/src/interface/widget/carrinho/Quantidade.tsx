import { useRef } from 'react'

interface Props { valor: number; maximo: number; rotulo: string; mudar: (valor: number) => void }

export function Quantidade({ valor, maximo, rotulo, mudar }: Props) {
  const menos = useRef<HTMLButtonElement>(null)
  const mais = useRef<HTMLButtonElement>(null)
  // No limite o botão se desliga. O foco passa para o outro, em vez de se perder.
  const trocar = (novo: number) => {
    mudar(novo)
    if (novo <= 1) mais.current?.focus()
    else if (novo >= maximo) menos.current?.focus()
  }
  return (
    <div className="qtd" role="group" aria-label={rotulo}>
      <button ref={menos} type="button" aria-label="Diminuir quantidade" disabled={valor <= 1} onClick={() => { trocar(valor - 1) }}>−</button>
      <output aria-live="polite">{valor}</output>
      <button ref={mais} type="button" aria-label="Aumentar quantidade" disabled={valor >= maximo} onClick={() => { trocar(valor + 1) }}>+</button>
    </div>
  )
}
