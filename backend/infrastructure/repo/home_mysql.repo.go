package repo

import (
	"context"
	"database/sql"
	"errors"

	"ecraft/backend/domain/banner"
	"ecraft/backend/domain/home"
	"ecraft/backend/infrastructure/banco"
)

type BannerMySQLRepo struct{ banco *sql.DB }

func NovoBannerMySQLRepo(banco *sql.DB) *BannerMySQLRepo { return &BannerMySQLRepo{banco: banco} }

func (repo *BannerMySQLRepo) ObterTodos(contexto context.Context) ([]*banner.Banner, error) {
	var todos []*banner.Banner
	erro := percorrer(contexto, repo.banco, `SELECT id, etiqueta, titulo, destaque, texto, texto_botao, destino, foto, descricao_foto,
		foco_x, ordem, ativo, inicio, fim FROM banner ORDER BY ordem, id`, nil, func(ler func(...any) error) error {
		var dados banner.Dados
		var inicio, fim sql.NullTime
		if erro := ler(&dados.ID, &dados.Etiqueta, &dados.Titulo, &dados.Destaque, &dados.Texto, &dados.TextoBotao, &dados.Destino,
			&dados.Foto, &dados.DescricaoFoto, &dados.FocoX, &dados.Ordem, &dados.Ativo, &inicio, &fim); erro != nil {
			return erro
		}
		dados.Inicio, dados.Fim = inicio.Time, fim.Time
		todos = append(todos, banner.CarregarBanner(dados))
		return nil
	})
	return todos, erro
}

func (repo *BannerMySQLRepo) Salvar(contexto context.Context, novo *banner.Banner) error {
	dados := novo.Dados()
	_, erro := repo.banco.ExecContext(contexto, `REPLACE INTO banner (id, etiqueta, titulo, destaque, texto, texto_botao, destino, foto,
		descricao_foto, foco_x, ordem, ativo, inicio, fim) VALUES (`+interrogacoes(14)+`)`,
		dados.ID, dados.Etiqueta, dados.Titulo, dados.Destaque, dados.Texto, dados.TextoBotao, dados.Destino, dados.Foto,
		dados.DescricaoFoto, dados.FocoX, dados.Ordem, dados.Ativo, dataOuNulo(dados.Inicio), dataOuNulo(dados.Fim))
	return erro
}

func (repo *BannerMySQLRepo) Excluir(contexto context.Context, id string) error {
	return excluir(contexto, repo.banco, "DELETE FROM banner WHERE id = ?", id, banner.NovoBannerNaoEncontrado())
}

type HomeMySQLRepo struct{ banco *sql.DB }

func NovoHomeMySQLRepo(banco *sql.DB) *HomeMySQLRepo { return &HomeMySQLRepo{banco: banco} }

func (repo *HomeMySQLRepo) Obter(contexto context.Context) (*home.Home, error) {
	var dados home.Dados
	erro := repo.banco.QueryRowContext(contexto, "SELECT como_comprar FROM home WHERE id = 1").Scan(&dados.ComoComprar)
	if errors.Is(erro, sql.ErrNoRows) {
		return home.Padrao(), nil
	}
	if erro != nil {
		return nil, erro
	}
	erro = percorrer(contexto, repo.banco, "SELECT vitrine, produto_id FROM home_produto ORDER BY vitrine, posicao", nil, func(ler func(...any) error) error {
		var vitrine, id string
		if erro := ler(&vitrine, &id); erro != nil {
			return erro
		}
		if vitrine == "novidades" {
			dados.Novidades = append(dados.Novidades, id)
		} else {
			dados.MaisVendidos = append(dados.MaisVendidos, id)
		}
		return nil
	})
	if erro != nil {
		return nil, erro
	}
	return home.CarregarHome(dados), nil
}

func (repo *HomeMySQLRepo) Salvar(contexto context.Context, nova *home.Home) error {
	dados := nova.Dados()
	return banco.Transacao(contexto, repo.banco, func(transacao *sql.Tx) error {
		if _, erro := transacao.ExecContext(contexto, "REPLACE INTO home (id, como_comprar) VALUES (1, ?)", dados.ComoComprar); erro != nil {
			return erro
		}
		if _, erro := transacao.ExecContext(contexto, "DELETE FROM home_produto"); erro != nil {
			return erro
		}
		var fixados [][]any
		for posicao, id := range dados.Novidades {
			fixados = append(fixados, []any{"novidades", posicao, id})
		}
		for posicao, id := range dados.MaisVendidos {
			fixados = append(fixados, []any{"mais_vendidos", posicao, id})
		}
		return inserir(contexto, transacao, "home_produto (vitrine, posicao, produto_id)", fixados)
	})
}
