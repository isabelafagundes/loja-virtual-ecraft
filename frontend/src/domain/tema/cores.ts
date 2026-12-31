import { Cor } from './cor'

export const cores = {
  branco: new Cor(1, 0, 0),
  azul: new Cor(0.45, 0.18, 262),
  'azul-escuro': new Cor(0.36, 0.15, 262),
  'azul-100': new Cor(0.93, 0.035, 262),
  'azul-50': new Cor(0.975, 0.012, 262),
  papel: new Cor(0.962, 0.028, 262),
  tinta: new Cor(0.25, 0.04, 262),
  'tinta-2': new Cor(0.4, 0.035, 262),
  linha: new Cor(0.89, 0.02, 262),
  ambar: new Cor(0.86, 0.15, 82),
  'ambar-50': new Cor(0.97, 0.045, 88),
  verde: new Cor(0.45, 0.12, 155),
  erro: new Cor(0.48, 0.19, 27),
} as const satisfies Record<string, Cor>
