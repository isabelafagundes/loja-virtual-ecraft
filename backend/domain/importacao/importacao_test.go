package importacao

import (
	"fmt"
	"strings"
	"testing"
	"time"
	"unicode/utf16"

	"ecraft/backend/domain/departamento"
	"ecraft/backend/domain/estoque"
	"ecraft/backend/domain/produto"
)

var agora = time.Date(2026, 12, 31, 12, 0, 0, 0, time.UTC)

const cabecalho = "Código do produto;Nome;Departamento;Subdepartamentos;SKU;Opção (nome);Opção (valor);Preço;Estoque;Peso (g);Largura (cm);Altura (cm);Comprimento (cm);Saldão\n"

func lojaDeTeste(t *testing.T) Loja {
	t.Helper()
	menu, erro := departamento.CriarDepartamento(departamento.Dados{ID: "stencils", Nome: "Stencils", Subdepartamentos: []departamento.Subdepartamento{{ID: "baby", Nome: "Baby"}}})
	if erro != nil {
		t.Fatal(erro)
	}
	canetas, _ := departamento.CriarDepartamento(departamento.Dados{ID: "canetas", Nome: "Canetas de tecido", Ordem: 1})
	cisnes, erro := produto.CriarProduto(produto.Dados{
		ID: "p1", Codigo: "ST-1", Nome: "Cisnes", Endereco: "cisnes", Descricao: "Dois cisnes", Marca: "eCraft", RotuloOpcao: "Tamanho", Departamentos: []string{"stencils"}, Subdepartamentos: []string{"stencils/baby"},
		Fotos:     []produto.Foto{{Arquivo: "a.webp"}},
		Variacoes: []produto.Variacao{{SKU: "ST-1-20", Opcao: "20", Preco: 1590, PesoGramas: 50, LarguraMM: 200, AlturaMM: 5, ComprimentoMM: 200}},
	})
	if erro != nil {
		t.Fatal(erro)
	}
	if erro := cisnes.Publicar(agora); erro != nil {
		t.Fatal(erro)
	}
	guardado := estoque.CarregarEstoque(estoque.Dados{SKU: "ST-1-20", Saldo: 5, Reservas: []estoque.Reserva{{Pedido: "1", Quantidade: 2}}})
	return Loja{Produtos: []*produto.Produto{cisnes}, Departamentos: []*departamento.Departamento{menu, canetas}, Estoques: []*estoque.Estoque{guardado}}
}

func montar(t *testing.T, texto string, criarDepartamentos bool) Plano {
	t.Helper()
	planilha, erro := Ler([]byte(texto))
	if erro != nil {
		t.Fatal(erro)
	}
	numero := 0
	return Montar(planilha, lojaDeTeste(t), criarDepartamentos, func() string { numero++; return fmt.Sprint("novo", numero) }, agora)
}

func TestLerCodificacoesESeparadores(t *testing.T) {
	texto := "Código do produto;SKU;Descrição;Preço;Coluna minha\r\nST-9;\"A;1\";\"Linha 1\r\nção – “x”\";24,90;z\r\n;;;;\r\nST-9;B;;;\r\n"
	latin := strings.NewReplacer("ó", "\xf3", "ç", "\xe7", "ã", "\xe3", "–", "\x96", "“", "\x93", "”", "\x94").Replace(texto)
	utf := []byte{0xff, 0xfe}
	for _, letra := range utf16.Encode([]rune(texto)) {
		utf = append(utf, byte(letra), byte(letra>>8))
	}
	for nome, conteudo := range map[string]string{
		"utf-8": texto, "com marca": "\ufeff" + texto, "excel antigo": latin, "utf-16": string(utf),
		"vírgula":   "Código do produto,SKU,Descrição,Preço,Coluna minha\nST-9,A;1,\"Linha 1\nção – “x”\",\"24,90\",z\n,,,,\nST-9,B,,,\n",
		"tabulação": strings.ReplaceAll(strings.ReplaceAll(strings.ReplaceAll(texto, "A;1", "A§1"), ";", "\t"), "§", ";"),
	} {
		planilha, erro := Ler([]byte(conteudo))
		if erro != nil {
			t.Errorf("%s: %v", nome, erro)
			continue
		}
		if len(planilha.Linhas) != 2 || planilha.Linhas[0].Numero != 2 || planilha.Linhas[1].Numero != 5 || len(planilha.Ignoradas) != 1 || planilha.Ignoradas[0] != "Coluna minha" {
			t.Errorf("%s: %+v", nome, planilha)
			continue
		}
		if valores := planilha.Linhas[0].valores; valores[sku] != "A;1" || strings.ReplaceAll(valores[descricao], "\r", "") != "Linha 1\nção – “x”" || valores[preco] != "24,90" {
			t.Errorf("%s: %q", nome, valores)
		}
	}
	comSeparador, erro := Ler([]byte("sep=;\n" + texto))
	if erro != nil || comSeparador.Linhas[0].Numero != 3 {
		t.Errorf("%+v, %v", comSeparador, erro)
	}
}

