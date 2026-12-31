package produto

import (
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"
)

func TestDuplicarGeraCodigosNovos(t *testing.T) {
	original := criar(t, func(d *Dados) {
		d.Variacoes = append(d.Variacoes, Variacao{SKU: "avulso", Opcao: "Outro", Preco: 100})
	})
	if erro := original.Publicar(agora); erro == nil {
		t.Fatal("a opção avulsa está sem medidas")
	}
	antes := original.Dados()
	usados := []string{"st-001-2", "avulso-3"}
	copia, erro := original.Duplicar(func(codigo string) bool { return slices.Contains(usados, strings.ToLower(codigo)) })
	if erro != nil {
		t.Fatal(erro)
	}
	var skus []string
	for _, variacao := range copia.Variacoes {
		skus = append(skus, variacao.SKU)
	}
	if copia.Codigo != "ST-001-4" || !reflect.DeepEqual(skus, []string{"ST-001-4-15", "ST-001-4-20", "avulso-4"}) {
		t.Errorf("%s %v", copia.Codigo, skus)
	}
	if copia.ID != "" || copia.Endereco != "" || copia.Situacao != Rascunho || !copia.PublicadoEm.IsZero() || copia.Nome != antes.Nome+" (cópia)" || len(copia.Fotos) != 1 {
		t.Errorf("%+v", copia)
	}
	if !reflect.DeepEqual(original.Dados(), antes) {
		t.Error("o original mudou")
	}
	if _, erro := original.Duplicar(func(string) bool { return true }); !errors.As(erro, new(CopiaNaoFoiPossivel)) {
		t.Error(erro)
	}
}

func TestEditar(t *testing.T) {
	produto := criar(t, nil)
	mudanca := validos()
	mudanca.ID, mudanca.Nome, mudanca.Endereco, mudanca.Situacao, mudanca.Versao = "outro", "Novo", "novo", Publicado, 99
	if erro := produto.Editar(mudanca); erro != nil {
		t.Fatal(erro)
	}
	if d := produto.Dados(); d.ID != "1" || d.Endereco != "novo" || d.Situacao != Rascunho || d.Versao != 0 {
		t.Errorf("%+v", d)
	}
	if erro := produto.MudarSituacao(Publicado, agora); erro != nil {
		t.Fatal(erro)
	}
	mudanca.Endereco = "depois-de-publicado"
	if erro := produto.Editar(mudanca); erro != nil || produto.Dados().Endereco != "novo" {
		t.Errorf("o link publicado mudou: %v", erro)
	}
	mudanca.Fotos = nil
	var incompleto ProdutoIncompleto
	if erro := produto.Editar(mudanca); !errors.As(erro, &incompleto) || !strings.Contains(erro.Error(), "foto") || len(produto.Dados().Fotos) != 1 {
		t.Errorf("ficou na loja sem foto: %v", erro)
	}
	if produto.MudarSituacao("vendido", agora) == nil {
		t.Error("aceitou situação que não existe")
	}
	if erro := produto.MudarSituacao(Arquivado, agora); erro != nil || produto.NaLoja() {
		t.Error(erro)
	}
	// Arquivado pode ficar incompleto.
	if erro := produto.Editar(mudanca); erro != nil {
		t.Error(erro)
	}
}

func TestFotoComNomeMalicioso(t *testing.T) {
	for _, nome := range []string{"../segredo.jpg", "/etc/passwd", `a\b.jpg`, "a.html", "a.svg", "foto.jpg/x", "", "a b.jpg", ".jpg", "a.jpg\n"} {
		dados := validos()
		dados.Fotos = []Foto{{Arquivo: nome}}
		if _, erro := CriarProduto(dados); erro == nil {
			t.Errorf("aceitou %q", nome)
		}
	}
}

func TestEnderecosDaPagina(t *testing.T) {
	if obtido := (Dados{Nome: "Coração", Codigo: "ST-1"}).Enderecos(); !reflect.DeepEqual(obtido, []string{"coracao", "coracao-st-1", "produto-st-1"}) {
		t.Error(obtido)
	}
}
