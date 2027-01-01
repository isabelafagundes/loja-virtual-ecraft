package repo

import (
	"context"
	"database/sql"
	"time"

	"ecraft/backend/application/service"
)

type NotificacaoMySQLService struct{ banco *sql.DB }

func NovaNotificacaoMySQLService(banco *sql.DB) *NotificacaoMySQLService {
	return &NotificacaoMySQLService{banco: banco}
}

func (servico *NotificacaoMySQLService) Registrar(contexto context.Context, nova service.Notificacao) error {
	// A cópia de um aviso já tratado não diz de que pedido ele é.
	_, erro := servico.banco.ExecContext(contexto, `INSERT INTO pagamento_notificacao (id, pagamento, pedido, resultado, detalhe, vezes, primeira_em, ultima_em)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?) AS nova ON DUPLICATE KEY UPDATE vezes = pagamento_notificacao.vezes + 1, ultima_em = nova.ultima_em,
		resultado = nova.resultado, detalhe = nova.detalhe, pedido = IF(nova.pedido = 0, pagamento_notificacao.pedido, nova.pedido)`,
		nova.ID, nova.Pagamento, nova.Pedido, nova.Resultado, nova.Detalhe, nova.Vezes, nova.PrimeiraEm.UTC(), nova.UltimaEm.UTC())
	return erro
}

func (servico *NotificacaoMySQLService) ObterUltimas(contexto context.Context, limite int) ([]service.Notificacao, error) {
	ultimas := []service.Notificacao{}
	erro := percorrer(contexto, servico.banco, "SELECT id, pagamento, pedido, resultado, detalhe, vezes, primeira_em, ultima_em FROM pagamento_notificacao ORDER BY ultima_em DESC, id LIMIT ?", []any{limite}, func(ler func(...any) error) error {
		var linha service.Notificacao
		erro := ler(&linha.ID, &linha.Pagamento, &linha.Pedido, &linha.Resultado, &linha.Detalhe, &linha.Vezes, &linha.PrimeiraEm, &linha.UltimaEm)
		ultimas = append(ultimas, linha)
		return erro
	})
	return ultimas, erro
}

func (servico *NotificacaoMySQLService) ApagarAntesDe(contexto context.Context, data time.Time) error {
	_, erro := servico.banco.ExecContext(contexto, "DELETE FROM pagamento_notificacao WHERE ultima_em < ?", data.UTC())
	return erro
}
