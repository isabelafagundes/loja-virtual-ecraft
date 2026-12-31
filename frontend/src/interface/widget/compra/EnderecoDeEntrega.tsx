import type { Destino } from '../../../domain/compra'
import { formatarCep } from '../../../domain/cep'

export function EnderecoDeEntrega({ destino: { rua, numero, complemento, bairro, cidade, estado, cep } }: { destino: Destino & { cep: string } }) {
  return <>{rua}, {numero}{complemento && `, ${complemento}`}<br />{bairro}, {cidade} - {estado.toUpperCase()}<br />CEP {formatarCep(cep)}</>
}
