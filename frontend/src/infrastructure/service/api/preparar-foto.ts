import { Falha } from '../../../domain/falha'

const LADO_MAXIMO = 1600
const NAO_ABRE = 'Este arquivo não é uma foto que a loja consegue abrir. Use JPG, PNG ou WebP.'

/** Deixa a foto em pé, menor e em JPEG antes de subir: a do celular tem vários MB. O servidor confere de novo. */
export async function prepararFoto(arquivo: File): Promise<Blob> {
  let foto: ImageBitmap
  try { foto = await createImageBitmap(arquivo, { imageOrientation: 'from-image' }) } catch { throw new Falha('FOTO_INVALIDA', NAO_ABRE) }
  const escala = Math.min(1, LADO_MAXIMO / Math.max(foto.width, foto.height))
  const quadro = document.createElement('canvas')
  quadro.width = Math.max(1, Math.round(foto.width * escala))
  quadro.height = Math.max(1, Math.round(foto.height * escala))
  const pincel = quadro.getContext('2d')
  if (!pincel) throw new Falha('FOTO_INVALIDA', NAO_ABRE)
  pincel.fillStyle = 'white'
  pincel.fillRect(0, 0, quadro.width, quadro.height)
  pincel.imageSmoothingQuality = 'high'
  pincel.drawImage(foto, 0, 0, quadro.width, quadro.height)
  foto.close()
  return new Promise((pronto, falhar) => {
    quadro.toBlob((pronta) => { if (pronta) pronto(pronta); else falhar(new Falha('FOTO_INVALIDA', NAO_ABRE)) }, 'image/jpeg', 0.92)
  })
}
