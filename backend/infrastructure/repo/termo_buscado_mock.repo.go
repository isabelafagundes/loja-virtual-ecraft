package repo

import (
	"cmp"
	"context"
	"slices"
	"sync"

	"ecraft/backend/domain/termobuscado"
)

type TermoBuscadoMockRepo struct {
	trava    sync.Mutex
	porChave map[string]termobuscado.Dados
}

func NovoTermoBuscadoMockRepo() *TermoBuscadoMockRepo {
	return &TermoBuscadoMockRepo{porChave: map[string]termobuscado.Dados{}}
}

func (repo *TermoBuscadoMockRepo) Contar(_ context.Context, termo *termobuscado.TermoBuscado) error {
	repo.trava.Lock()
	defer repo.trava.Unlock()
	novo := termo.Dados()
	if atual, existe := repo.porChave[simplificar(novo.Texto)]; existe {
		atual.Vezes++
		atual.UltimaEm = novo.UltimaEm
		novo = atual
	}
	repo.porChave[simplificar(novo.Texto)] = novo
	return nil
}

func (repo *TermoBuscadoMockRepo) ObterMaisBuscados(contexto context.Context, limite int) ([]*termobuscado.TermoBuscado, error) {
	todos, _ := repo.ObterTodos(contexto)
	todos = slices.DeleteFunc(todos, func(termo *termobuscado.TermoBuscado) bool { return termo.Dados().Oculto })
	return todos[:min(limite, len(todos))], nil
}

func (repo *TermoBuscadoMockRepo) ObterTodos(context.Context) ([]*termobuscado.TermoBuscado, error) {
	repo.trava.Lock()
	defer repo.trava.Unlock()
	var todos []*termobuscado.TermoBuscado
	for _, dados := range repo.porChave {
		todos = append(todos, termobuscado.CarregarTermoBuscado(dados))
	}
	slices.SortFunc(todos, func(a, b *termobuscado.TermoBuscado) int {
		return cmp.Or(cmp.Compare(b.Dados().Vezes, a.Dados().Vezes), cmp.Compare(simplificar(a.Dados().Texto), simplificar(b.Dados().Texto)))
	})
	return todos, nil
}

func (repo *TermoBuscadoMockRepo) Ocultar(_ context.Context, texto string, oculto bool) error {
	repo.trava.Lock()
	defer repo.trava.Unlock()
	dados, existe := repo.porChave[simplificar(texto)]
	if !existe {
		return termobuscado.NovoTermoNaoEncontrado()
	}
	dados.Oculto = oculto
	repo.porChave[simplificar(texto)] = dados
	return nil
}
