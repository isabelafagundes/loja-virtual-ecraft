package repo

import (
	"context"
	"time"
)

// VendaMockRepo tem as vendas que o teste escolher.
type VendaMockRepo struct{ PorProduto map[string]int }

func (repo *VendaMockRepo) ContarPorProduto(context.Context, time.Time) (map[string]int, error) {
	return repo.PorProduto, nil
}
