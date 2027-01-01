package http

import (
	"strings"
	"testing"

	"ecraft/backend/application/component"
	"ecraft/backend/domain/carrinho"
	"ecraft/backend/domain/pedido"
	"ecraft/backend/domain/vitrine"
)

func (n *navegador) conta() component.ResumoConta {
	n.t.Helper()
	var conta component.ResumoConta
	n.pedir("GET", "/api/conta", nil, 200, &conta)
	return conta
}

func enderecoDeTeste(numero string) map[string]any {
	return map[string]any{"cep": "01001-000", "rua": "Praça da Sé", "numero": numero, "bairro": "Sé", "cidade": "São Paulo", "estado": "SP"}
}

func TestMinhaConta(t *testing.T) {
	c := abrirCaixa(t)
	codigo := c.comprar() // como visitante, com maria@exemplo.com
	maria, joana := abrirNavegador(t, c.rotas), abrirNavegador(t, c.rotas)
	maria.entrar("Maria@Exemplo.com")
	joana.entrar("joana@exemplo.com")

	t.Run("vê o que comprou sem conta, e ninguém mais vê", func(t *testing.T) {
		pedidos := maria.conta().Pedidos
		if len(pedidos) != 1 || pedidos[0].Codigo != codigo || pedidos[0].Pecas != 2 || pedidos[0].Total != 46_70 || pedidos[0].Foto.Arquivo == "" {
			t.Errorf("%+v", pedidos)
		}
		parecida := abrirNavegador(t, c.rotas)
		parecida.entrar("mária@exemplo.com")
		if len(joana.conta().Pedidos) != 0 || len(parecida.conta().Pedidos) != 0 {
			t.Error("um pedido apareceu para outra pessoa")
		}
	})
	t.Run("sem entrar, tudo é recusado", func(t *testing.T) {
		visitante := abrirNavegador(t, c.rotas)
		for _, rota := range []string{"GET /api/conta", "DELETE /api/conta", "PUT /api/conta/dados", "POST /api/conta/enderecos", "PUT /api/conta/enderecos/x", "DELETE /api/conta/enderecos/x", "GET /api/conta/favoritos", "PUT /api/conta/favoritos/cisnes", "DELETE /api/conta/favoritos/cisnes", "PUT /api/conta/carrinho"} {
			metodo, endereco, _ := strings.Cut(rota, " ")
			visitante.pedir(metodo, endereco, map[string]any{}, 401, nil)
		}
	})
	t.Run("dados e endereços", func(t *testing.T) {
		maria.pedir("PUT", "/api/conta/dados", map[string]string{"nome": "Maria Exemplo", "telefone": "(11) 90000-0000"}, 204, nil)
		if texto := maria.pedir("PUT", "/api/conta/dados", map[string]string{"nome": "Maria"}, 422, nil); !strings.Contains(texto, `"campo":"nome"`) {
			t.Error(texto)
		}
		maria.pedir("POST", "/api/conta/enderecos", enderecoDeTeste("10"), 204, nil)
		maria.pedir("POST", "/api/conta/enderecos", enderecoDeTeste("20"), 204, nil)
		conta := maria.conta()
		if conta.Nome != "Maria Exemplo" || conta.Telefone != "11900000000" || len(conta.Enderecos) != 2 || !conta.Enderecos[0].Principal {
			t.Fatalf("%+v", conta)
		}
		segundo := conta.Enderecos[1]
		// O endereço de uma cliente não pode ser mexido por outra.
		joana.pedir("PUT", "/api/conta/enderecos/"+segundo.ID, enderecoDeTeste("1"), 404, nil)
		joana.pedir("DELETE", "/api/conta/enderecos/"+segundo.ID, nil, 404, nil)
		mudado := enderecoDeTeste("21")
		mudado["principal"] = true
		maria.pedir("PUT", "/api/conta/enderecos/"+segundo.ID, mudado, 204, nil)
		maria.pedir("DELETE", "/api/conta/enderecos/"+conta.Enderecos[0].ID, nil, 204, nil)
		if sobrou := maria.conta().Enderecos; len(sobrou) != 1 || sobrou[0].Numero != "21" || !sobrou[0].Principal {
			t.Errorf("%+v", sobrou)
		}
	})
	t.Run("favoritos", func(t *testing.T) {
		maria.pedir("PUT", "/api/conta/favoritos/cisnes", nil, 204, nil)
		maria.pedir("PUT", "/api/conta/favoritos/caneta-rosa", nil, 204, nil)
		maria.pedir("PUT", "/api/conta/favoritos/nao-existe", nil, 404, nil)
		var guardados []vitrine.ResumoProduto
		maria.pedir("GET", "/api/conta/favoritos", nil, 200, &guardados)
		if len(guardados) != 2 || guardados[0].Endereco != "caneta-rosa" {
			t.Errorf("%+v", guardados)
		}
		maria.pedir("DELETE", "/api/conta/favoritos/caneta-rosa", nil, 204, nil)
		if visto := maria.sessao().Favoritos; len(visto) != 1 || visto[0] != "cisnes" || len(joana.sessao().Favoritos) != 0 {
			t.Errorf("%v", visto)
		}
	})
	t.Run("favorita ao entrar, e um produto inventado não atrapalha", func(t *testing.T) {
		for _, favorito := range []string{"nao-existe", "caneta-rosa"} {
			var resposta struct{ LinkSimulado string }
			joana.pedir("POST", "/api/conta/link", map[string]string{"email": "joana@exemplo.com", "favorito": favorito}, 200, &resposta)
			joana.pedir("POST", "/api/conta/entrar", map[string]string{"codigo": strings.TrimPrefix(resposta.LinkSimulado, "/entrar/")}, 200, nil)
		}
		if visto := joana.sessao().Favoritos; len(visto) != 1 || visto[0] != "caneta-rosa" {
			t.Errorf("%v", visto)
		}
	})
}

