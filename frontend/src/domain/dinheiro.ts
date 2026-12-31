const formato = new Intl.NumberFormat('pt-BR', { style: 'currency', currency: 'BRL' })
const formatoSemCentavos = new Intl.NumberFormat('pt-BR', { style: 'currency', currency: 'BRL', maximumFractionDigits: 0 })

/** Só para exibir. Nenhuma conta com dinheiro é feita no navegador. */
export const emReais = (centavos: number): string => formato.format(centavos / 100)

/** "R$ 100" no lugar de "R$ 100,00", para frases curtas. */
export const emReaisCurto = (centavos: number): string => (centavos % 100 ? formato : formatoSemCentavos).format(centavos / 100)
