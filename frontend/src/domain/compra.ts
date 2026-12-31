import { cepCompleto, ERRO_DE_CEP } from './cep'
import type { FormaDePagar, NovaCompra, Pedido } from './pedido'

export interface Comprador { nome: string; email: string; telefone: string; cpf: string }

/** O CEP fica no carrinho, porque é ele que calcula o frete. */
export interface Destino { rua: string; numero: string; complemento: string; bairro: string; cidade: string; estado: string }

export type CampoDaCompra = keyof Comprador | keyof Destino | 'cep'
export type Erros<Campo extends string> = Partial<Record<Campo, string>>

/** O que o CEP diz. A rua e o bairro vêm vazios em cidade com um CEP só. */
export interface Local { rua: string; bairro: string; cidade: string; estado: string }

export interface CompraService {
  buscarCep(cep: string): Promise<Local>
  /** Repetir com a mesma chave devolve o mesmo pedido. */
  comprar(compra: NovaCompra): Promise<Pedido>
  obterPedido(codigo: string): Promise<Pedido>
  /** Devolve a página onde se paga. Serve também para tentar de novo. */
  iniciarPagamento(codigo: string): Promise<{ endereco: string }>
  /** Só na demonstração: faz o papel da página do Mercado Pago. */
  simularPagamento(codigo: string, forma: FormaDePagar, recusar: boolean): Promise<void>
  /** Só na demonstração: leva o pedido ao próximo passo. */
  simularAvanco(codigo: string): Promise<void>
}

const digitos = (texto: string): string => texto.replace(/\D/g, '')

export const formatarCpf = (texto: string): string =>
  digitos(texto).slice(0, 11).replace(/^(\d{3})(\d)/, '$1.$2').replace(/\.(\d{3})(\d)/, '.$1.$2').replace(/\.(\d{3})(\d)/, '.$1-$2')

export const formatarTelefone = (texto: string): string =>
  digitos(texto).slice(0, 11).replace(/^(\d{2})(\d)/, '($1) $2').replace(/(\d{4,5})(\d{4})$/, '$1-$2')

export function cpfVale(texto: string): boolean {
  const numeros = digitos(texto)
  if (numeros.length !== 11 || /^(\d)\1+$/.test(numeros)) return false
  return [9, 10].every((posicao) => {
    const soma = [...numeros.slice(0, posicao)].reduce((total, numero, indice) => total + Number(numero) * (posicao + 1 - indice), 0)
    return ((soma * 10) % 11) % 10 === Number(numeros[posicao])
  })
}

const telefoneVale = (texto: string): boolean => /^[1-9]{2}(9\d{8}|\d{8})$/.test(digitos(texto))
const emailVale = (texto: string): boolean => /^[^\s@<>"',;:\\()[\]]+@[^\s@<>"',;:\\()[\]]+\.[^\s@<>"',;:\\()[\]]{2,}$/.test(texto.trim())

const ESTADOS = 'AC AL AP AM BA CE DF ES GO MA MT MS MG PA PB PR PE PI RJ RN RS RO RR SC SP SE TO'.split(' ')

const conferirNome = (nome: string): string => (/\S\s+\S/.test(nome) ? '' : 'Escreva seu nome e sobrenome.')
const conferirTelefone = (telefone: string): string => (telefoneVale(telefone) ? '' : 'Escreva o celular com o DDD.')

export const conferirEmail = (email: string): Erros<'email'> => semVazios({ email: emailVale(email) ? '' : 'Confira o e-mail. Exemplo: nome@email.com' })

/** Os mesmos avisos do servidor, que confere tudo de novo. */
export const conferirComprador = ({ nome, email, telefone, cpf }: Comprador): Erros<keyof Comprador> => semVazios({
  nome: conferirNome(nome),
  email: conferirEmail(email).email ?? '',
  telefone: conferirTelefone(telefone),
  cpf: cpfVale(cpf) ? '' : 'Confira o CPF: algum número parece errado.',
})

/** Na conta, o celular é opcional. */
export const conferirDadosDaConta = (nome: string, telefone: string): Erros<'nome' | 'telefone'> => semVazios({
  nome: conferirNome(nome), telefone: telefone.trim() ? conferirTelefone(telefone) : '',
})

export const conferirDestino = (cep: string, { rua, numero, bairro, cidade, estado }: Destino): Erros<keyof Destino | 'cep'> => semVazios({
  cep: cepCompleto(cep) ? '' : ERRO_DE_CEP,
  rua: rua.trim() ? '' : 'Escreva o nome da rua.',
  numero: numero.trim() ? '' : 'Escreva o número. Se não tiver, escreva SN.',
  bairro: bairro.trim() ? '' : 'Escreva o bairro.',
  cidade: cidade.trim() ? '' : 'Escreva a cidade.',
  estado: ESTADOS.includes(estado.trim().toUpperCase()) ? '' : 'Use a sigla. Exemplo: SP',
})

const semVazios = <Campo extends string>(erros: Record<Campo, string>): Erros<Campo> =>
  Object.fromEntries(Object.entries(erros).filter(([, erro]) => erro)) as Erros<Campo>

export const semErros = (erros: Erros<string>): boolean => Object.keys(erros).length === 0

export const ehDoComprador = (campo: string): boolean => ['nome', 'email', 'telefone', 'cpf'].includes(campo)
