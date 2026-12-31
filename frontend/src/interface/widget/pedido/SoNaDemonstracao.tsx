import type { ReactNode } from 'react'

/** Some quando os serviços de verdade forem ligados. */
export function SoNaDemonstracao({ texto, children }: { texto: string; children?: ReactNode }) {
  return <aside className="demo" aria-label="Controles da demonstração"><p><strong>Só na demonstração.</strong> {texto}</p>{children && <div>{children}</div>}</aside>
}
