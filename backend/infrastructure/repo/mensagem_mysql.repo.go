package repo

import (
	"context"
	"database/sql"
	"time"

	"ecraft/backend/domain/mensagem"
)

type MensagemMySQLRepo struct{ banco *sql.DB }

func NovoMensagemMySQLRepo(banco *sql.DB) *MensagemMySQLRepo { return &MensagemMySQLRepo{banco: banco} }

func (repo *MensagemMySQLRepo) Salvar(contexto context.Context, item *mensagem.Mensagem) error {
	d := item.Dados()
	if d.ID == 0 {
		_, erro := repo.banco.ExecContext(contexto, "INSERT INTO mensagem (nome, email, telefone, assunto, pedido, texto, criada_em) VALUES (?, ?, ?, ?, ?, ?, ?)",
			d.Nome, d.Email, d.Telefone, d.Assunto, d.Pedido, d.Texto, d.CriadaEm.UTC())
		return erro
	}
	_, erro := repo.banco.ExecContext(contexto, "UPDATE mensagem SET respondida_em = ?, responsavel = ? WHERE id = ?", dataOuNulo(d.RespondidaEm), d.Responsavel, d.ID)
	return erro
}

func (repo *MensagemMySQLRepo) obter(contexto context.Context, resto string, valores ...any) ([]*mensagem.Mensagem, error) {
	var achadas []*mensagem.Mensagem
	erro := percorrer(contexto, repo.banco, "SELECT id, nome, email, telefone, assunto, pedido, texto, criada_em, respondida_em, responsavel FROM mensagem "+resto, valores, func(ler func(...any) error) error {
		var d mensagem.Dados
		var respondida sql.NullTime
		erro := ler(&d.ID, &d.Nome, &d.Email, &d.Telefone, &d.Assunto, &d.Pedido, &d.Texto, &d.CriadaEm, &respondida, &d.Responsavel)
		d.RespondidaEm = respondida.Time
		achadas = append(achadas, mensagem.CarregarMensagem(d))
		return erro
	})
	return achadas, erro
}

func (repo *MensagemMySQLRepo) ObterPorID(contexto context.Context, id int64) (*mensagem.Mensagem, error) {
	achadas, erro := repo.obter(contexto, "WHERE id = ?", id)
	if erro != nil {
		return nil, erro
	}
	if len(achadas) == 0 {
		return nil, mensagem.NovaMensagemNaoEncontrada()
	}
	return achadas[0], nil
}

func (repo *MensagemMySQLRepo) ObterUltimas(contexto context.Context, limite int) ([]*mensagem.Mensagem, error) {
	return repo.obter(contexto, "ORDER BY respondida_em IS NOT NULL, id DESC LIMIT ?", limite)
}

func (repo *MensagemMySQLRepo) ContarSemResposta(contexto context.Context) (int, error) {
	quantas := 0
	erro := repo.banco.QueryRowContext(contexto, "SELECT COUNT(*) FROM mensagem WHERE respondida_em IS NULL").Scan(&quantas)
	return quantas, erro
}

func (repo *MensagemMySQLRepo) Excluir(contexto context.Context, id int64) error {
	_, erro := repo.banco.ExecContext(contexto, "DELETE FROM mensagem WHERE id = ?", id)
	return erro
}

func (repo *MensagemMySQLRepo) ObterPorAvisar(contexto context.Context, depoisDe time.Time) ([]int64, error) {
	var ids []int64
	erro := percorrer(contexto, repo.banco, "SELECT id FROM mensagem WHERE avisada_em IS NULL AND respondida_em IS NULL AND criada_em > ? ORDER BY id", []any{depoisDe.UTC()}, func(ler func(...any) error) error {
		var id int64
		erro := ler(&id)
		ids = append(ids, id)
		return erro
	})
	return ids, erro
}

func (repo *MensagemMySQLRepo) MarcarAvisadas(contexto context.Context, ids []int64, em time.Time) error {
	valores := []any{em.UTC()}
	for _, id := range ids {
		valores = append(valores, id)
	}
	_, erro := repo.banco.ExecContext(contexto, "UPDATE mensagem SET avisada_em = ? WHERE id IN ("+interrogacoes(len(ids))+")", valores...)
	return erro
}
