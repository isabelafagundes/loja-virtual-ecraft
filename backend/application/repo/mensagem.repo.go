package repo

import (
	"context"
	"time"

	"ecraft/backend/domain/mensagem"
)

type MensagemRepo interface {
	// Salvar sem ID cria.
	Salvar(contexto context.Context, item *mensagem.Mensagem) error
	ObterPorID(contexto context.Context, id int64) (*mensagem.Mensagem, error)
	// ObterUltimas põe primeiro as sem resposta, da mais nova para a mais antiga.
	ObterUltimas(contexto context.Context, limite int) ([]*mensagem.Mensagem, error)
	ContarSemResposta(contexto context.Context) (int, error)
	Excluir(contexto context.Context, id int64) error
	// ObterPorAvisar são as que chegaram depois da data e a família ainda não soube.
	ObterPorAvisar(contexto context.Context, depoisDe time.Time) ([]int64, error)
	MarcarAvisadas(contexto context.Context, ids []int64, em time.Time) error
}
