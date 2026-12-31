package repo

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"ecraft/backend/domain/estoque"
	"ecraft/backend/domain/pedido"
	"ecraft/backend/domain/produto"
	"ecraft/backend/infrastructure/banco/bancoteste"
)

func novoPedido(t *testing.T, chave int, itens ...pedido.Item) *pedido.Pedido {
	t.Helper()
	novo, erro := pedido.CriarPedido(pedido.Dados{
		Codigo: fmt.Sprintf("codigo-de-acompanhamento-%d", chave), Chave: fmt.Sprintf("chave-do-navegador-%d", chave), ParcelasMaximas: 3,
		Comprador: pedido.Comprador{Nome: "Maria Exemplo", Email: "maria@exemplo.com", CPF: "12345678909", Telefone: "11900000000"},
		Destino:   pedido.Endereco{CEP: "01001000", Rua: "Praça da Sé", Numero: "SN", Complemento: "Casa 2", Bairro: "Sé", Cidade: "São Paulo", Estado: "SP"},
		Entrega:   pedido.Entrega{Servico: "economica", Nome: "Econômica", Valor: 14_90, DiasMinimos: 5, DiasMaximos: 7}, Itens: itens,
	}, time.Date(2026, 12, 27, 12, 0, 0, 0, time.UTC), 30*time.Minute)
	if erro != nil {
		t.Fatal(erro)
	}
	return novo
}

func itemDePedido(sku string, quantidade int) pedido.Item {
	return pedido.Item{ProdutoID: "p-" + strings.ToLower(sku), SKU: sku, Endereco: "stencil", Nome: "Stencil " + sku, RotuloOpcao: "Tamanho", Opcao: "20 cm",
		Foto: produto.Foto{Arquivo: "a.webp", Descricao: "Flores"}, Preco: 24_90, Quantidade: quantidade}
}

func criarEstoques(t *testing.T, aberto *sql.DB, saldos map[string]int) *EstoqueMySQLRepo {
	t.Helper()
	bancoteste.Limpar(t, aberto)
	estoques := NovoEstoqueMySQLRepo(aberto)
	for sku, saldo := range saldos {
		if erro := estoques.Criar(context.Background(), estoque.CarregarEstoque(estoque.Dados{SKU: sku, Saldo: saldo})); erro != nil {
			t.Fatal(erro)
		}
	}
	return estoques
}

func disponivel(t *testing.T, estoques *EstoqueMySQLRepo, sku string) int {
	t.Helper()
	achado, erro := estoques.ObterPorSKU(context.Background(), sku)
	if erro != nil {
		t.Fatal(erro)
	}
	return achado.Disponivel()
}

func contar(t *testing.T, aberto *sql.DB, tabela string) int {
	t.Helper()
	var total int
	if erro := aberto.QueryRow("SELECT COUNT(*) FROM " + tabela).Scan(&total); erro != nil {
		t.Fatal(erro)
	}
	return total
}

