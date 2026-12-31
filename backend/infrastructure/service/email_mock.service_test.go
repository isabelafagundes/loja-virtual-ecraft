package service

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"ecraft/backend/domain/pedido"
)

func TestEmailSimuladoGravaNaPasta(t *testing.T) {
	pasta := filepath.Join(t.TempDir(), "emails")
	mensagem := pedido.Mensagem{
		Chave: "pedido-1-recebido-1", Para: "maria@exemplo.com", Assunto: "Pedido 1", Titulo: `<script>alert(1)</script>`,
		Paragrafos: []string{"Olá & bem-vinda"}, Itens: []string{"1 x Caneta"}, Botao: pedido.Botao{Nome: "Ver", Endereco: "https://loja.test/pedido/abc"},
	}
	if erro := (&EmailMockService{Pasta: pasta}).Enviar(context.Background(), mensagem); erro != nil {
		t.Fatal(erro)
	}
	html, erro := os.ReadFile(filepath.Join(pasta, "pedido-1-recebido-1.html"))
	if erro != nil || strings.Contains(string(html), "<script>") || !strings.Contains(string(html), `href="https://loja.test/pedido/abc"`) || !strings.Contains(string(html), "Olá &amp; bem-vinda") {
		t.Errorf("%v %s", erro, html)
	}
	texto, erro := os.ReadFile(filepath.Join(pasta, "pedido-1-recebido-1.txt"))
	if erro != nil || !strings.HasPrefix(string(texto), "Para: maria@exemplo.com\nAssunto: Pedido 1\n") || !strings.Contains(string(texto), "- 1 x Caneta") {
		t.Errorf("%v %s", erro, texto)
	}
}
