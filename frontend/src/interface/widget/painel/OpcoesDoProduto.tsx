import { Link } from 'react-router'
import { acrescentarOpcao, type CampoDaOpcao, campoDaOpcao, type OpcaoDigitada, tirarOpcao } from '../../../domain/cadastro'
import type { Erros } from '../../../domain/compra'
import { rota } from '../../configuration/routes/rota'
import { Campo } from '../formulario/Campo'

interface Props {
  opcoes: OpcaoDigitada[]
  disponiveis: Record<string, number>
  rotuloOpcao: string
  erros: Erros<string>
  mudar: (opcoes: OpcaoDigitada[]) => void
  mudarRotulo: (rotulo: string) => void
  limpar: (campo: string) => void
}

export function OpcoesDoProduto({ opcoes, disponiveis, rotuloOpcao, erros, mudar, mudarRotulo, limpar }: Props) {
  return (
    <fieldset className="cartao-form">
      <legend>Preço e opções</legend>
      <p className="campo-dica">Se o produto tem tamanhos ou cores, acrescente uma opção para cada um. O peso e as medidas são do pacote pronto e servem para calcular o frete.</p>
      {(opcoes.length > 1 || rotuloOpcao) && (
        <div className="form"><Campo nome="rotuloOpcao" rotulo="O que a cliente escolhe" dica="Exemplo: Tamanho" maximo={40} valor={rotuloOpcao} erro={erros.rotuloOpcao} mudar={mudarRotulo} /></div>
      )}
      {opcoes.map((opcao, posicao) => {
        const { chave, salva, sku, principal } = opcao
        const campo = (nome: CampoDaOpcao) => ({
          nome: campoDaOpcao(chave, nome), valor: opcao[nome], erro: erros[campoDaOpcao(chave, nome)],
          mudar: (valor: string) => { limpar(campoDaOpcao(chave, nome)); mudar(opcoes.map((outra) => (outra.chave === chave ? { ...outra, [nome]: valor } : outra))) },
        })
        const titulo = opcoes.length > 1 ? `Opção ${posicao + 1}` : 'O produto'
        return (
          <div key={chave} className="opcao-painel" role="group" aria-label={titulo}>
            {opcoes.length > 1 && <h3>{titulo}</h3>}
            <div className="grade">
              {opcoes.length > 1 && <Campo {...campo('opcao')} rotulo="Nome da opção" maximo={60} />}
              {salva ? <p className="fixo"><strong>Código (SKU)</strong>{sku}</p> : <Campo {...campo('sku')} rotulo="Código (SKU)" maximo={40} />}
              <Campo {...campo('preco')} rotulo="Preço (R$)" teclado="decimal" maximo={12} />
              {salva ? <p className="fixo"><strong>Para vender</strong>{disponiveis[sku] ?? 0} <Link to={rota.painel.ajustarEstoque(sku)}>Ajustar <span className="so-leitor">o estoque de {sku}</span></Link></p> : <Campo {...campo('quantidade')} rotulo="Quantidade" teclado="numeric" maximo={6} />}
              <Campo {...campo('peso')} rotulo="Peso (g)" teclado="numeric" maximo={7} />
              <Campo {...campo('largura')} rotulo="Largura (cm)" teclado="decimal" maximo={6} />
              <Campo {...campo('altura')} rotulo="Altura (cm)" teclado="decimal" maximo={6} />
              <Campo {...campo('comprimento')} rotulo="Comprimento (cm)" teclado="decimal" maximo={6} />
            </div>
            {opcoes.length > 1 && (
              <div className="acoes-painel">
                <label className="marcar"><input type="radio" name="principal" checked={principal} onChange={() => { mudar(opcoes.map((outra) => ({ ...outra, principal: outra.chave === chave }))) }} />Já vem escolhida</label>
                <button className="link" type="button" onClick={() => { mudar(tirarOpcao(opcoes, chave)) }}>Tirar <span className="so-leitor">a opção {posicao + 1}</span></button>
              </div>
            )}
          </div>
        )
      })}
      <button className="btn btn--sec" type="button" onClick={() => { mudar(acrescentarOpcao(opcoes)) }}>Acrescentar uma opção</button>
    </fieldset>
  )
}
