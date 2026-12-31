package cliente

import (
	"strings"
	"testing"
	"time"
)

var agora = time.Date(2026, 12, 27, 12, 0, 0, 0, time.UTC)

func TestLinkValeUmaVezENoPrazo(t *testing.T) {
	criar := func() *Acesso {
		acesso, erro := CriarAcessoPorLink("codigo", " Maria@Exemplo.com ", Destino{Volta: "/carrinho"}, agora)
		if erro != nil {
			t.Fatal(erro)
		}
		return acesso
	}
	acesso := criar()
	if dados := acesso.Dados(); dados.Email != "maria@exemplo.com" || dados.Volta != "/carrinho" || strings.Contains(dados.Codigo, "codigo") {
		t.Errorf("%+v", dados)
	}
	if erro := acesso.Usar(PorLink, agora.Add(time.Hour-time.Second)); erro != nil {
		t.Errorf("no prazo: %v", erro)
	}
	if acesso.Usar(PorLink, agora.Add(time.Minute)) == nil {
		t.Error("o link serviu duas vezes")
	}
	if criar().Usar(PorLink, agora.Add(time.Hour)) == nil {
		t.Error("o link vencido serviu")
	}
	if criar().Usar(PorGoogle, agora) == nil {
		t.Error("o link serviu como se fosse do Google")
	}
	if CriarAcessoPorGoogle("estado", Destino{Volta: "/"}, agora).Usar(PorGoogle, agora.Add(15*time.Minute)) == nil {
		t.Error("a volta do Google não venceu")
	}
	if _, erro := CriarAcessoPorLink("codigo", "maria", Destino{Volta: ""}, agora); erro == nil {
		t.Error("aceitou e-mail errado")
	}
}

func TestVoltaSoParaALoja(t *testing.T) {
	for texto, esperado := range map[string]string{
		"/produto/cisnes?cor=azul": "/produto/cisnes?cor=azul", "/": "/", "": "/conta", "https://outro.test": "/conta", "//outro.test": "/conta",
		`/\outro.test`: "/conta", "/\t/outro.test": "/conta", "/entrar/abc": "/conta", "javascript:alert(1)": "/conta", "/" + strings.Repeat("a", 300): "/conta",
	} {
		if volta := CriarVolta(texto); volta != esperado {
			t.Errorf("%q virou %q", texto, volta)
		}
	}
}

func TestSessaoVence(t *testing.T) {
	sessao := CriarSessao("codigo", "1", agora)
	if !sessao.Vale(agora.Add(DuracaoDaSessao-time.Second)) || sessao.Vale(agora.Add(DuracaoDaSessao)) {
		t.Error("a sessão não respeita o prazo")
	}
}

func TestEmailDoLinkNaoMostraOutrosDados(t *testing.T) {
	acesso, _ := CriarAcessoPorLink("SECRETO", "maria@exemplo.com", Destino{Volta: "/"}, agora)
	mensagem := acesso.EscreverLink("SECRETO", "https://loja.test")
	if mensagem.Para != "maria@exemplo.com" || mensagem.Botao.Endereco != "https://loja.test/entrar/SECRETO" || strings.Contains(mensagem.Chave, "SECRETO") {
		t.Errorf("%+v", mensagem)
	}
}

func TestClienteSemNomeCompleto(t *testing.T) {
	for nome, esperado := range map[string]string{"": "", "Maria": "", " Maria  Silva ": "Maria Silva"} {
		novo, erro := CriarCliente(Dados{ID: "1", Email: "MARIA@exemplo.com", Nome: nome})
		if erro != nil || novo.Dados().Nome != esperado || novo.Dados().Email != "maria@exemplo.com" {
			t.Errorf("%q: %+v %v", nome, novo, erro)
		}
	}
}
