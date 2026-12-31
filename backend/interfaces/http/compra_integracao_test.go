package http

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	"ecraft/backend/domain/pedido"
	"ecraft/backend/domain/produto"
	"ecraft/backend/infrastructure/repo"
	"ecraft/backend/infrastructure/service"
)

// compraDeTeste leva dois cisnes para o CEP da Sé: 2 x 15,90 mais 14,90 de entrega.
func compraDeTeste(sku, chave string) map[string]any {
	return map[string]any{
		"chave": "chave-do-navegador-" + chave, "servico": "economica", "totalVistoCentavos": 46_70, "itens": []map[string]any{{"sku": sku, "quantidade": 2}},
		"comprador": map[string]any{"nome": "Maria Aparecida Exemplo", "email": "maria@exemplo.com", "cpf": "123.456.789-09", "telefone": "(11) 90000-0000"},
		"destino":   map[string]any{"cep": "01001-000", "rua": "Praça da Sé", "numero": "10", "complemento": "", "bairro": "Sé", "cidade": "São Paulo", "estado": "SP"},
	}
}

func emJSON(t *testing.T, valor any) string {
	t.Helper()
	conteudo, erro := json.Marshal(valor)
	if erro != nil {
		t.Fatal(erro)
	}
	return string(conteudo)
}

func TestCompraNaAPI(t *testing.T) {
	contexto := context.Background()
	banco, rotas := lojaMySQL(t)
	produtos, estoques := repo.NovoProdutoMySQLRepo(banco), repo.NovoEstoqueMySQLRepo(banco)
	if erro := repo.CarregarExemplo(contexto, time.Now(), repo.NovoDepartamentoMySQLRepo(banco), produtos, estoques); erro != nil {
		t.Fatal(erro)
	}
	cisnes, erro := produtos.ObterPorEndereco(contexto, "cisnes")
	if erro != nil {
		t.Fatal(erro)
	}
	sku := cisnes.Dados().Variacoes[0].SKU
	disponivel := func() int {
		achado, erro := estoques.ObterPorSKU(contexto, sku)
		if erro != nil {
			t.Fatal(erro)
		}
		return achado.Disponivel()
	}
	type erroDaAPI struct{ Codigo, Mensagem, Campo string }
	recusar := func(t *testing.T, status int, codigo, campo string, mudar func(map[string]any)) {
		t.Helper()
		compra := compraDeTeste(sku, "recusada")
		mudar(compra)
		var recusa erroDaAPI
		pedir(t, rotas, "POST", "/api/pedidos", emJSON(t, compra), status, &recusa)
		if recusa.Codigo != codigo || recusa.Campo != campo || recusa.Mensagem == "" {
			t.Errorf("%+v", recusa)
		}
	}
	dentro := func(grupo, campo string, valor any) func(map[string]any) {
		return func(compra map[string]any) { compra[grupo].(map[string]any)[campo] = valor }
	}

	t.Run("dados errados dizem o campo", func(t *testing.T) {
		recusar(t, 422, "DADO_ERRADO", "cpf", dentro("comprador", "cpf", "11111111111"))
		recusar(t, 422, "DADO_ERRADO", "email", dentro("comprador", "email", "maria"))
		recusar(t, 422, "DADO_ERRADO", "cep", dentro("destino", "cep", "1"))
		recusar(t, 422, "DADO_ERRADO", "numero", dentro("destino", "numero", ""))
		recusar(t, 422, "PEDIDO_INVALIDO", "", func(compra map[string]any) { compra["itens"] = []any{} })
		recusar(t, 422, "PEDIDO_INVALIDO", "", func(compra map[string]any) { compra["chave"] = "curta" })
		pedir(t, rotas, "POST", "/api/pedidos", "{", 400, nil)
	})
	t.Run("frete, total e quantidade adulterados", func(t *testing.T) {
		recusar(t, 409, "COMPRA_MUDOU", "", func(compra map[string]any) { compra["servico"] = "gratis" })
		recusar(t, 409, "COMPRA_MUDOU", "", func(compra map[string]any) { compra["servico"] = "" })
		recusar(t, 409, "COMPRA_MUDOU", "", func(compra map[string]any) { compra["totalVistoCentavos"] = 1 })
		recusar(t, 409, "COMPRA_MUDOU", "", func(compra map[string]any) { compra["servico"] = "rapida" })
		recusar(t, 409, "COMPRA_MUDOU", "", func(compra map[string]any) { compra["itens"] = []map[string]any{{"sku": sku, "quantidade": 9}} })
		recusar(t, 409, "COMPRA_MUDOU", "", func(compra map[string]any) { compra["itens"] = []map[string]any{{"sku": "NADA", "quantidade": 1}} })
		if disponivel() != 3 {
			t.Error("uma recusa reservou peças")
		}
	})
	t.Run("compra, repete o envio e acompanha sem ver o CPF", func(t *testing.T) {
		compra := compraDeTeste(sku, "certa")
		// Um preço mandado pelo navegador é ignorado.
		compra["itens"].([]map[string]any)[0]["precoCentavos"] = 1
		var primeiro, segundo pedido.ResumoPedido
		pedir(t, rotas, "POST", "/api/pedidos", emJSON(t, compra), 200, &primeiro)
		pedir(t, rotas, "POST", "/api/pedidos", emJSON(t, compra), 200, &segundo)
		if primeiro.Codigo != segundo.Codigo || len(primeiro.Codigo) < 24 || primeiro.Total != 46_70 || primeiro.Entrega.Valor != 14_90 || disponivel() != 1 {
			t.Errorf("%+v", primeiro)
		}
		texto := pedir(t, rotas, "GET", "/api/pedidos/"+primeiro.Codigo, "", 200, nil)
		for _, segredo := range []string{"123456789", "123.456", "900000000", "Aparecida", "chave-do"} {
			if strings.Contains(texto, segredo) {
				t.Errorf("a página pública mostra %q: %s", segredo, texto)
			}
		}
		// O nome e o preço ficam os do dia da compra.
		dados := cisnes.Dados()
		dados.Nome, dados.Variacoes[0].Preco = "Outro nome", 99_00
		if erro := produtos.Salvar(contexto, produto.CarregarProduto(dados)); erro != nil {
			t.Fatal(erro)
		}
		if depois := pedir(t, rotas, "GET", "/api/pedidos/"+primeiro.Codigo, "", 200, nil); depois != texto {
			t.Errorf("o pedido mudou: %s", depois)
		}
		pedir(t, rotas, "GET", "/api/pedidos/1001", "", 404, nil)
	})
	t.Run("frete fora do ar não vende", func(t *testing.T) {
		opcoes := opcoesMySQL(banco)
		opcoes.Compra.Carrinho = carrinhoDeTeste(opcoes.Vitrine, &service.FreteMockService{ForaDoAr: true})
		pedir(t, novasRotas(opcoes), "POST", "/api/pedidos", emJSON(t, compraDeTeste(sku, "sem-frete")), http.StatusServiceUnavailable, nil)
	})
	t.Run("CEP achado, inexistente e fora do ar", func(t *testing.T) {
		if texto := pedir(t, rotas, "GET", "/api/cep/01001-000", "", 200, nil); texto != `{"rua":"Praça da Sé","bairro":"Sé","cidade":"São Paulo","estado":"SP"}` {
			t.Error(texto)
		}
		pedir(t, rotas, "GET", "/api/cep/99999999", "", 404, nil)
		pedir(t, rotas, "GET", "/api/cep/88888888", "", 503, nil)
		pedir(t, rotas, "GET", "/api/cep/123", "", 422, nil)
	})
}
