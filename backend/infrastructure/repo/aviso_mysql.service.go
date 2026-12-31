package repo

import (
	"context"
	"database/sql"
	"time"
)

type AvisoMySQLService struct{ banco *sql.DB }

func NovoAvisoMySQLService(banco *sql.DB) *AvisoMySQLService { return &AvisoMySQLService{banco: banco} }

func (servico *AvisoMySQLService) JaTratado(contexto context.Context, id string) (bool, error) {
	var existe bool
	erro := servico.banco.QueryRowContext(contexto, "SELECT EXISTS (SELECT 1 FROM pagamento_aviso WHERE id = ?)", id).Scan(&existe)
	return existe, erro
}

func (servico *AvisoMySQLService) Anotar(contexto context.Context, id string, em time.Time) error {
	_, erro := servico.banco.ExecContext(contexto, "INSERT INTO pagamento_aviso (id, recebido_em) VALUES (?, ?) ON DUPLICATE KEY UPDATE id = id", id, em.UTC())
	return erro
}
