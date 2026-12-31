package repo

import (
	"context"
	"database/sql"
	"testing"
	"time"

	contratos "ecraft/backend/application/repo"
	"ecraft/backend/infrastructure/banco/bancoteste"
	"ecraft/backend/infrastructure/migracao"
	"ecraft/backend/infrastructure/repo/contrato"
)

func TestMySQL(t *testing.T) {
	aberto, contexto := bancoteste.Abrir(t, ""), context.Background()

	t.Run("scripts sobem, descem e sobem de novo", func(t *testing.T) {
		for _, passo := range []func(context.Context, *sql.DB) error{migracao.Subir, migracao.DescerTudo, migracao.Subir, migracao.Subir} {
			if erro := passo(contexto, aberto); erro != nil {
				t.Fatal(erro)
			}
		}
	})
	t.Run("produto", func(t *testing.T) {
		contrato.Produto(t, func(t *testing.T) (contratos.ProdutoRepo, contratos.DepartamentoRepo) {
			bancoteste.Limpar(t, aberto)
			return NovoProdutoMySQLRepo(aberto), NovoDepartamentoMySQLRepo(aberto)
		})
	})
	t.Run("departamento", func(t *testing.T) {
		contrato.Departamento(t, func(t *testing.T) contratos.DepartamentoRepo {
			bancoteste.Limpar(t, aberto)
			return NovoDepartamentoMySQLRepo(aberto)
		})
	})
	t.Run("estoque", func(t *testing.T) {
		contrato.Estoque(t, func(t *testing.T) contratos.EstoqueRepo {
			bancoteste.Limpar(t, aberto)
			return NovoEstoqueMySQLRepo(aberto)
		})
	})
	t.Run("termos buscados", func(t *testing.T) {
		contrato.TermoBuscado(t, func(t *testing.T) contratos.TermoBuscadoRepo {
			bancoteste.Limpar(t, aberto)
			return NovoTermoBuscadoMySQLRepo(aberto)
		})
	})
	t.Run("banner", func(t *testing.T) {
		contrato.Banner(t, func(t *testing.T) contratos.BannerRepo {
			bancoteste.Limpar(t, aberto)
			return NovoBannerMySQLRepo(aberto)
		})
	})
	t.Run("home", func(t *testing.T) {
		contrato.Home(t, func(t *testing.T) (contratos.HomeRepo, contratos.ProdutoRepo) {
			bancoteste.Limpar(t, aberto)
			return NovoHomeMySQLRepo(aberto), NovoProdutoMySQLRepo(aberto)
		})
	})
	t.Run("configuração", func(t *testing.T) {
		contrato.Configuracao(t, func(t *testing.T) contratos.ConfiguracaoRepo {
			bancoteste.Limpar(t, aberto)
			return NovoConfiguracaoMySQLRepo(aberto)
		})
	})
	t.Run("catálogo de exemplo", func(t *testing.T) {
		bancoteste.Limpar(t, aberto)
		for range 2 {
			if erro := CarregarExemplo(contexto, time.Now(), NovoDepartamentoMySQLRepo(aberto), NovoProdutoMySQLRepo(aberto), NovoEstoqueMySQLRepo(aberto)); erro != nil {
				t.Fatal(erro)
			}
		}
		todos, erro := NovoProdutoMySQLRepo(aberto).ObterTodos(contexto)
		if erro != nil || len(todos) != 12 {
			t.Errorf("%d produtos, erro %v", len(todos), erro)
		}
	})
}
