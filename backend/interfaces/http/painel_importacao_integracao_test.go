package http

import (
	"bytes"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"ecraft/backend/application/component"
	"ecraft/backend/domain/pedido"
	"ecraft/backend/domain/produto"
)

const titulosDeTeste = "Código do produto;Nome;Departamento;SKU;Opção (valor);Preço;Estoque;Peso (g);Largura (cm);Altura (cm);Comprimento (cm)\n"

func (n *navegador) importar(caminho, planilha string, status int) component.Importacao {
	n.t.Helper()
	requisicao := httptest.NewRequest("POST", "/api/painel/importacao"+caminho, strings.NewReader(planilha))
	for _, guardado := range n.cookies {
		requisicao.AddCookie(guardado)
	}
	gravador := httptest.NewRecorder()
	n.rotas.ServeHTTP(gravador, requisicao)
	if gravador.Code != status {
		n.t.Fatalf("%d, esperava %d: %.300s", gravador.Code, status, gravador.Body)
	}
	var resultado component.Importacao
	if status == 200 {
		if erro := json.Unmarshal(gravador.Body.Bytes(), &resultado); erro != nil {
			n.t.Fatal(erro)
		}
	}
	return resultado
}

func contarAcoes(resultado component.Importacao) string {
	acoes := map[string]int{}
	for _, linha := range resultado.Linhas {
		acoes[string(linha.Acao)]++
	}
	return fmt.Sprintf("%d criar, %d atualizar, %d rejeitar", acoes["criar"], acoes["atualizar"], acoes["rejeitar"])
}

func TestImportarMilLinhas(t *testing.T) {
	_, ana := abrirCadastro(t)
	planilha := func(preco, estoque string) string {
		var texto strings.Builder
		texto.WriteString(titulosDeTeste)
		for numero := range 1000 {
			// Duas opções por produto.
			fmt.Fprintf(&texto, "MIL-%d;Molde %d;Stencils;MIL-%d-%d;%d cm;%s;%s;50;20;0,5;20\n", numero/2, numero/2, numero/2, numero%2, 20+numero%2, preco, estoque)
		}
		return texto.String()
	}
	inicio := time.Now()
	previa := ana.importar("/previa", planilha("10,50", "7"), 200)
	if contarAcoes(previa) != "1000 criar, 0 atualizar, 0 rejeitar" {
		t.Fatal(contarAcoes(previa))
	}
	var lista []component.ProdutoNaLista
	if ana.pedir("GET", "/api/painel/produtos?q=mil-", nil, 200, &lista); len(lista) != 0 {
		t.Fatal("a prévia gravou")
	}
	ana.importar("?assinatura="+previa.Assinatura, planilha("10,50", "7"), 200)
	t.Logf("mil linhas em %s", time.Since(inicio))
	if ana.pedir("GET", "/api/painel/produtos?q=mil-", nil, 200, &lista); len(lista) != 500 || lista[0].Situacao != produto.Rascunho || lista[0].Preco != 1050 || lista[0].Opcoes != 2 {
		t.Fatalf("%d %+v", len(lista), lista[0])
	}
	// A prévia de antes não vale mais: agora são produtos que existem.
	ana.importar("?assinatura="+previa.Assinatura, planilha("10,50", "7"), 409)

	segunda := ana.importar("/previa", planilha("12", "9"), 200)
	if contarAcoes(segunda) != "0 criar, 1000 atualizar, 0 rejeitar" || segunda.Linhas[0].SaldoAtual != 7 || segunda.Linhas[0].Saldo != 9 {
		t.Fatalf("%s %+v", contarAcoes(segunda), segunda.Linhas[0])
	}
	ana.importar("?assinatura="+segunda.Assinatura, planilha("12", "9"), 200)
	var item component.EstoqueDoPainel
	ana.pedir("GET", "/api/painel/estoque/MIL-499-1", nil, 200, &item)
	if len(item.Historico) != 2 || item.Historico[0].SaldoAnterior != 7 || item.Historico[0].Motivo != "Importação de planilha" || item.Historico[0].Responsavel != "Ana" {
		t.Errorf("%+v", item.Historico)
	}
	conferirCadeia(t, item)
}

