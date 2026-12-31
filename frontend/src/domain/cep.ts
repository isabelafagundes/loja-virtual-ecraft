export const ERRO_DE_CEP = 'Confira o CEP: ele tem 8 números.'

const numeros = (texto: string): string => texto.replace(/\D/g, '').slice(0, 8)

/** Põe o traço enquanto a cliente digita. */
export const formatarCep = (texto: string): string => numeros(texto).replace(/^(\d{5})(\d)/, '$1-$2')

/** Só ajuda a digitar. Quem decide se o CEP existe é o servidor. */
export const cepCompleto = (texto: string): boolean => numeros(texto).length === 8
