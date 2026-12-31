import { type RefObject, useEffect, useRef, useState } from 'react'
import { emReais } from '../../../domain/dinheiro'
import { useAlturaNoPe } from '../../util/use-altura-no-pe'

interface Props { botao: RefObject<HTMLElement | null>; precoCentavos: number; opcao: string; adicionar: () => void }

/** No celular, fica presa no pé da tela depois que o botão principal sobe e some. */
export function BarraDeCompra({ botao, ...resto }: Props) {
  const [passou, setPassou] = useState(false)
  useEffect(() => {
    if (!botao.current) return
    // A margem de baixo faz contar como visível o que ainda não chegou. Só sobra o que já passou,
    // mesmo quando ela pula direto para o fim da página.
    const observador = new IntersectionObserver((entradas) => { setPassou(entradas.at(-1)?.isIntersecting === false) }, { rootMargin: '0px 0px 1000000px 0px' })
    observador.observe(botao.current)
    return () => { observador.disconnect() }
  }, [botao])
  return passou ? <Barra {...resto} /> : null
}

function Barra({ precoCentavos, opcao, adicionar }: Omit<Props, 'botao'>) {
  const barra = useRef<HTMLDivElement>(null)
  useAlturaNoPe(barra, '--pe-compra')
  return (
    <div className="compra-fixa" ref={barra}>
      <p><b>{emReais(precoCentavos)}</b><span>{opcao}</span></p>
      <button className="btn" type="button" onClick={adicionar}>Adicionar<span className="so-leitor"> ao carrinho</span></button>
    </div>
  )
}
