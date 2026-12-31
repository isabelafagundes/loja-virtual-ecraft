import { moverItem } from '../../../domain/cadastro'
import { enderecoDaFotoPequena, type Foto } from '../../../domain/vitrine'
import { Campo } from '../formulario/Campo'
import { EnviarFotos } from './EnviarFotos'

export function FotosDoProduto({ fotos, mudar }: { fotos: Foto[]; mudar: (trocar: (atuais: Foto[]) => Foto[]) => void }) {
  return (
    <fieldset className="cartao-form">
      <legend>Fotos</legend>
      <p className="campo-dica">A primeira aparece nas listas. Prefira fotos quadradas. A descrição é lida para quem não enxerga a foto.</p>
      <ol className="fotos-painel">
        {fotos.map(({ arquivo, descricao }, posicao) => (
          <li key={arquivo}>
            <img src={enderecoDaFotoPequena(arquivo)} alt="" width="120" height="120" />
            <div>
              <Campo nome={`foto-${posicao}`} rotulo={posicao === 0 ? 'Foto 1, a principal' : `Foto ${posicao + 1}`} maximo={255} valor={descricao} erro={undefined}
                mudar={(nova) => { mudar((atuais) => atuais.map((foto) => (foto.arquivo === arquivo ? { ...foto, descricao: nova } : foto))) }} />
              <div className="acoes-painel">
                {posicao > 0 && <button className="link" type="button" onClick={() => { mudar((atuais) => moverItem(atuais, posicao, posicao - 1)) }}>Subir <span className="so-leitor">a foto {posicao + 1}</span></button>}
                {posicao < fotos.length - 1 && <button className="link" type="button" onClick={() => { mudar((atuais) => moverItem(atuais, posicao, posicao + 1)) }}>Descer <span className="so-leitor">a foto {posicao + 1}</span></button>}
                <button className="link" type="button" onClick={() => { mudar((atuais) => atuais.filter((foto) => foto.arquivo !== arquivo)) }}>Tirar <span className="so-leitor">a foto {posicao + 1}</span></button>
              </div>
            </div>
          </li>
        ))}
      </ol>
      <EnviarFotos rotulo="Escolher fotos" varias receber={(foto) => { mudar((atuais) => (atuais.some(({ arquivo }) => arquivo === foto.arquivo) ? atuais : [...atuais, foto])) }} />
    </fieldset>
  )
}
