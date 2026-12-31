import type { ReactNode } from 'react'

const desenhos = {
  lupa: <><circle cx="11" cy="11" r="7" /><path d="m20 20-3.5-3.5" /></>,
  carrinho: <><circle cx="9" cy="20" r="1.5" /><circle cx="18" cy="20" r="1.5" /><path d="M2 3h3l2.6 12.4a1 1 0 0 0 1 .8h8.9a1 1 0 0 0 1-.8L20 7H6" /></>,
  usuario: <><circle cx="12" cy="8" r="4" /><path d="M4 21c0-4 3.6-7 8-7s8 3 8 7" /></>,
  coracao: <path d="M20.8 4.6a5.500 5.500 0 0 0-7.8 0L12 5.7l-1-1.100a5.500 5.500 0 0 0-7.800 7.800l1 1.100L12 21.200l7.800-7.700 1-1.100a5.500 5.500 0 0 0 0-7.800z" />,
  caminhao: <><path d="M1 6h13v10H1z" /><path d="M14 9h4l4 4v3h-8" /><circle cx="6" cy="18" r="2" /><circle cx="18" cy="18" r="2" /></>,
  cartao: <><rect x="2" y="5" width="20" height="14" rx="2" /><path d="M2 10h20" /></>,
  escudo: <><path d="M12 2 4 5v6c0 5 3.4 9 8 11 4.6-2 8-6 8-11V5z" /><path d="m9 12 2 2 4-4" /></>,
  menu: <path d="M4 6h16M4 12h16M4 18h16" />,
  ajuda: <><circle cx="12" cy="12" r="10" /><path d="M9.1 9a3 3 0 0 1 5.8 1c0 2-3 3-3 3" /><path d="M12 17h.01" /></>,
  seta: <path d="M5 12h14M13 6l6 6-6 6" />,
  proximo: <path d="M9 5l7 7-7 7" />,
  anterior: <path d="M15 5l-7 7 7 7" />,
  pausar: <path d="M8 5v14M16 5v14" />,
  tocar: <path d="M7 4.500v15l12-7.500z" />,
  etiqueta: <><path d="M3 4.500A1.500 1.500 0 0 1 4.500 3h6.900a1.500 1.500 0 0 1 1.060.440l7.100 7.100a1.500 1.500 0 0 1 0 2.120l-6.900 6.900a1.500 1.500 0 0 1-2.120 0l-7.100-7.100A1.500 1.500 0 0 1 3 11.400z" /><circle cx="8" cy="8" r="1.3" /></>,
  telefone: <path d="M22 16.900v3a2 2 0 0 1-2.200 2 19.800 19.800 0 0 1-8.600-3.100 19.500 19.500 0 0 1-6-6A19.800 19.800 0 0 1 2.100 4.200 2 2 0 0 1 4.100 2h3a2 2 0 0 1 2 1.700c.1 1 .4 1.900.7 2.800a2 2 0 0 1-.5 2.100L8.100 9.900a16 16 0 0 0 6 6l1.300-1.300a2 2 0 0 1 2.100-.4c.9.300 1.800.6 2.800.7A2 2 0 0 1 22 16.900z" />,
  alerta: <><path d="M12 3 2 20h20z" /><path d="M12 10v4M12 17h.01" /></>,
} satisfies Record<string, ReactNode>

export type NomeDoIcone = keyof typeof desenhos

/** Sempre enfeite: quem explica é o texto ao lado. */
export function Icone({ nome }: { nome: NomeDoIcone }) {
  return <svg className="icone" viewBox="0 0 24 24" aria-hidden="true">{desenhos[nome]}</svg>
}
