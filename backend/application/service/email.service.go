package service

import (
	"context"
	"time"

	"ecraft/backend/domain"
	"ecraft/backend/domain/pedido"
)

// EmailService entrega a mensagem. Hoje é simulado e grava numa pasta.
type EmailService interface {
	Enviar(contexto context.Context, mensagem pedido.Mensagem) error
}

type EmailNaFila struct {
	domain.Entidade `json:"-"`
	ID              int64
	Pedido          int
	Tipo            pedido.TipoEmail
	Referencia      string
	Tentativas      int
}

// FilaDeEmailService guarda o que falta enviar. Quem põe na fila é o FechamentoPedidoService,
// junto com a mudança do pedido: não existe mudança gravada sem o e-mail dela.
type FilaDeEmailService interface {
	Prontos(contexto context.Context, agora time.Time) ([]EmailNaFila, error)
	// Pegar conta a tentativa e já marca a próxima. Devolve falso se outro programa pegou antes.
	Pegar(contexto context.Context, email EmailNaFila, proxima time.Time) (bool, error)
	// ContarAtrasados são os que já falharam pelo menos uma vez e ainda não saíram.
	ContarAtrasados(contexto context.Context, agora time.Time) (int, error)
	Concluir(contexto context.Context, id int64, em time.Time) error
}

// EmailForaDoAr só importa quando ela está esperando o e-mail. Os da fila tentam de novo sozinhos.
type EmailForaDoAr struct{ domain.FalhaDominio }