func TestPlanilhaQueNaoAbre(t *testing.T) {
	for conteudo, trecho := range map[string]string{
		"": "vazia", "PK\x03\x04resto": "arquivo do Excel", "\x89PNG\x00\x00": "não é uma planilha", "Nome;SKU\na;b": "Falta a coluna Código do produto", "Código;Nome\na;b": "Falta a coluna SKU",
		"Código;SKU": "só tem os títulos", "Código;SKU\n;;\n": "só tem os títulos", "Código;Código do produto;SKU\na;b;c": "duas vezes", "Código;SKU\na;\"b\nc;d\n": "aspas",
		"Código;SKU\n" + strings.Repeat("a;b\n", maximoLinhas+1): "mais de 2000",
	} {
		if _, erro := Ler([]byte(conteudo)); erro == nil || !strings.Contains(erro.Error(), trecho) {
			t.Errorf("%.30q: %v", conteudo, erro)
		}
	}
}

func TestLerNumero(t *testing.T) {
	for _, caso := range []struct {
		texto    string
		casas    int
		esperado int
		certo    bool
	}{
		{"24,90", 2, 2490, true}, {"24,9", 2, 2490, true}, {"24", 2, 2400, true}, {"24.90", 2, 2490, true}, {"R$ 1.234,56", 2, 123456, true}, {"1.234", 0, 1234, true}, {"20,5", 1, 205, true},
		{"10,00", 0, 10, true}, {"0", 0, 0, true}, {"24,905", 2, 0, false}, {"-5", 0, 0, false}, {"1,5", 0, 0, false}, {"dez", 0, 0, false}, {"1.23,4", 2, 0, false}, {"99999999999", 2, 0, false},
	} {
		if valor, certo := lerNumero(caso.texto, caso.casas); valor != caso.esperado || certo != caso.certo {
			t.Errorf("%q: %d %v", caso.texto, valor, certo)
		}
	}
}

func TestCadaErroDaLinha(t *testing.T) {
	for linha, trecho := range map[string]string{
		";Sol;Stencils;;A;;;1;;;;;;":                          "Escreva o código do produto",
		"EXEMPLO-1;Sol;Stencils;;A;;;1;;;;;;":                 "linha de exemplo",
		"N;Sol;Stencils;;;;;1;;;;;;":                          "Escreva o SKU",
		"N;Sol;Stencils;;7,89E+12;;;1;;;;;;":                  "Excel encurtou",
		"N;;Stencils;;A;;;1;;;;;;":                            "Informe o nome",
		"N;Sol;;;A;;;1;;;;;;":                                 "pelo menos um departamento",
		"N;Sol;Tecidos;;A;;;1;;;;;;":                          "O departamento Tecidos não existe",
		"N;Sol;Stencils;Centro;A;;;1;;;;;;":                   "O subdepartamento Centro não existe em Stencils",
		"N;Sol;Stencils, Canetas de tecido;Lá;A;;;1;;;;;;":    "Diga de qual departamento",
		"N;Sol;Stencils;Canetas de tecido > Baby;A;;;1;;;;;;": "não está nesta linha",
		"N;Sol;Saldão;;A;;;1;;;;;;":                           "não pode ser criado",
		"N;Sol;Stencils;;A;;;;;;;;;":                          "Escreva o preço",
		"N;Sol;Stencils;;A;;;caro;;;;;;":                      "Não entendemos o preço",
		"N;Sol;Stencils;;A;;;0;;;;;;":                         "preço",
		"N;Sol;Stencils;;A;;;9999999;;;;;;":                   "passa de R$",
		"N;Sol;Stencils;;A;;;1;1,5;;;;;":                      "Não entendemos o estoque",
		"N;Sol;Stencils;;A;;;1;-1;;;;;":                       "Não entendemos o estoque",
		"N;Sol;Stencils;;A;;;1;;0,5;;;;":                      "em Peso (g)",
		"N;Sol;Stencils;;A;;;1;;;abc;;;":                      "em Largura (cm)",
		"N;Sol;Stencils;;A;;;1;;;;;;talvez":                   "sim ou não",
		"N;Sol;Stencils;;ST-1-20;;;1;;;;;;":                   "já é do produto ST-1",
		"ST-1;;;;ST-1-20;;;;1;;;;;":                           "Há 2 em pedidos",
		"ST-1;;;;ST-1-30;;30;20;;;;;;":                        "está na loja: escreva o peso",
		"ST-1;;;;ST-1-30;;20;20;;50;20;1;20;":                 "aparece mais de uma vez",
	} {
		plano := montar(t, cabecalho+linha, false)
		if previa := plano.Linhas[0]; previa.Acao != Rejeitar || !strings.Contains(previa.Motivo, trecho) || len(plano.Produtos) != 0 {
			t.Errorf("%s\n  %+v", linha, previa)
		}
	}
}

