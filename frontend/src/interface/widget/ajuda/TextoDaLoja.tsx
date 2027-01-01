import { Fragment } from 'react'
import { lerTexto } from '../../../domain/texto'

/** Mostra o que a família escreveu. O React trata tudo como texto, então código colado nunca roda. */
export function TextoDaLoja({ corpo }: { corpo: string }) {
  return lerTexto(corpo).map((bloco, posicao) => {
    switch (bloco.tipo) {
      case 'titulo': return <h3 key={posicao}>{bloco.texto}</h3>
      case 'lista': return <ul key={posicao}>{bloco.itens.map((item, indice) => <li key={indice}>{item}</li>)}</ul>
      case 'passos': return <ol key={posicao} className="passo-a-passo">{bloco.itens.map(({ titulo, texto }, indice) => <li key={indice}>{titulo && <strong>{titulo}</strong>}{texto}</li>)}</ol>
      case 'pergunta': return <details key={posicao} className="duvida"><summary>{bloco.pergunta}</summary><p><Linhas linhas={bloco.linhas} /></p></details>
      case 'paragrafo': return <p key={posicao}><Linhas linhas={bloco.linhas} /></p>
    }
  })
}

const Linhas = ({ linhas }: { linhas: string[] }) => linhas.map((linha, posicao) => <Fragment key={posicao}>{posicao > 0 && <br />}{linha}</Fragment>)
