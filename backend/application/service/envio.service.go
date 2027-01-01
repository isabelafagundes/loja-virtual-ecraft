package service

import (
	"context"

	"ecraft/backend/domain"
	"ecraft/backend/domain/pedido"
)

type Etiqueta struct {
	domain.ObjetoDeValor `json:"-"`
	ID                   string
	Rastreio             string
}

// EtiquetaService compra o envio. Hoje é simulado, depois será o Melhor Envio.
type EtiquetaService interface {
	// Gerar devolve a mesma etiqueta se for chamado outra vez para o mesmo pedido.
	Gerar(contexto context.Context, dados pedido.Dados) (Etiqueta, error)
	// Imprimir devolve um PDF.
	Imprimir(contexto context.Context, dados pedido.Dados) ([]byte, error)
}

// ArmazenamentoNotaService guarda os PDFs das notas fora do site.
type ArmazenamentoNotaService interface {
	// Guardar confere se é um PDF e devolve o nome dado por ele.
	Guardar(contexto context.Context, conteudo []byte) (string, error)
	Abrir(contexto context.Context, arquivo string) ([]byte, error)
}

type NotaRecusada struct{ domain.FalhaDominio }

func NovaNotaRecusada() error {
	return NotaRecusada{domain.NovaFalhaDominio(domain.DadoInvalido, "NOTA_INVALIDA", "Este arquivo não é um PDF. Escolha o PDF da nota fiscal.")}
}

type NotaNaoEncontrada struct{ domain.FalhaDominio }

func NovaNotaNaoEncontrada() error {
	return NotaNaoEncontrada{domain.NovaFalhaDominio(domain.NaoEncontrado, "NOTA_NAO_ENCONTRADA", "Não achamos o PDF desta nota. Envie de novo.")}
}
