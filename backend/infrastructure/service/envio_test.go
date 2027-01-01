package service

import (
	"bytes"
	"context"
	"fmt"
	"strconv"
	"strings"
	"testing"

	"ecraft/backend/domain/pedido"
)

func TestNotaLocal(t *testing.T) {
	contexto, notas := context.Background(), &NotaLocalService{Pasta: t.TempDir()}
	for _, errado := range []string{"", "<html>", " %PDF-1.4"} {
		if _, erro := notas.Guardar(contexto, []byte(errado)); erro == nil {
			t.Errorf("aceitou %q", errado)
		}
	}
	nome, erro := notas.Guardar(contexto, []byte("%PDF-1.4 nota"))
	if erro != nil {
		t.Fatal(erro)
	}
	if lido, erro := notas.Abrir(contexto, nome); erro != nil || string(lido) != "%PDF-1.4 nota" {
		t.Errorf("%q %v", lido, erro)
	}
	for _, errado := range []string{"", ".", "..", "../" + nome, `..\` + nome, "/etc/passwd", "outra.pdf"} {
		if _, erro := notas.Abrir(contexto, errado); erro == nil {
			t.Errorf("abriu %q", errado)
		}
	}
}

func TestEtiquetaSimuladaEhUmPDF(t *testing.T) {
	dados := pedido.Dados{Numero: 1001, Comprador: pedido.Comprador{Nome: "José (Zé) " + strings.Repeat("Conceição ", 8)}, Destino: pedido.Endereco{CEP: "01001000", Rua: "Praça da Sé", Cidade: "São Paulo 日", Estado: "SP"}}
	arquivo, erro := (&EtiquetaMockService{}).Imprimir(context.Background(), dados)
	if erro != nil || !bytes.HasPrefix(arquivo, []byte("%PDF-")) || !bytes.Contains(arquivo, []byte(`Jos\351 \050Z\351\051`)) {
		t.Fatalf("%v %s", erro, arquivo)
	}
	// Cada posição do índice precisa apontar para o começo da sua parte.
	texto := string(arquivo)
	inicio, _ := strconv.Atoi(strings.Fields(texto[strings.LastIndex(texto, "startxref"):])[1])
	for posicao, linha := range strings.Split(texto[inicio:], "\n")[3:8] {
		lugar, _ := strconv.Atoi(linha[:10])
		if !strings.HasPrefix(texto[lugar:], fmt.Sprintf("%d 0 obj", posicao+1)) {
			t.Errorf("parte %d fora do lugar", posicao+1)
		}
	}
}
