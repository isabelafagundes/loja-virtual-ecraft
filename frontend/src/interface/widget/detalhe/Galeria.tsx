import { type ReactNode, useState } from 'react'
import { enderecoDaFoto, enderecoDaFotoPequena, type Foto, tamanhosDaFoto } from '../../../domain/vitrine'

export function Galeria({ fotos, selo }: { fotos: Foto[]; selo: ReactNode }) {
  const [atual, setAtual] = useState(0)
  const principal = fotos[atual]
  return (
    <div className="galeria">
      <div className="foto foto--img principal">
        {selo}
        {principal && <img src={enderecoDaFoto(principal.arquivo)} srcSet={tamanhosDaFoto(principal.arquivo)} sizes="(max-width: 56rem) 95vw, 36rem" alt={principal.descricao} width="640" height="640" fetchPriority="high" />}
      </div>
      {fotos.length > 1 && (
        <div className="miniaturas" role="group" aria-label="Fotos do produto">
          {fotos.map(({ arquivo, descricao }, posicao) => (
            <button key={arquivo} type="button" aria-current={posicao === atual ? 'true' : undefined} aria-label={`Foto ${posicao + 1}: ${descricao}`} onClick={() => { setAtual(posicao) }}>
              <img src={enderecoDaFotoPequena(arquivo)} alt="" width="160" height="160" />
            </button>
          ))}
        </div>
      )}
    </div>
  )
}
