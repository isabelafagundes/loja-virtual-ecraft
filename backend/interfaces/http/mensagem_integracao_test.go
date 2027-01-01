package http

import (
	"context"
	"strings"
	"testing"
	"time"

	"ecraft/backend/application/component"
	"ecraft/backend/domain/contato"
	"ecraft/backend/domain/mensagem"
)

func TestMensagensDeContato(t *testing.T) {
	c := abrirCaixa(t)
	ana := abrirPainel(t, c)
	entrada := &caixaDeEntrada{}
	c.opcoes.Mensagens.Email = entrada
	mandar := func(texto, site string, status int) string {
		return pedir(t, c.rotas, "POST", "/api/mensagens", emJSON(t, map[string]any{"nome": "Maria", "email": "maria@exemplo.com", "assunto": "troca", "pedido": 1001, "texto": texto, "site": site, "id": 99, "responsavel": "Invasor"}), status, nil)
	}
	campoErrado(t, mandar(" ", "", 422), "texto")
	mandar("compre aqui", "https://spam.example", 204)
	mandar("<b>Quero trocar</b>", "", 204)
	mandar("Outra", "", 204)

	var lista []mensagem.Dados
	ana.pedir("GET", "/api/painel/mensagens", nil, 200, &lista)
	if len(lista) != 2 || lista[0].Texto != "Outra" || lista[1].Texto != "<b>Quero trocar</b>" || lista[1].Pedido != 1001 || lista[1].Responsavel != "" {
		t.Fatalf("a do programa some, e as outras chegam inteiras: %+v", lista)
	}
	var inicio component.InicioDoPainel
	ana.pedir("GET", "/api/painel/inicio", nil, 200, &inicio)
	if inicio.Mensagens != 2 {
		t.Error(inicio.Mensagens)
	}

	// Sem o e-mail da loja não há para onde avisar. Quando ele aparece, sai um só para as duas.
	avisar := func() {
		t.Helper()
		if erro := c.opcoes.Mensagens.Avisar(context.Background()); erro != nil {
			t.Fatal(erro)
		}
	}
	avisar()
	if len(entrada.chaves) != 0 {
		t.Error(entrada.chaves)
	}
	ana.pedir("PUT", "/api/painel/contato", contato.Dados{Email: "loja@exemplo.com"}, 204, nil)
	avisar()
	avisar()
	if len(entrada.chaves) != 1 {
		t.Error(entrada.chaves)
	}

	ana.pedir("PUT", "/api/painel/mensagens/"+emJSON(t, lista[0].ID), map[string]bool{"respondida": true}, 204, nil)
	ana.pedir("PUT", "/api/painel/mensagens/abc", map[string]bool{"respondida": true}, 404, nil)
	ana.pedir("GET", "/api/painel/mensagens", nil, 200, &lista)
	if lista[0].Texto != "<b>Quero trocar</b>" || lista[1].Responsavel != "Ana" || lista[1].RespondidaEm.IsZero() {
		t.Errorf("as sem resposta vêm primeiro: %+v", lista)
	}
	ana.pedir("DELETE", "/api/painel/mensagens/"+emJSON(t, lista[0].ID), nil, 204, nil)
	ana.pedir("GET", "/api/painel/mensagens", nil, 200, &lista)
	if len(lista) != 1 {
		t.Errorf("%+v", lista)
	}
}

func TestLimiteDeMensagens(t *testing.T) {
	c := abrirCaixa(t)
	corpo := `{"nome":"Maria","email":"maria@exemplo.com","assunto":"duvida","texto":"Oi"}`
	errado := strings.Replace(corpo, "duvida", "nada", 1)
	for range component.EnviosPorHora {
		// Errar um campo não gasta o limite.
		pedir(t, c.rotas, "POST", "/api/mensagens", errado, 422, nil)
		pedir(t, c.rotas, "POST", "/api/mensagens", corpo, 204, nil)
	}
	if resposta := pedir(t, c.rotas, "POST", "/api/mensagens", corpo, 429, nil); !strings.Contains(resposta, "MUITAS_TENTATIVAS") {
		t.Error(resposta)
	}
	quantas, erro := c.opcoes.Mensagens.Mensagens.ContarSemResposta(context.Background())
	if erro != nil || quantas != component.EnviosPorHora {
		t.Error(quantas, erro)
	}
	// Uma mensagem velha não gera aviso atrasado.
	if novas, erro := c.opcoes.Mensagens.Mensagens.ObterPorAvisar(context.Background(), time.Now().Add(24*time.Hour)); erro != nil || len(novas) != 0 {
		t.Error(novas, erro)
	}
}
