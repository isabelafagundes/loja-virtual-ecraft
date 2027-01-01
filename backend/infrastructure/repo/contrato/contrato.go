// Package contrato testa o comportamento combinado em application/repo.
// Mock e MySQL passam pelos mesmos testes, então podem ser trocados sem surpresa.
package contrato

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"
	"time"

	"ecraft/backend/application/repo"
	"ecraft/backend/domain"
	"ecraft/backend/domain/configuracao"
	"ecraft/backend/domain/departamento"
	"ecraft/backend/domain/estoque"
	"ecraft/backend/domain/produto"
	"ecraft/backend/domain/termobuscado"
)

var agora = time.Date(2026, 12, 26, 12, 0, 0, 0, time.UTC)

func exigir(t *testing.T, erro error) {
	t.Helper()
	if erro != nil {
		t.Fatal(erro)
	}
}

func exigirCategoria(t *testing.T, erro error, categoria domain.CategoriaErro) {
	t.Helper()
	var erroDominio domain.ErroDominio
	if !errors.As(erro, &erroDominio) || erroDominio.Categoria() != categoria {
		t.Fatalf("esperava erro de categoria %d, veio: %v", categoria, erro)
	}
}

func novoProduto(t *testing.T, id, codigo string) *produto.Produto {
	t.Helper()
	novo, erro := produto.CriarProduto(produto.Dados{
		ID: id, Codigo: codigo, Endereco: "produto-" + id, Nome: "Coração de Mãe", Descricao: "Linha 1\nLinha 2", Marca: "eCraft",
		Departamentos: []string{"stencils"}, Subdepartamentos: []string{"stencils/baby"}, RotuloOpcao: "Tamanho",
		Variacoes: []produto.Variacao{
			{SKU: codigo + "-G", Opcao: "Grande", Preco: 3290, PesoGramas: 60, LarguraMM: 300, AlturaMM: 2, ComprimentoMM: 300, Principal: true},
			{SKU: codigo + "-A", Opcao: "Pequeno", Preco: 2490, PesoGramas: 40, LarguraMM: 200, AlturaMM: 2, ComprimentoMM: 200},
		},
		Fotos:           []produto.Foto{{Arquivo: "z.webp", Descricao: "Frente"}, {Arquivo: "a.webp", Descricao: "Detalhe"}},
		Caracteristicas: []produto.Caracteristica{{Nome: "Peças", Valor: "1"}, {Nome: "Cor", Valor: "Azul"}},
		Saldao:          true,
	})
	exigir(t, erro)
	return novo
}

