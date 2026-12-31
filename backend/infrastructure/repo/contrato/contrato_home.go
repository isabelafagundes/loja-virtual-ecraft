package contrato

import (
	"context"
	"reflect"
	"testing"
	"time"

	"ecraft/backend/application/repo"
	"ecraft/backend/domain"
	"ecraft/backend/domain/banner"
	"ecraft/backend/domain/home"
)

func Banner(t *testing.T, novo func(*testing.T) repo.BannerRepo) {
	contexto, repositorio := context.Background(), novo(t)
	dados := banner.Dados{ID: "b1", Etiqueta: "Novo", Titulo: "Coração", Destaque: "de mãe", Texto: "Texto", TextoBotao: "Ver", Destino: "/saldao",
		Foto: "a.webp", DescricaoFoto: "Foto", FocoX: 60, Ordem: 2, Ativo: true, Inicio: agora, Fim: agora.AddDate(0, 1, 0)}
	outro := dados
	outro.ID, outro.Ordem, outro.Inicio, outro.Fim = "b2", 1, time.Time{}, time.Time{}
	for _, cada := range []banner.Dados{dados, outro} {
		criado, erro := banner.CriarBanner(cada)
		exigir(t, erro)
		exigir(t, repositorio.Salvar(contexto, criado))
		exigir(t, repositorio.Salvar(contexto, criado)) // de novo não duplica
	}
	todos, erro := repositorio.ObterTodos(contexto)
	exigir(t, erro)
	if len(todos) != 2 || !reflect.DeepEqual(todos[0].Dados(), outro) || !reflect.DeepEqual(todos[1].Dados(), dados) {
		t.Fatalf("banners: %+v", todos)
	}
	exigir(t, repositorio.Excluir(contexto, "b1"))
	exigirCategoria(t, repositorio.Excluir(contexto, "b1"), domain.NaoEncontrado)
}

func Home(t *testing.T, novos func(*testing.T) (repo.HomeRepo, repo.ProdutoRepo)) {
	contexto := context.Background()
	repositorio, produtos := novos(t)
	inicial, erro := repositorio.Obter(contexto)
	exigir(t, erro)
	if !reflect.DeepEqual(inicial.Dados(), home.Padrao().Dados()) {
		t.Errorf("sem nada salvo deveria valer o padrão: %+v", inicial.Dados())
	}
	exigir(t, produtos.Salvar(contexto, novoProduto(t, "1", "ST-1")))
	exigir(t, produtos.Salvar(contexto, novoProduto(t, "2", "ST-2")))
	for _, dados := range []home.Dados{
		{Novidades: []string{"2", "1"}, MaisVendidos: []string{"1"}, ComoComprar: true},
		{MaisVendidos: []string{"1", "2"}},
	} {
		nova, erro := home.CriarHome(dados)
		exigir(t, erro)
		exigir(t, repositorio.Salvar(contexto, nova))
		// Editar um produto não pode tirá-lo da vitrine.
		editado, erro := produtos.ObterPorID(contexto, "1")
		exigir(t, erro)
		exigir(t, produtos.Salvar(contexto, editado))
		lida, erro := repositorio.Obter(contexto)
		exigir(t, erro)
		if !reflect.DeepEqual(lida.Dados(), dados) {
			t.Errorf("lida %+v, esperava %+v", lida.Dados(), dados)
		}
	}
}
