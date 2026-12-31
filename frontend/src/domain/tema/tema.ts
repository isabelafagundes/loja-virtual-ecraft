import { cores } from './cores'

/** Quanto o botão "A+" aumenta o texto em cada nível. */
export const escalasDeTexto = [1, 1.15, 1.3] as const
export type NivelDeTexto = 0 | 1 | 2

export const tema = {
  cores,
  textoBase: '17px',
  fontes: {
    titulo: '"Gabarito Variable", "Trebuchet MS", system-ui, sans-serif',
    texto: '"Atkinson Hyperlegible Next Variable", "Segoe UI", system-ui, sans-serif',
  },
  espacos: ['0.25rem', '0.5rem', '0.75rem', '1rem', '1.5rem', '2rem', '3rem', '4rem', '6rem'],
  raio: '0.6rem',
  raioBotao: '0.4rem',
  largura: '75rem',
  alvoDeToque: '48px',
} as const

export function variaveisDoTema(nivel: NivelDeTexto): Record<string, string> {
  return {
    ...Object.fromEntries(Object.entries(tema.cores).map(([nome, cor]) => [`--${nome}`, cor.css])),
    ...Object.fromEntries(tema.espacos.map((espaco, posicao) => [`--e${posicao + 1}`, espaco])),
    '--texto-base': tema.textoBase,
    '--fonte-titulo': tema.fontes.titulo,
    '--fonte-texto': tema.fontes.texto,
    '--raio': tema.raio,
    '--raio-btn': tema.raioBotao,
    '--largura': tema.largura,
    '--alvo': tema.alvoDeToque,
    '--zoom': String(escalasDeTexto[nivel]),
  }
}