func Produto(t *testing.T, novos func(*testing.T) (repo.ProdutoRepo, repo.DepartamentoRepo)) {
	contexto := context.Background()
	novo := func(t *testing.T) repo.ProdutoRepo {
		t.Helper()
		produtos, _ := novos(t)
		return produtos
	}

	t.Run("busca sem acento, em qualquer ordem, em todos os campos combinados", func(t *testing.T) {
		repositorio, departamentos := novos(t)
		menu, erro := departamento.CriarDepartamento(departamento.Dados{ID: "stencils", Nome: "Estênceis",
			Subdepartamentos: []departamento.Subdepartamento{{ID: "baby", Nome: "Bebê"}}})
		exigir(t, erro)
		exigir(t, departamentos.Salvar(contexto, menu))
		exigir(t, repositorio.Salvar(contexto, novoProduto(t, "1", "ST-1")))
		for texto, esperado := range map[string]int{
			"coracao": 1, "CORAÇÃO": 1, "mãe coração": 1, "st-1": 1, "st-1-g": 1, "ecraft": 1, "estenceis": 1, "bebe mae": 1,
			"caneta": 0, "coracao caneta": 0, "": 0, "   ": 0, "%": 0, "_": 0, "'": 0, `\`: 0,
		} {
			achados, erro := repositorio.Buscar(contexto, texto)
			exigir(t, erro)
			if len(achados) != esperado {
				t.Errorf("%q achou %d, esperava %d", texto, len(achados), esperado)
			}
		}
	})

	t.Run("guarda tudo e mantém a ordem de opções e fotos", func(t *testing.T) {
		repositorio, salvo := novo(t), novoProduto(t, "1", "ST-1")
		exigir(t, salvo.Publicar(agora))
		exigir(t, repositorio.Salvar(contexto, salvo))
		lido, erro := repositorio.ObterPorID(contexto, "1")
		exigir(t, erro)
		esperado := salvo.Dados()
		esperado.Versao = 1
		if !reflect.DeepEqual(lido.Dados(), esperado) {
			t.Errorf("lido  %+v\nsalvo %+v", lido.Dados(), salvo.Dados())
		}
		if peloEndereco, erro := repositorio.ObterPorEndereco(contexto, "produto-1"); erro != nil || peloEndereco.Dados().ID != "1" {
			t.Errorf("pelo endereço: %v", erro)
		}
		_, erro = repositorio.ObterPorEndereco(contexto, "nao-existe")
		exigirCategoria(t, erro, domain.NaoEncontrado)
	})

	t.Run("obter por SKU ignora maiúsculas e o que não existe", func(t *testing.T) {
		repositorio := novo(t)
		exigir(t, repositorio.Salvar(contexto, novoProduto(t, "1", "ST-1")))
		exigir(t, repositorio.Salvar(contexto, novoProduto(t, "2", "ST-2")))
		sku := novoProduto(t, "2", "ST-2").Dados().Variacoes[0].SKU
		achados, erro := repositorio.ObterPorSKUs(contexto, []string{strings.ToLower(sku), sku, "nao-existe"})
		if erro != nil || len(achados) != 1 || achados[0].Dados().ID != "2" {
			t.Errorf("%d produtos, %v", len(achados), erro)
		}
		if achados, erro := repositorio.ObterPorSKUs(contexto, nil); erro != nil || len(achados) != 0 {
			t.Errorf("sem SKU: %d produtos, %v", len(achados), erro)
		}
	})

	t.Run("salvar de novo atualiza, inclusive removendo opções", func(t *testing.T) {
		repositorio := novo(t)
		exigir(t, repositorio.Salvar(contexto, novoProduto(t, "1", "ST-1")))
		dados := novoProduto(t, "1", "ST-1").Dados()
		dados.Versao = 1
		dados.Nome, dados.Variacoes, dados.Fotos = "Novo nome", dados.Variacoes[:1], nil
		alterado, erro := produto.CriarProduto(dados)
		exigir(t, erro)
		exigir(t, repositorio.Salvar(contexto, alterado))
		lido, erro := repositorio.ObterPorID(contexto, "1")
		exigir(t, erro)
		if obtido := lido.Dados(); obtido.Nome != "Novo nome" || len(obtido.Variacoes) != 1 || len(obtido.Fotos) != 0 {
			t.Errorf("lido %+v", obtido)
		}
	})

	t.Run("quem parte de uma versão antiga é recusado", func(t *testing.T) {
		repositorio := novo(t)
		exigir(t, repositorio.Salvar(contexto, novoProduto(t, "1", "ST-1")))
		ana, erro := repositorio.ObterPorID(contexto, "1")
		exigir(t, erro)
		bia, erro := repositorio.ObterPorID(contexto, "1")
		exigir(t, erro)
		ana.Arquivar()
		exigir(t, repositorio.Salvar(contexto, ana))
		exigirCategoria(t, repositorio.Salvar(contexto, bia), domain.Conflito)
		exigirCategoria(t, repositorio.Salvar(contexto, novoProduto(t, "1", "ST-1")), domain.Conflito)
		lido, erro := repositorio.ObterPorID(contexto, "1")
		exigir(t, erro)
		if dados := lido.Dados(); dados.Versao != 2 || dados.Situacao != produto.Arquivado {
			t.Errorf("%+v", dados)
		}
	})

	t.Run("mudar sem salvar não tem efeito", func(t *testing.T) {
		repositorio, guardado := novo(t), novoProduto(t, "1", "ST-1")
		exigir(t, repositorio.Salvar(contexto, guardado))
		guardado.Arquivar()
		lido, erro := repositorio.ObterPorID(contexto, "1")
		exigir(t, erro)
		if lido.Dados().Situacao != produto.Rascunho {
			t.Error("a mudança vazou para o repositório")
		}
	})

	t.Run("recusa código, SKU e endereço de outro produto", func(t *testing.T) {
		repositorio := novo(t)
		exigir(t, repositorio.Salvar(contexto, novoProduto(t, "1", "ST-1")))
		for nome, mudar := range map[string]func(*produto.Dados){
			"código":   func(d *produto.Dados) { d.Codigo = "st-1" },
			"SKU":      func(d *produto.Dados) { d.Variacoes[0].SKU = "st-1-g" },
			"endereço": func(d *produto.Dados) { d.Endereco = "produto-1" },
		} {
			dados := novoProduto(t, "2", "ST-2").Dados()
			mudar(&dados)
			repetido, erro := produto.CriarProduto(dados)
			exigir(t, erro)
			t.Log(nome)
			exigirCategoria(t, repositorio.Salvar(contexto, repetido), domain.Conflito)
		}
		todos, erro := repositorio.ObterTodos(contexto)
		exigir(t, erro)
		if len(todos) != 1 {
			t.Errorf("ficaram %d produtos", len(todos))
		}
	})

	t.Run("lista por código, exclui e avisa quando não existe", func(t *testing.T) {
		repositorio := novo(t)
		exigir(t, repositorio.Salvar(contexto, novoProduto(t, "1", "ST-2")))
		exigir(t, repositorio.Salvar(contexto, novoProduto(t, "2", "ST-1")))
		todos, erro := repositorio.ObterTodos(contexto)
		exigir(t, erro)
		if len(todos) != 2 || todos[0].Dados().Codigo != "ST-1" {
			t.Fatalf("lista fora de ordem: %d itens", len(todos))
		}
		exigir(t, repositorio.Excluir(contexto, "1"))
		_, erro = repositorio.ObterPorID(contexto, "1")
		exigirCategoria(t, erro, domain.NaoEncontrado)
		exigirCategoria(t, repositorio.Excluir(contexto, "1"), domain.NaoEncontrado)
	})
}

func Departamento(t *testing.T, novo func(*testing.T) repo.DepartamentoRepo) {
	contexto, repositorio := context.Background(), novo(t)
	for ordem, id := range []string{"stencils", "canetas"} {
		criado, erro := departamento.CriarDepartamento(departamento.Dados{ID: id, Nome: id, Frase: "Frase", Foto: id + ".webp", Ordem: ordem,
			Subdepartamentos: []departamento.Subdepartamento{{ID: "z", Nome: "Zê"}, {ID: "a", Nome: "Á"}}})
		exigir(t, erro)
		exigir(t, repositorio.Salvar(contexto, criado))
		lido, erro := repositorio.ObterPorID(contexto, id)
		exigir(t, erro)
		if !reflect.DeepEqual(lido.Dados(), criado.Dados()) {
			t.Errorf("lido %+v, salvo %+v", lido.Dados(), criado.Dados())
		}
	}
	todos, erro := repositorio.ObterTodos(contexto)
	exigir(t, erro)
	if len(todos) != 2 || todos[0].Dados().ID != "stencils" {
		t.Error("o menu perdeu a ordem")
	}
	exigir(t, repositorio.Excluir(contexto, "canetas"))
	_, erro = repositorio.ObterPorID(contexto, "canetas")
	exigirCategoria(t, erro, domain.NaoEncontrado)
	exigirCategoria(t, repositorio.Excluir(contexto, "canetas"), domain.NaoEncontrado)
}

func Estoque(t *testing.T, novo func(*testing.T) repo.EstoqueRepo) {
	contexto := context.Background()
	criar := func(t *testing.T, repositorio repo.EstoqueRepo, saldo int) {
		t.Helper()
		criado, erro := estoque.CriarEstoque("ST-1")
		exigir(t, erro)
		exigir(t, criado.Ajustar(saldo, "Contagem", "Ana", agora))
		exigir(t, repositorio.Criar(contexto, criado))
	}

	t.Run("reserva, vende e lê de volta", func(t *testing.T) {
		repositorio := novo(t)
		criar(t, repositorio, 5)
		exigir(t, repositorio.Alterar(contexto, "ST-1", func(item *estoque.Estoque) error {
			return item.Reservar("P1", 2, agora.Add(time.Hour))
		}))
		lido, erro := repositorio.ObterPorSKU(contexto, "st-1")
		exigir(t, erro)
		if dados := lido.Dados(); dados.Saldo != 5 || lido.Disponivel() != 3 || len(dados.Reservas) != 1 || !dados.Reservas[0].VenceEm.Equal(agora.Add(time.Hour)) || len(dados.Movimentacoes) != 0 {
			t.Errorf("lido %+v", dados)
		}
		exigir(t, repositorio.Alterar(contexto, "st-1", func(item *estoque.Estoque) error { return item.Vender("P1", agora) }))
		varios, erro := repositorio.ObterVarios(contexto, []string{"ST-1", "NAO-EXISTE"})
		exigir(t, erro)
		if len(varios) != 1 || varios[0].Dados().Saldo != 3 || len(varios[0].Dados().Reservas) != 0 {
			t.Errorf("vieram %d estoques", len(varios))
		}
	})

	t.Run("não existe e lista vazia", func(t *testing.T) {
		repositorio := novo(t)
		_, erro := repositorio.ObterPorSKU(contexto, "ST-1")
		exigirCategoria(t, erro, domain.NaoEncontrado)
		exigirCategoria(t, repositorio.Alterar(contexto, "ST-1", func(*estoque.Estoque) error { return nil }), domain.NaoEncontrado)
		if nenhum, erro := repositorio.ObterVarios(contexto, nil); erro != nil || len(nenhum) != 0 {
			t.Errorf("lista vazia: %v, %v", nenhum, erro)
		}
	})

	t.Run("histórico do mais novo para o mais antigo", func(t *testing.T) {
		repositorio := novo(t)
		criar(t, repositorio, 5)
		for _, saldo := range []int{4, 9} {
			exigir(t, repositorio.Alterar(contexto, "ST-1", func(item *estoque.Estoque) error {
				return item.Ajustar(saldo, "Contagem", "Bia", agora.Add(time.Duration(saldo)*time.Minute))
			}))
		}
		historico, erro := repositorio.ObterHistorico(contexto, "st-1", 2)
		exigir(t, erro)
		esperado := []estoque.Movimentacao{
			{Em: agora.Add(9 * time.Minute), SaldoAnterior: 4, SaldoNovo: 9, Motivo: "Contagem", Responsavel: "Bia"},
			{Em: agora.Add(4 * time.Minute), SaldoAnterior: 5, SaldoNovo: 4, Motivo: "Contagem", Responsavel: "Bia"},
		}
		if !reflect.DeepEqual(historico, esperado) {
			t.Errorf("%+v", historico)
		}
		if nenhum, erro := repositorio.ObterHistorico(contexto, "NAO-EXISTE", 2); erro != nil || len(nenhum) != 0 {
			t.Errorf("%v, %v", nenhum, erro)
		}
	})

	t.Run("criar de novo não apaga o saldo", func(t *testing.T) {
		repositorio := novo(t)
		criar(t, repositorio, 5)
		criar(t, repositorio, 99)
		lido, erro := repositorio.ObterPorSKU(contexto, "ST-1")
		exigir(t, erro)
		if lido.Dados().Saldo != 5 {
			t.Errorf("saldo virou %d", lido.Dados().Saldo)
		}
	})

	t.Run("erro no meio não grava nada", func(t *testing.T) {
		repositorio := novo(t)
		criar(t, repositorio, 5)
		falha := errors.New("falha proposital")
		erro := repositorio.Alterar(contexto, "ST-1", func(item *estoque.Estoque) error {
			exigir(t, item.Ajustar(1, "Perda", "Ana", agora))
			return falha
		})
		lido, erroLeitura := repositorio.ObterPorSKU(contexto, "ST-1")
		exigir(t, erroLeitura)
		if !errors.Is(erro, falha) || lido.Dados().Saldo != 5 {
			t.Errorf("erro %v, saldo %d", erro, lido.Dados().Saldo)
		}
	})

	t.Run("muitas compras ao mesmo tempo não vendem além do saldo", func(t *testing.T) {
		const compradoras, saldo = 12, 3
		repositorio := novo(t)
		criar(t, repositorio, saldo)
		respostas, largada := make(chan error, compradoras), make(chan struct{})
		for numero := range compradoras {
			go func() {
				<-largada
				respostas <- repositorio.Alterar(contexto, "ST-1", func(item *estoque.Estoque) error {
					return item.Reservar(fmt.Sprintf("P%d", numero), 1, agora)
				})
			}()
		}
		close(largada)
		venceram := 0
		for range compradoras {
			if erro := <-respostas; erro == nil {
				venceram++
			} else if !errors.As(erro, new(estoque.EstoqueInsuficiente)) {
				t.Errorf("erro inesperado: %v", erro)
			}
		}
		lido, erro := repositorio.ObterPorSKU(contexto, "ST-1")
		exigir(t, erro)
		if venceram != saldo || lido.Disponivel() != 0 {
			t.Errorf("%d compraram, sobraram %d", venceram, lido.Disponivel())
		}
	})
}

func Configuracao(t *testing.T, novo func(*testing.T) repo.ConfiguracaoRepo) {
	contexto, repositorio := context.Background(), novo(t)
	inicial, erro := repositorio.Obter(contexto)
	exigir(t, erro)
	if !reflect.DeepEqual(inicial.Dados(), configuracao.Padrao().Dados()) {
		t.Errorf("sem nada salvo deveria valer o padrão: %+v", inicial.Dados())
	}
	dados := inicial.Dados()
	dados.FreteGratisMinimo, dados.FreteGratisEstados, dados.ReservaPix = 15000, []string{"MG", "SP"}, 45*time.Minute
	dados.FreteGratisServico, dados.Formas = "sedex", []string{"pix", "boleto"}
	nova, erro := configuracao.CriarConfiguracao(dados)
	exigir(t, erro)
	exigir(t, repositorio.Salvar(contexto, nova))
	lida, erro := repositorio.Obter(contexto)
	exigir(t, erro)
	if !reflect.DeepEqual(lida.Dados(), dados) {
		t.Errorf("lida %+v", lida.Dados())
	}
}

func TermoBuscado(t *testing.T, novo func(*testing.T) repo.TermoBuscadoRepo) {
	contexto, repositorio := context.Background(), novo(t)
	contar := func(texto string, vezes int) {
		t.Helper()
		termo, erro := termobuscado.CriarTermoBuscado(texto, agora)
		exigir(t, erro)
		for range vezes {
			exigir(t, repositorio.Contar(contexto, termo))
		}
	}
	contar("coração", 2)
	contar("coracao", 2)
	contar("pincel", 3)
	contar("flores", 1)
	exigir(t, repositorio.Ocultar(contexto, "Pincel", true))
	contar("pincel", 1)

	mais, erro := repositorio.ObterMaisBuscados(contexto, 1)
	exigir(t, erro)
	if len(mais) != 1 || mais[0].Dados().Texto != "coração" || mais[0].Dados().Vezes != 4 || !mais[0].Dados().UltimaEm.Equal(agora) {
		t.Errorf("mais buscados: %+v", mais)
	}
	todos, erro := repositorio.ObterTodos(contexto)
	exigir(t, erro)
	if len(todos) != 3 || todos[1].Dados().Texto != "pincel" || !todos[1].Dados().Oculto || todos[1].Dados().Vezes != 4 {
		t.Errorf("vieram %d termos", len(todos))
	}
	exigirCategoria(t, repositorio.Ocultar(contexto, "nada disso", true), domain.NaoEncontrado)
	// Ocultar o que já está oculto não é erro.
	exigir(t, repositorio.Ocultar(contexto, "pincel", true))
}
