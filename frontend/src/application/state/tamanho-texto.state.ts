import { escalasDeTexto, type NivelDeTexto } from '../../domain/tema/tema'
import { Guardado } from './guardado'
import { State } from './state'

const ehNivel = (valor: number): valor is NivelDeTexto => Number.isInteger(valor) && valor in escalasDeTexto

export class TamanhoTextoState extends State<NivelDeTexto> {
  private readonly guardado: Guardado

  constructor(armazenamento: () => Storage) {
    const guardado = new Guardado(armazenamento, 'ecraft-tamanho-texto')
    const salvo = Number(guardado.ler())
    super(ehNivel(salvo) ? salvo : 0)
    this.guardado = guardado
  }

  /** Depois do maior tamanho, volta ao normal. */
  aumentar(): void {
    const proximo = this.atual() + 1
    const nivel = ehNivel(proximo) ? proximo : 0
    this.mudar(nivel)
    this.guardado.gravar(String(nivel))
  }
}