func TestLinhaRuimNaoAtrapalhaAsOutras(t *testing.T) {
	plano := montar(t, cabecalho+
		"N;Sol;Stencils;baby;N-1;Tamanho;P;10;3;;;;;sim\n"+
		"n;;;;N-2;;M;caro;;;;;;\n"+
		"N;Lua;;;N-3;;G;12;;;;;;\n"+
		"N;sol;;;N-4;;G;12,5;;;;;;\n"+
		"N;;;;n-1;;GG;12;;;;;;\n", false)
	var acoes []string
	for _, linha := range plano.Linhas {
		acoes = append(acoes, string(linha.Acao))
	}
	if strings.Join(acoes, " ") != "criar rejeitar rejeitar criar rejeitar" {
		t.Fatalf("%+v", plano.Linhas)
	}
	if !strings.Contains(plano.Linhas[2].Motivo, "Nome está diferente da linha 2") || !strings.Contains(plano.Linhas[4].Motivo, "já aparece na linha 2") {
		t.Errorf("%+v", plano.Linhas)
	}
	novo := plano.Produtos[0]
	dados := novo.Produto.Dados()
	if !novo.Novo || dados.Endereco != "sol" || !dados.Saldao || dados.Situacao != produto.Rascunho || len(dados.Variacoes) != 2 || dados.Variacoes[1].Preco != 1250 || dados.Subdepartamentos[0] != "stencils/baby" {
		t.Errorf("%+v", dados)
	}
	if novo.Contagens["n-1"].Saldo != 3 || novo.Contagens["n-4"].Saldo != 0 {
		t.Errorf("%+v", novo.Contagens)
	}

	// As recusadas voltam num arquivo que dá para corrigir e enviar de novo.
	recusadas := plano.Recusadas()
	devolvida, erro := Ler([]byte(strings.ReplaceAll(recusadas, "caro", "11,00")))
	if erro != nil || len(devolvida.Linhas) != 3 || len(devolvida.Ignoradas) != 0 || devolvida.Linhas[0].valores[preco] != "11,00" || !strings.Contains(recusadas, "Linha 3: Não entendemos") {
		t.Errorf("%v\n%s", erro, recusadas)
	}
}

func TestAtualizarMantemOQueEstaVazio(t *testing.T) {
	plano := montar(t, cabecalho+"st-1;Cisnes Novo;;;st-1-20;;;19,90;12;;;;;\nST-1;;;;ST-1-30;;30;29,90;4;80;30;0,5;30;\n", false)
	if plano.Linhas[0].Acao != Atualizar || plano.Linhas[1].Acao != Criar || plano.Linhas[0].SaldoAtual != 5 || plano.Linhas[0].Saldo != 12 || plano.Linhas[0].Opcao != "20" {
		t.Fatalf("%+v", plano.Linhas)
	}
	dados := plano.Produtos[0].Produto.Dados()
	if dados.ID != "p1" || dados.Codigo != "ST-1" || dados.Nome != "Cisnes Novo" || dados.Descricao != "Dois cisnes" || dados.Endereco != "cisnes" || dados.Situacao != produto.Publicado || len(dados.Fotos) != 1 || len(dados.Subdepartamentos) != 1 {
		t.Errorf("%+v", dados)
	}
	if v := dados.Variacoes[0]; v.Preco != 1990 || v.PesoGramas != 50 || v.SKU != "ST-1-20" || !v.Principal {
		t.Errorf("%+v", v)
	}
	// Sem a quantidade, o estoque fica como está.
	if semQuantidade := montar(t, cabecalho+"ST-1;;;;ST-1-20;;;19,90;;;;;;\n", false); len(semQuantidade.Produtos[0].Contagens) != 0 || semQuantidade.Linhas[0].Saldo != 5 {
		t.Errorf("%+v", semQuantidade.Produtos[0].Contagens)
	}
}

