package http

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"

	"ecraft/backend/application/component"
	"ecraft/backend/domain/administrador"
	"ecraft/backend/domain/pedido"
)

// abrirPainel entra como Ana, que é da família.
func abrirPainel(t *testing.T, c *caixa) *navegador {
	t.Helper()
	if erro := c.opcoes.Painel.CadastrarAdministrador(context.Background(), "ana@exemplo.com", "Ana"); erro != nil {
		t.Fatal(erro)
	}
	ana := abrirNavegador(t, c.rotas)
	if entrada := ana.entrar("Ana@exemplo.com"); !entrada.Sessao.Administra {
		t.Fatal("a sessão não diz que ela administra")
	}
	return ana
}

func TestTodaRotaDoPainelRecusaQuemNaoAdministra(t *testing.T) {
	c := abrirCaixa(t)
	padroes := registrarPainel(http.NewServeMux(), c.opcoes.Painel, biscoitos{})
	if len(padroes) < 4 {
		t.Fatalf("achei só %d rotas", len(padroes))
	}
	visitante, maria := abrirNavegador(t, c.rotas), abrirNavegador(t, c.rotas)
	if maria.entrar("maria@exemplo.com").Sessao.Administra {
		t.Error("a cliente não administra")
	}
	for _, padrao := range padroes {
		metodo, endereco, _ := strings.Cut(padrao, " ")
		for strings.Contains(endereco, "{") {
			antes, resto, _ := strings.Cut(endereco, "{")
			_, depois, _ := strings.Cut(resto, "}")
			endereco = antes + "x" + depois
		}
		if corpo := visitante.pedir(metodo, endereco, map[string]string{}, 401, nil); !strings.Contains(corpo, "PRECISA_ENTRAR") {
			t.Error(padrao, corpo)
		}
		if corpo := maria.pedir(metodo, endereco, map[string]string{}, 403, nil); !strings.Contains(corpo, "SEM_ACESSO_AO_PAINEL") {
			t.Error(padrao, corpo)
		}
	}
}

func TestPainelAcesso(t *testing.T) {
	c := abrirCaixa(t)
	ana := abrirPainel(t, c)
	var lista []administrador.Dados
	ana.pedir("POST", "/api/painel/administradores", map[string]string{"email": "Bia@exemplo.com", "nome": "Bia"}, 204, nil)
	ana.pedir("POST", "/api/painel/administradores", map[string]string{"email": "bia@exemplo.com", "nome": "Outra"}, 409, nil)
	if corpo := ana.pedir("POST", "/api/painel/administradores", map[string]string{"email": "bia", "nome": "Bia"}, 422, nil); !strings.Contains(corpo, `"campo":"email"`) {
		t.Error(corpo)
	}
	ana.pedir("GET", "/api/painel/administradores", nil, 200, &lista)
	if len(lista) != 2 || lista[1].Email != "bia@exemplo.com" {
		t.Errorf("%+v", lista)
	}
	bia := abrirNavegador(t, c.rotas)
	bia.entrar("bia@exemplo.com")
	bia.pedir("GET", "/api/painel/inicio", nil, 200, nil)

	ana.pedir("DELETE", "/api/painel/administradores/ana@exemplo.com", nil, 409, nil)
	ana.pedir("DELETE", "/api/painel/administradores/bia@exemplo.com", nil, 204, nil)
	ana.pedir("DELETE", "/api/painel/administradores/bia@exemplo.com", nil, 404, nil)
	// Quem sai da lista perde o acesso na hora, mesmo com a sessão aberta.
	bia.pedir("GET", "/api/painel/inicio", nil, 403, nil)
	if bia.sessao().Administra {
		t.Error("Bia já saiu")
	}

	c.opcoes.Painel.Agora = func() time.Time { return time.Now().Add(7 * 24 * time.Hour) }
	if corpo := ana.pedir("GET", "/api/painel/inicio", nil, 401, nil); !strings.Contains(corpo, "7 dias") {
		t.Error(corpo)
	}
}

func TestPainelInicio(t *testing.T) {
	c := abrirCaixa(t)
	ana := abrirPainel(t, c)
	var inicio component.InicioDoPainel
	ana.pedir("GET", "/api/painel/inicio", nil, 200, &inicio)
	if len(inicio.ParaSeparar) != 0 || len(inicio.EstoqueBaixo) == 0 {
		t.Fatalf("%+v", inicio)
	}
	codigo := c.comprar()
	ana.pedir("GET", "/api/painel/inicio", nil, 200, &inicio)
	if len(inicio.ParaSeparar) != 0 {
		t.Error("pedido sem pagamento não se separa")
	}
	c.pagar(codigo, pedido.Cartao, false)
	c.conferir()
	ana.pedir("GET", "/api/painel/inicio", nil, 200, &inicio)
	if len(inicio.ParaSeparar) != 1 || len(inicio.ParaSeparar[0].Itens) != 1 || inicio.ParaSeparar[0].Itens[0].SKU != c.sku || inicio.ParaSeparar[0].Nome == "" {
		t.Errorf("%+v", inicio.ParaSeparar)
	}
	anterior := 0
	for _, linha := range inicio.EstoqueBaixo {
		if linha.Disponivel < anterior || linha.Disponivel != linha.Saldo-linha.Reservado {
			t.Errorf("fora de ordem: %+v", linha)
		}
		anterior = linha.Disponivel
	}
}
