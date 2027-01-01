package usecase

import (
	"context"
	"time"

	"ecraft/backend/application/repo"
	"ecraft/backend/domain/pedido"
)

// Vendas antigas não dizem o que está em alta.
const diasDeVendas = 90

type PedidoUseCase struct{ repo repo.PedidoRepo }

func NovoPedidoUseCase(repo repo.PedidoRepo) *PedidoUseCase { return &PedidoUseCase{repo} }

func (usecase *PedidoUseCase) ObterPorCodigo(contexto context.Context, codigo string) (*pedido.Pedido, error) {
	return usecase.repo.ObterPorCodigo(contexto, codigo)
}

func (usecase *PedidoUseCase) ObterPorNumero(contexto context.Context, numero int) (*pedido.Pedido, error) {
	return usecase.repo.ObterPorNumero(contexto, numero)
}

func (usecase *PedidoUseCase) ObterPorChave(contexto context.Context, chave string) (*pedido.Pedido, error) {
	return usecase.repo.ObterPorChave(contexto, chave)
}

func (usecase *PedidoUseCase) ObterPorEmail(contexto context.Context, email string) ([]*pedido.Pedido, error) {
	return usecase.repo.ObterPorEmail(contexto, email)
}

func (usecase *PedidoUseCase) ObterEsperando(contexto context.Context) ([]*pedido.Pedido, error) {
	return usecase.repo.ObterEsperando(contexto)
}

func (usecase *PedidoUseCase) ObterParaSeparar(contexto context.Context) ([]*pedido.Pedido, error) {
	return usecase.repo.ObterParaSeparar(contexto)
}

func (usecase *PedidoUseCase) ObterDevolvendo(contexto context.Context) ([]*pedido.Pedido, error) {
	return usecase.repo.ObterDevolvendo(contexto)
}

func (usecase *PedidoUseCase) Buscar(contexto context.Context, filtro pedido.Filtro) ([]*pedido.Pedido, error) {
	return usecase.repo.Buscar(contexto, filtro)
}

type VendaUseCase struct{ repo repo.VendaRepo }

func NovoVendaUseCase(repo repo.VendaRepo) *VendaUseCase { return &VendaUseCase{repo} }

// ContarRecentes diz quantas peças de cada produto saíram nos últimos meses.
func (usecase *VendaUseCase) ContarRecentes(contexto context.Context, agora time.Time) (map[string]int, error) {
	return usecase.repo.ContarPorProduto(contexto, agora.AddDate(0, 0, -diasDeVendas))
}
