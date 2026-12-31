import { configure } from '@testing-library/react'
// O jsdom não tem estas partes do navegador.
globalThis.ResizeObserver ??= class { observe() {} unobserve() {} disconnect() {} }
globalThis.IntersectionObserver ??= class { observe() {} disconnect() {} } as unknown as typeof IntersectionObserver
if (typeof window !== 'undefined') {
  window.matchMedia ??= (query) => ({ matches: false, media: query, addEventListener() {}, removeEventListener() {} }) as unknown as MediaQueryList
  window.scrollTo = () => {}
  Element.prototype.scrollIntoView ??= () => {}
}

// O padrão é 1 segundo, pouco quando o computador está ocupado com as outras verificações.
configure({ asyncUtilTimeout: 8000 })