func TestImportarNaoDesfazVenda(t *testing.T) {
	c := abrirCaixa(t)
	ana := abrirPainel(t, c)
	var antes component.EstoqueDoPainel
	ana.pedir("GET", "/api/painel/estoque/"+c.sku, nil, 200, &antes)
	dono, _, _ := strings.Cut(c.sku, "-1")
	planilha := titulosDeTeste + fmt.Sprintf("%s;;;%s;;99,90;50;;;;\nNV-9;Sol;Tecidos;NV-9;;10;3;;;;\nNV-8;Lua;Stencils;NV-8;;caro;3;;;;\n", dono, c.sku)
	previa := ana.importar("/previa", planilha, 200)
	if contarAcoes(previa) != "0 criar, 1 atualizar, 2 rejeitar" || len(previa.DepartamentosNovos) != 1 || previa.DepartamentosNovos[0] != "Tecidos" {
		t.Fatalf("%+v", previa)
	}
	completa := ana.importar("/previa?departamentos=criar", planilha, 200)

	c.pagar(c.comprar(), pedido.Cartao, false)
	c.conferir()
	ana.importar("?departamentos=criar&assinatura="+completa.Assinatura, planilha, 409)
	ana.pedir("GET", "/api/painel/estoque/"+c.sku, nil, 200, &antes)
	if antes.Linha.Saldo == 50 {
		t.Error("a venda foi desfeita")
	}

	completa = ana.importar("/previa?departamentos=criar", planilha, 200)
	// Quem não aceitou os departamentos não pode criá-los com a assinatura da outra prévia.
	ana.importar("?assinatura="+completa.Assinatura, planilha, 409)
	feita := ana.importar("?departamentos=criar&assinatura="+completa.Assinatura, planilha, 200)
	if contarAcoes(feita) != "1 criar, 1 atualizar, 1 rejeitar" || !strings.Contains(feita.Recusadas, "NV-8") || strings.Contains(feita.Recusadas, "NV-9") {
		t.Fatalf("%+v", feita)
	}
	if menu := ana.pedir("GET", "/api/painel/departamentos", nil, 200, nil); !strings.Contains(menu, `"id":"tecidos"`) {
		t.Error(menu)
	}
	ana.pedir("GET", "/api/painel/estoque/"+c.sku, nil, 200, &antes)
	if antes.Linha.Saldo != 50 {
		t.Errorf("%+v", antes.Linha)
	}
	conferirCadeia(t, antes)
	// O produto que já estava na loja continua nela, com o preço novo.
	if na := ana.pedir("GET", "/api/produtos?q="+dono, nil, 200, nil); !strings.Contains(na, "9990") {
		t.Error(na)
	}
}

func TestPlanilhaRuimEModelo(t *testing.T) {
	_, ana := abrirCadastro(t)
	ana.importar("/previa", "PK\x03\x04", 422)
	ana.importar("/previa", strings.Repeat("a", tamanhoDaPlanilha+1), 413)
	modelo := ana.pedir("GET", "/api/painel/importacao/modelo", nil, 200, nil)
	if !strings.HasPrefix(modelo, "\ufeffCódigo do produto;Nome;") {
		t.Errorf("%.80q", modelo)
	}
	if previa := ana.importar("/previa", modelo, 200); contarAcoes(previa) != "0 criar, 0 atualizar, 3 rejeitar" {
		t.Error(contarAcoes(previa))
	}
}

func TestFotosEmLotePeloCodigo(t *testing.T) {
	_, ana := abrirCadastro(t)
	planilha := titulosDeTeste + "FT-1;Molde;Stencils;FT-1-A;;10,00;3;50;20;0,5;20\n"
	ana.importar("?assinatura="+ana.importar("/previa", planilha, 200).Assinatura, planilha, 200)

	var donos []component.DonoDaFoto
	ana.pedir("POST", "/api/painel/fotos/donos", map[string]any{"nomes": []string{"ft-1_2.png", "FT-1.png", "outra.png"}}, 200, &donos)
	if len(donos) != 3 || donos[0].Produto == "" || donos[0].Posicao != 2 || donos[1].Produto != donos[0].Produto || donos[1].NomeDoProduto != "Molde" || donos[2].Produto != "" {
		t.Fatalf("%+v", donos)
	}
	var arquivos []string
	for _, tom := range []uint8{40, 200} {
		quadro := image.NewGray(image.Rect(0, 0, 900, 900))
		quadro.SetGray(1, 1, color.Gray{Y: tom})
		for posicao := range quadro.Pix {
			quadro.Pix[posicao] = tom
		}
		var saida bytes.Buffer
		if erro := png.Encode(&saida, quadro); erro != nil {
			t.Fatal(erro)
		}
		var foto produto.Foto
		ana.enviarFoto(saida.Bytes(), 200, &foto)
		arquivos = append(arquivos, foto.Arquivo)
	}
	caminho := "/api/painel/produtos/" + donos[0].Produto
	var salvo component.ProdutoDoPainel
	ana.pedir("POST", caminho+"/fotos", map[string]any{"arquivos": []string{"nao-chegou.jpg"}}, 422, nil)
	ana.pedir("POST", caminho+"/fotos", map[string]any{"arquivos": arquivos}, 200, &salvo)
	// Enviar de novo não repete.
	ana.pedir("POST", caminho+"/fotos", map[string]any{"arquivos": arquivos}, 200, &salvo)
	if len(salvo.Produto.Fotos) != 2 || salvo.Produto.Fotos[0].Arquivo != arquivos[0] || len(salvo.Pendencias) != 0 {
		t.Fatalf("%+v", salvo)
	}
	ana.pedir("PUT", caminho+"/situacao", map[string]any{"situacao": "publicado", "versao": salvo.Produto.Versao}, 200, nil)
	ana.pedir("GET", "/api/produtos/molde", nil, 200, nil)
}
