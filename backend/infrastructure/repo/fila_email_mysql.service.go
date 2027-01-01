package repo

import (
	"context"
	"database/sql"
	"time"

	"ecraft/backend/application/service"
	"ecraft/backend/domain/pedido"
)

type FilaDeEmailMySQLService struct{ banco *sql.DB }

func NovaFilaDeEmailMySQLService(banco *sql.DB) *FilaDeEmailMySQLService {
	return &FilaDeEmailMySQLService{banco: banco}
}

func (servico *FilaDeEmailMySQLService) Prontos(contexto context.Context, agora time.Time) ([]service.EmailNaFila, error) {
	var prontos []service.EmailNaFila
	erro := percorrer(contexto, servico.banco, "SELECT id, pedido, tipo, referencia, tentativas FROM email WHERE enviado_em IS NULL AND tentar_em <= ? ORDER BY id LIMIT 50", []any{agora.UTC()}, func(ler func(...any) error) error {
		var email service.EmailNaFila
		erro := ler(&email.ID, &email.Pedido, &email.Tipo, &email.Referencia, &email.Tentativas)
		prontos = append(prontos, email)
		return erro
	})
	return prontos, erro
}

func (servico *FilaDeEmailMySQLService) Pegar(contexto context.Context, email service.EmailNaFila, proxima time.Time) (bool, error) {
	resultado, erro := servico.banco.ExecContext(contexto, "UPDATE email SET tentativas = tentativas + 1, tentar_em = ? WHERE id = ? AND tentativas = ? AND enviado_em IS NULL", proxima.UTC(), email.ID, email.Tentativas)
	if erro != nil {
		return false, erro
	}
	mudou, erro := resultado.RowsAffected()
	return mudou == 1, erro
}

func (servico *FilaDeEmailMySQLService) Concluir(contexto context.Context, id int64, em time.Time) error {
	_, erro := servico.banco.ExecContext(contexto, "UPDATE email SET enviado_em = ? WHERE id = ?", em.UTC(), id)
	return erro
}

func (servico *FilaDeEmailMySQLService) ContarAtrasados(contexto context.Context, agora time.Time) (int, error) {
	quantos := 0
	// Um e-mail sendo enviado agora já conta a primeira tentativa, com a próxima daqui a um minuto.
	erro := servico.banco.QueryRowContext(contexto, "SELECT COUNT(*) FROM email WHERE enviado_em IS NULL AND (tentativas > 1 OR (tentativas = 1 AND tentar_em <= ?))", agora.UTC()).Scan(&quantos)
	return quantos, erro
}

// enfileirar roda na mesma transação que muda o pedido.
func enfileirar(contexto context.Context, transacao *sql.Tx, antes, depois *pedido.Pedido) error {
	dados := depois.Dados()
	for _, aviso := range depois.EmailsDesde(antes) {
		// A data do pedido já passou, então o e-mail sai na próxima rodada.
		if _, erro := transacao.ExecContext(contexto, "INSERT INTO email (pedido, tipo, referencia, tentar_em) VALUES (?, ?, ?, ?) ON DUPLICATE KEY UPDATE id = id",
			dados.Numero, aviso.Tipo, aviso.Referencia, dados.CriadoEm.UTC()); erro != nil {
			return erro
		}
	}
	return nil
}
