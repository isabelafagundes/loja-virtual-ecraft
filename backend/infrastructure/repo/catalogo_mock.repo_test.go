package repo

import (
	"testing"

	contratos "ecraft/backend/application/repo"
	"ecraft/backend/infrastructure/repo/contrato"
)

func TestContratoMock(t *testing.T) {
	t.Run("produto", func(t *testing.T) {
		contrato.Produto(t, func(*testing.T) (contratos.ProdutoRepo, contratos.DepartamentoRepo) {
			departamentos := NovoDepartamentoMockRepo()
			return NovoProdutoMockRepo(departamentos), departamentos
		})
	})
	t.Run("departamento", func(t *testing.T) {
		contrato.Departamento(t, func(*testing.T) contratos.DepartamentoRepo { return NovoDepartamentoMockRepo() })
	})
	t.Run("estoque", func(t *testing.T) {
		contrato.Estoque(t, func(*testing.T) contratos.EstoqueRepo { return NovoEstoqueMockRepo() })
	})
	t.Run("termos buscados", func(t *testing.T) {
		contrato.TermoBuscado(t, func(*testing.T) contratos.TermoBuscadoRepo { return NovoTermoBuscadoMockRepo() })
	})
	t.Run("banner", func(t *testing.T) {
		contrato.Banner(t, func(*testing.T) contratos.BannerRepo { return NovoBannerMockRepo() })
	})
	t.Run("home", func(t *testing.T) {
		contrato.Home(t, func(*testing.T) (contratos.HomeRepo, contratos.ProdutoRepo) {
			return NovoHomeMockRepo(), NovoProdutoMockRepo(NovoDepartamentoMockRepo())
		})
	})
	t.Run("configuração", func(t *testing.T) {
		contrato.Configuracao(t, func(*testing.T) contratos.ConfiguracaoRepo { return NovoConfiguracaoMockRepo() })
	})
}
