const PETALA = 'M45 46C28 48 10 40 11 14C14 9 22 9 28 11C42 15 48 28 45 46Z'

/** Recorte da flor da logo, usado nos estados vazios. */
export function Flor() {
  return (
    <svg className="vazio-flor" viewBox="0 0 100 100" fill="currentColor" aria-hidden="true">
      {[0, 90, 180, 270].map((giro) => <path key={giro} d={PETALA} transform={`rotate(${giro} 50 50)`} />)}
      <circle cx="50" cy="50" r="7" />
    </svg>
  )
}