func TestDepartamentosNovosSoComConfirmacao(t *testing.T) {
	texto := cabecalho + "N;Sol;Tecidos & Linhas;Algodão;A;;;1;;;;;;\nM;Mar;tecidos & linhas, Stencils;Stencils > Centro;B;;;1;;;;;;\n"
	sem := montar(t, texto, false)
	if len(sem.Produtos) != 0 || len(sem.Departamentos) != 0 || strings.Join(sem.DepartamentosNovos, "|") != "Tecidos & Linhas|Tecidos & Linhas > Algodão|Stencils > Centro" {
		t.Errorf("%+v", sem)
	}
	com := montar(t, texto, true)
	if len(com.Produtos) != 2 || strings.Join(com.DepartamentosNovos, "|") != "Tecidos & Linhas|Tecidos & Linhas > Algodão|Stencils > Centro" || len(com.Departamentos) != 2 {
		t.Fatalf("%+v", com)
	}
	if stencils := com.Departamentos[0].Dados(); stencils.ID != "stencils" || len(stencils.Subdepartamentos) != 2 {
		t.Errorf("%+v", stencils)
	}
	if novo := com.Departamentos[1].Dados(); novo.ID != "tecidos-linhas" || novo.Ordem != 2 || novo.Subdepartamentos[0].ID != "algodao" {
		t.Errorf("%+v", novo)
	}
}

func TestProdutoRecusadoNaoCriaDepartamento(t *testing.T) {
	texto := cabecalho + "N;Sol;Tecidos;;A;;;caro;;;;;;\n"
	for _, criar := range []bool{false, true} {
		plano := montar(t, texto, criar)
		if len(plano.Departamentos) != 0 || len(plano.DepartamentosNovos) != 0 || !strings.Contains(plano.Linhas[0].Motivo, "o preço") {
			t.Errorf("%+v", plano)
		}
	}
}

func TestAssinatura(t *testing.T) {
	texto := cabecalho + "ST-1;;;;ST-1-20;;;19,90;12;;;;;\n"
	antes, igual := montar(t, texto, false), montar(t, texto, false)
	if antes.Assinatura() != igual.Assinatura() {
		t.Error("a mesma prévia mudou de assinatura")
	}
	planilha, _ := Ler([]byte(texto))
	loja := lojaDeTeste(t)
	loja.Estoques[0] = estoque.CarregarEstoque(estoque.Dados{SKU: "ST-1-20", Saldo: 4})
	if depois := Montar(planilha, loja, false, func() string { return "x" }, agora); depois.Assinatura() == antes.Assinatura() {
		t.Error("uma venda não mudou a assinatura")
	}
}

func TestDoisProdutosComOMesmoNome(t *testing.T) {
	plano := montar(t, cabecalho+"A;Cisnes;Stencils;;A;;;1;;;;;;\nB;Cisnes;Stencils;;B;;;1;;;;;;\n", false)
	if len(plano.Produtos) != 2 || plano.Produtos[0].Produto.Dados().Endereco != "cisnes-a" || plano.Produtos[1].Produto.Dados().Endereco != "cisnes-b" {
		t.Errorf("%+v", plano.Linhas)
	}
}

func TestModeloEFormulas(t *testing.T) {
	plano := montar(t, Modelo(), true)
	for _, linha := range plano.Linhas {
		if !strings.Contains(linha.Motivo, "exemplo do modelo") {
			t.Errorf("%+v", linha)
		}
	}
	if len(plano.Ignoradas) != 0 || len(plano.DepartamentosNovos) != 0 || len(plano.Departamentos) != 0 {
		t.Errorf("%+v", plano)
	}
	// Trocando os códigos, as linhas do modelo são aceitas.
	for _, linha := range montar(t, strings.ReplaceAll(Modelo(), "EXEMPLO", "NV"), true).Linhas {
		if linha.Acao != Criar {
			t.Errorf("%+v", linha)
		}
	}
	comFormula := montar(t, "Código;SKU;Nome\n=1+1;A;\"=HYPERLINK(\"\"x\"\")\"\n", false)
	perigosa := comFormula.Recusadas()
	if !strings.Contains(perigosa, "'=1+1") || !strings.Contains(perigosa, "'=HYPERLINK") {
		t.Error(perigosa)
	}
	if devolvida, erro := Ler([]byte(perigosa)); erro != nil || devolvida.Linhas[0].valores[codigo] != "=1+1" {
		t.Errorf("%+v, %v", devolvida, erro)
	}
}
