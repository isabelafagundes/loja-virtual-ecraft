import { formatarCep } from '../../../domain/cep'
import type { Destino, Erros } from '../../../domain/compra'
import { Campo } from './Campo'

interface Props {
  cep: string
  destino: Destino
  erros: Erros<keyof Destino | 'cep'>
  /** O que a busca do CEP achou. */
  situacao: string
  mudarCep: (cep: string) => void
  mudar: (campo: keyof Destino, valor: string) => void
}

export function CamposDoEndereco({ cep, destino, erros, situacao, mudarCep, mudar }: Props) {
  const campo = (nome: keyof Destino) => ({ nome, valor: destino[nome], erro: erros[nome], mudar: (valor: string) => { mudar(nome, valor) } })
  return (
    <>
      <Campo nome="cep" rotulo="CEP" valor={cep} erro={erros.cep} mudar={mudarCep} formatar={formatarCep} teclado="numeric" completar="postal-code" maximo={9} largura="meio" />
      <p className="campo-dica cep-situacao" role="status">{situacao}</p>
      <Campo {...campo('rua')} rotulo="Rua" completar="address-line1" maximo={120} />
      <Campo {...campo('numero')} rotulo="Número" maximo={10} largura="terco" />
      <Campo {...campo('complemento')} rotulo="Complemento" opcional completar="address-line2" maximo={80} largura="resto" />
      <Campo {...campo('bairro')} rotulo="Bairro" completar="address-level3" maximo={80} />
      <Campo {...campo('cidade')} rotulo="Cidade" completar="address-level2" maximo={80} largura="resto" />
      <Campo {...campo('estado')} rotulo="Estado" completar="address-level1" maximo={2} largura="terco" formatar={(texto) => texto.toUpperCase()} />
    </>
  )
}
