// Package domain reúne o que é comum a todos os contextos do domínio.
package domain

// Go não tem herança: cada objeto declara o que é embutindo um destes marcadores.
type (
	Agregado      struct{}
	Entidade      struct{}
	ObjetoDeValor struct{}
)
