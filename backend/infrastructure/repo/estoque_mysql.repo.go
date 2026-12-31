package repo

import (
	"context"
	"database/sql"
	"errors"

	"ecraft/backend/domain/estoque"
	"ecraft/backend/infrastructure/banco"
)

type EstoqueMySQLRepo struct{ banco *sql.DB }

func NovoEstoqueMySQLRepo(banco *sql.DB) *EstoqueMySQLRepo { return &EstoqueMySQLRepo{banco: banco} }

func (repo *EstoqueMySQLRepo) ObterPorSKU(contexto context.Context, sku string) (*estoque.Estoque, error) {
	achados, erro := repo.ObterVarios(contexto, []string{sku})
	if erro != nil {
		return nil, erro
	}
	if len(achados) == 0 {
		return nil, estoque.NovoEstoqueNaoEncontrado()
	}
	return achados[0], nil
}

func (repo *EstoqueMySQLRepo) ObterVarios(contexto context.Context, skus []string) ([]*estoque.Estoque, error) {
	if len(skus) == 0 {
		return nil, nil
	}
	return carregarEstoques(contexto, repo.banco, skus)
}

// carregarEstoques lê saldo e reservas numa consulta só, para os dois serem do mesmo instante.
func carregarEstoques(contexto context.Context, origem leitor, skus []string) ([]*estoque.Estoque, error) {
	valores := make([]any, 0, len(skus))
	for _, sku := range skus {
		valores = append(valores, sku)
	}
	var todos []estoque.Dados
	erro := percorrer(contexto, origem, `SELECT e.sku, e.saldo, r.pedido, r.quantidade, r.vence_em
		FROM estoque e LEFT JOIN estoque_reserva r ON r.sku = e.sku
		WHERE e.sku IN (`+interrogacoes(len(skus))+`) ORDER BY e.sku, r.vence_em, r.pedido`, valores, func(ler func(...any) error) error {
		var dados estoque.Dados
		var pedido sql.NullString
		var quantidade sql.NullInt64
		var venceEm sql.NullTime
		if erro := ler(&dados.SKU, &dados.Saldo, &pedido, &quantidade, &venceEm); erro != nil {
			return erro
		}
		if len(todos) == 0 || todos[len(todos)-1].SKU != dados.SKU {
			todos = append(todos, dados)
		}
		if pedido.Valid {
			atual := &todos[len(todos)-1]
			atual.Reservas = append(atual.Reservas, estoque.Reserva{Pedido: pedido.String, Quantidade: int(quantidade.Int64), VenceEm: venceEm.Time})
		}
		return nil
	})
	if erro != nil {
		return nil, erro
	}
	estoques := make([]*estoque.Estoque, 0, len(todos))
	for _, dados := range todos {
		estoques = append(estoques, estoque.CarregarEstoque(dados))
	}
	return estoques, nil
}

func (repo *EstoqueMySQLRepo) Criar(contexto context.Context, novo *estoque.Estoque) error {
	erro := banco.Transacao(contexto, repo.banco, func(transacao *sql.Tx) error {
		dados := novo.Dados()
		if _, erro := transacao.ExecContext(contexto, "INSERT INTO estoque (sku, saldo) VALUES (?, ?)", dados.SKU, dados.Saldo); erro != nil {
			return erro
		}
		return gravarMudancas(contexto, transacao, dados)
	})
	if banco.ChaveRepetida(erro) {
		return nil
	}
	return erro
}

func (repo *EstoqueMySQLRepo) Alterar(contexto context.Context, sku string, mudar func(*estoque.Estoque) error) error {
	return banco.Transacao(contexto, repo.banco, func(transacao *sql.Tx) error {
		achados, erro := travarEstoques(contexto, transacao, []string{sku})
		if erro != nil {
			return erro
		}
		if len(achados) == 0 {
			return estoque.NovoEstoqueNaoEncontrado()
		}
		if erro := mudar(achados[0]); erro != nil {
			return erro
		}
		return gravarEstoque(contexto, transacao, achados[0].Dados())
	})
}

func (repo *EstoqueMySQLRepo) ObterHistorico(contexto context.Context, sku string, limite int) ([]estoque.Movimentacao, error) {
	var historico []estoque.Movimentacao
	erro := percorrer(contexto, repo.banco, `SELECT em, saldo_anterior, saldo_novo, motivo, responsavel
		FROM estoque_movimentacao WHERE sku = ? ORDER BY id DESC LIMIT ?`, []any{sku, limite}, func(ler func(...any) error) error {
		var m estoque.Movimentacao
		erro := ler(&m.Em, &m.SaldoAnterior, &m.SaldoNovo, &m.Motivo, &m.Responsavel)
		historico = append(historico, m)
		return erro
	})
	return historico, erro
}

// travarEstoques segura as linhas até o fim da transação: quem chegar depois espera e já lê
// o saldo novo. Trava uma por vez, na ordem recebida, para dois pedidos não se travarem.
func travarEstoques(contexto context.Context, transacao *sql.Tx, skus []string) ([]*estoque.Estoque, error) {
	var travados []string
	for _, sku := range skus {
		var travado string
		erro := transacao.QueryRowContext(contexto, "SELECT sku FROM estoque WHERE sku = ? FOR UPDATE", sku).Scan(&travado)
		if errors.Is(erro, sql.ErrNoRows) {
			continue
		}
		if erro != nil {
			return nil, erro
		}
		travados = append(travados, travado)
	}
	if len(travados) == 0 {
		return nil, nil
	}
	return carregarEstoques(contexto, transacao, travados)
}

func gravarEstoque(contexto context.Context, transacao *sql.Tx, dados estoque.Dados) error {
	if _, erro := transacao.ExecContext(contexto, "UPDATE estoque SET saldo = ? WHERE sku = ?", dados.Saldo, dados.SKU); erro != nil {
		return erro
	}
	if _, erro := transacao.ExecContext(contexto, "DELETE FROM estoque_reserva WHERE sku = ?", dados.SKU); erro != nil {
		return erro
	}
	return gravarMudancas(contexto, transacao, dados)
}

func gravarMudancas(contexto context.Context, transacao *sql.Tx, dados estoque.Dados) error {
	var reservas, movimentacoes [][]any
	for _, reserva := range dados.Reservas {
		reservas = append(reservas, []any{dados.SKU, reserva.Pedido, reserva.Quantidade, reserva.VenceEm.UTC()})
	}
	for _, m := range dados.Movimentacoes {
		movimentacoes = append(movimentacoes, []any{dados.SKU, m.Em.UTC(), m.SaldoAnterior, m.SaldoNovo, m.Motivo, m.Responsavel})
	}
	if erro := inserir(contexto, transacao, "estoque_reserva (sku, pedido, quantidade, vence_em)", reservas); erro != nil {
		return erro
	}
	return inserir(contexto, transacao, "estoque_movimentacao (sku, em, saldo_anterior, saldo_novo, motivo, responsavel)", movimentacoes)
}