func TestPedidoMySQL(t *testing.T) {
	aberto, contexto := bancoteste.Abrir(t, "pedido"), context.Background()
	fechamento, pedidos := NovoFechamentoPedidoMySQLService(aberto), NovoPedidoMySQLRepo(aberto)

	t.Run("grava, reserva e lê igual", func(t *testing.T) {
		estoques := criarEstoques(t, aberto, map[string]int{"A": 5, "B": 2})
		gravado, erro := fechamento.Fechar(contexto, novoPedido(t, 1, itemDePedido("B", 2), itemDePedido("a", 1)))
		if erro != nil {
			t.Fatal(erro)
		}
		lido, erro := pedidos.ObterPorCodigo(contexto, gravado.Dados().Codigo)
		if erro != nil || !reflect.DeepEqual(lido.Dados(), gravado.Dados()) || gravado.Dados().Numero < 1001 {
			t.Errorf("%v\ngravado %+v\nlido    %+v", erro, gravado.Dados(), lido.Dados())
		}
		if disponivel(t, estoques, "A") != 4 || disponivel(t, estoques, "B") != 0 {
			t.Error("as peças não foram reservadas")
		}
	})

	t.Run("repetir o envio não cria dois pedidos", func(t *testing.T) {
		estoques := criarEstoques(t, aberto, map[string]int{"A": 5})
		numeros := make([]int, 8)
		var espera sync.WaitGroup
		for posicao := range numeros {
			espera.Go(func() {
				repetido := novoPedido(t, 7, itemDePedido("A", 1)).Dados()
				repetido.Codigo = fmt.Sprintf("outro-codigo-de-acompanhamento-%d", posicao)
				gravado, erro := fechamento.Fechar(contexto, pedido.CarregarPedido(repetido))
				if erro != nil {
					t.Error(erro)
					return
				}
				numeros[posicao] = gravado.Dados().Numero
			})
		}
		espera.Wait()
		for _, numero := range numeros {
			if numero != numeros[0] || numero == 0 {
				t.Errorf("números diferentes: %v", numeros)
			}
		}
		if contar(t, aberto, "pedido") != 1 || disponivel(t, estoques, "A") != 4 {
			t.Error("o envio repetido criou outro pedido ou outra reserva")
		}
	})

	t.Run("critério 8: vinte pessoas e uma peça, só uma leva", func(t *testing.T) {
		estoques := criarEstoques(t, aberto, map[string]int{"A": 1, "B": 50})
		var espera sync.WaitGroup
		var trava sync.Mutex
		levaram, semEstoque := 0, 0
		for pessoa := range 20 {
			espera.Go(func() {
				// Em ordens trocadas, para provar que um pedido não trava o outro.
				itens := []pedido.Item{itemDePedido("A", 1), itemDePedido("B", 1)}
				if pessoa%2 == 0 {
					itens[0], itens[1] = itens[1], itens[0]
				}
				_, erro := fechamento.Fechar(contexto, novoPedido(t, 100+pessoa, itens...))
				trava.Lock()
				defer trava.Unlock()
				switch {
				case erro == nil:
					levaram++
				case errors.As(erro, new(pedido.SemEstoque)):
					semEstoque++
				default:
					t.Error(erro)
				}
			})
		}
		espera.Wait()
		if levaram != 1 || semEstoque != 19 {
			t.Errorf("%d levaram, %d ficaram sem", levaram, semEstoque)
		}
		if disponivel(t, estoques, "A") != 0 || disponivel(t, estoques, "B") != 49 || contar(t, aberto, "pedido") != 1 || contar(t, aberto, "pedido_item") != 2 {
			t.Error("quem não levou deixou algo gravado")
		}
	})

	t.Run("falha no meio desfaz tudo", func(t *testing.T) {
		estoques := criarEstoques(t, aberto, map[string]int{"A": 5})
		if _, erro := fechamento.Fechar(contexto, novoPedido(t, 1, itemDePedido("A", 1), itemDePedido("SEM-CADASTRO", 1))); !errors.As(erro, new(pedido.SemEstoque)) {
			t.Fatal(erro)
		}
		for _, tabela := range []string{"pedido", "pedido_item", "pedido_historico", "estoque_reserva"} {
			if contar(t, aberto, tabela) != 0 {
				t.Errorf("sobrou algo em %s", tabela)
			}
		}
		gravado, erro := fechamento.Fechar(contexto, novoPedido(t, 1, itemDePedido("A", 1)))
		if erro != nil {
			t.Fatal(erro)
		}
		_, erro = fechamento.Alterar(contexto, gravado.Dados().Codigo, func(atual *pedido.Pedido, prateleira pedido.Prateleira) error {
			if erro := atual.Cancelar(prateleira, "teste", pedido.Loja, time.Now()); erro != nil {
				return erro
			}
			return errors.New("caiu a energia")
		})
		lido, _ := pedidos.ObterPorCodigo(contexto, gravado.Dados().Codigo)
		if erro == nil || lido.Dados().Situacao != pedido.AguardandoPagamento || disponivel(t, estoques, "A") != 4 {
			t.Error("a mudança pela metade ficou gravada")
		}
	})

	t.Run("cancelar devolve as peças uma vez só", func(t *testing.T) {
		estoques := criarEstoques(t, aberto, map[string]int{"A": 5})
		gravado, erro := fechamento.Fechar(contexto, novoPedido(t, 1, itemDePedido("A", 3)))
		if erro != nil {
			t.Fatal(erro)
		}
		cancelar := func(atual *pedido.Pedido, prateleira pedido.Prateleira) error {
			return atual.Cancelar(prateleira, "Prazo vencido", pedido.Loja, time.Now())
		}
		if _, erro := fechamento.Alterar(contexto, gravado.Dados().Codigo, cancelar); erro != nil {
			t.Fatal(erro)
		}
		if _, erro := fechamento.Alterar(contexto, gravado.Dados().Codigo, cancelar); !errors.As(erro, new(pedido.MudancaProibida)) {
			t.Error(erro)
		}
		if disponivel(t, estoques, "A") != 5 || contar(t, aberto, "pedido_historico") != 2 {
			t.Error("o cancelamento não devolveu as peças certas")
		}
		if esperando, erro := pedidos.ObterEsperando(contexto); erro != nil || len(esperando) != 0 {
			t.Errorf("%d esperando, %v", len(esperando), erro)
		}
		if _, erro := fechamento.Alterar(contexto, "nao-existe", cancelar); !errors.As(erro, new(pedido.PedidoNaoEncontrado)) {
			t.Error(erro)
		}
	})

	t.Run("só conta como venda o que foi pago", func(t *testing.T) {
		criarEstoques(t, aberto, map[string]int{"A": 50, "B": 50})
		for posicao, situacao := range []pedido.Situacao{pedido.AguardandoPagamento, pedido.Pago, pedido.Entregue, pedido.Cancelado, pedido.Reembolsado} {
			gravado, erro := fechamento.Fechar(contexto, novoPedido(t, posicao, itemDePedido("A", 1+posicao)))
			if erro != nil {
				t.Fatal(erro)
			}
			if _, erro := aberto.Exec("UPDATE pedido SET situacao = ? WHERE numero = ?", situacao, gravado.Dados().Numero); erro != nil {
				t.Fatal(erro)
			}
		}
		compra := time.Date(2026, 12, 27, 12, 0, 0, 0, time.UTC)
		if vendas, erro := pedidos.ContarPorProduto(contexto, compra); erro != nil || len(vendas) != 1 || vendas["p-a"] != 5 {
			t.Errorf("%v %v", vendas, erro)
		}
		if vendas, erro := pedidos.ContarPorProduto(contexto, compra.Add(time.Second)); erro != nil || len(vendas) != 0 {
			t.Errorf("vendas antigas: %v %v", vendas, erro)
		}
	})
}
