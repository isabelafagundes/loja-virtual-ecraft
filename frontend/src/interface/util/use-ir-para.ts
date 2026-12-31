import { useNavigate } from 'react-router'

/** Segue um endereço dado pelo nosso servidor, que pode ser de outro site. */
export function useIrPara(): (endereco: string) => Promise<void> {
  const navegar = useNavigate()
  return async (endereco) => {
    if (endereco.startsWith('/')) await navegar(endereco, { replace: true })
    else window.location.assign(endereco)
  }
}