func TestExcluirConta(t *testing.T) {
	c := abrirCaixa(t)
	avancar := func(codigo string, vezes int) {
		for range vezes {
			pedir(t, c.rotas, "POST", "/api/simulacao/"+codigo+"/avancar", "", 204, nil)
		}
	}
	entregue := c.comprar()
	c.pagar(entregue, pedido.Cartao, false)
	avancar(entregue, 3)
	c.esperar(entregue, pedido.Entregue, 1)

	maria := abrirNavegador(t, c.rotas)
	maria.entrar("maria@exemplo.com", carrinho.Item{SKU: c.sku, Quantidade: 1})
	outraAba := abrirNavegador(t, c.rotas)
	outraAba.entrar("maria@exemplo.com")
	maria.pedir("PUT", "/api/conta/dados", map[string]string{"nome": "Maria Exemplo", "telefone": "11900000000"}, 204, nil)
	maria.pedir("POST", "/api/conta/enderecos", enderecoDeTeste("10"), 204, nil)
	maria.pedir("PUT", "/api/conta/favoritos/cisnes", nil, 204, nil)
	pedir(t, c.rotas, "POST", "/api/mensagens", `{"nome":"Maria","email":"Maria@Exemplo.com","assunto":"duvida","texto":"Oi"}`, 204, nil)

	// Um pedido ainda a caminho: a loja precisa do e-mail até entregar.
	if _, erro := c.banco.Exec("UPDATE estoque SET saldo = 10 WHERE sku = ?", c.sku); erro != nil {
		t.Fatal(erro)
	}
	aCaminho := c.comprar()
	c.pagar(aCaminho, pedido.Cartao, false)

	maria.pedir("DELETE", "/api/conta", nil, 204, nil)
	if restam, erro := c.opcoes.Mensagens.Mensagens.ContarSemResposta(t.Context()); erro != nil || restam != 0 {
		t.Error("as mensagens dela também saem:", restam, erro)
	}
	if len(maria.cookies) != 0 || outraAba.sessao().Entrou {
		t.Error("alguma sessão continuou")
	}
	contar := func(consulta string) int {
		t.Helper()
		var quantos int
		if erro := c.banco.QueryRow(consulta).Scan(&quantos); erro != nil {
			t.Fatal(erro)
		}
		return quantos
	}
	for _, tabela := range []string{"cliente", "sessao", "acesso", "cliente_carrinho", "cliente_endereco", "cliente_favorito"} {
		if contar("SELECT COUNT(*) FROM "+tabela) != 0 {
			t.Errorf("sobrou algo em %s", tabela)
		}
	}
	// Do entregue ficam só os dados da venda, e o link antigo deixa de abrir.
	if contar("SELECT COUNT(*) FROM pedido WHERE email = '' AND telefone = '' AND cpf <> '' AND codigo = '"+entregue+"'") != 1 {
		t.Error("o pedido entregue não foi limpo")
	}
	pedir(t, c.rotas, "GET", "/api/pedidos/"+entregue, "", 404, nil)
	pedir(t, c.rotas, "GET", "/api/pedidos/"+aCaminho, "", 200, nil)
	if erro := c.opcoes.Conta.Limpar(t.Context()); erro != nil || contar("SELECT COUNT(*) FROM pedido WHERE email <> ''") != 1 {
		t.Errorf("limpou antes da hora: %v", erro)
	}
	// Quem entrar de novo com o e-mail começa do zero.
	maria.entrar("maria@exemplo.com")
	if conta := maria.conta(); conta.Nome != "" || len(conta.Pedidos) != 0 || len(conta.Enderecos) != 0 || len(maria.sessao().Carrinho) != 0 {
		t.Errorf("%+v", conta)
	}
	avancar(aCaminho, 3)
	if erro := c.opcoes.Conta.Limpar(t.Context()); erro != nil || contar("SELECT COUNT(*) FROM pedido WHERE email <> ''") != 0 {
		t.Errorf("não limpou depois de entregar: %v", erro)
	}
}
