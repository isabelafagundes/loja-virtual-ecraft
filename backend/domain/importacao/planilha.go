// Package importacao lê a planilha de produtos e decide o que cada linha faz, sem gravar nada.
package importacao

import (
	"bytes"
	"encoding/binary"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
	"unicode/utf16"
	"unicode/utf8"

	"ecraft/backend/domain"
)

const (
	maximoLinhas = 2000
	// marcaUTF8 faz o Excel mostrar os acentos.
	marcaUTF8 = "\ufeff"
)

type PlanilhaInvalida struct{ domain.FalhaDominio }

func invalida(formato string, valores ...any) error {
	return PlanilhaInvalida{domain.NovaFalhaDominio(domain.DadoInvalido, "PLANILHA_INVALIDA", fmt.Sprintf(formato, valores...))}
}

type coluna int

const (
	codigo coluna = iota
	nome
	descricao
	departamentos
	subdepartamentos
	marca
	sku
	rotuloOpcao
	opcao
	preco
	quantidade
	peso
	largura
	altura
	comprimento
	saldao
	quantasColunas
)

// titulos é a primeira linha do modelo, na ordem das colunas.
var titulos = [quantasColunas]string{
	"Código do produto", "Nome", "Descrição", "Departamento", "Subdepartamentos", "Marca", "SKU", "Opção (nome)", "Opção (valor)",
	"Preço", "Estoque", "Peso (g)", "Largura (cm)", "Altura (cm)", "Comprimento (cm)", "Saldão",
}

const tituloDoMotivo = "O que corrigir"

// Outros jeitos de escrever os títulos, já simplificados.
var apelidos = map[string]coluna{
	"codigo": codigo, "departamentos": departamentos, "subdepartamento": subdepartamentos, "opcao": opcao, "valordaopcao": opcao, "nomedaopcao": rotuloOpcao,
	"peso": peso, "largura": largura, "altura": altura, "comprimento": comprimento, "quantidade": quantidade, "precor": preco,
}

func simplificar(titulo string) string {
	return strings.ReplaceAll(domain.CriarEndereco(titulo), "-", "")
}

// Linha é uma opção de um produto, como foi escrita.
type Linha struct {
	domain.ObjetoDeValor
	// Numero é o da linha no arquivo, igual ao que o Excel mostra quando não há texto com quebra de linha.
	Numero  int
	valores [quantasColunas]string
}

type Planilha struct {
	domain.ObjetoDeValor
	Linhas []Linha
	// Ignoradas são os títulos que a loja não conhece.
	Ignoradas []string
}

// Ler aceita o que o Excel e o Google Planilhas salvam: ponto e vírgula, vírgula ou tabulação, com qualquer codificação comum.
func Ler(conteudo []byte) (Planilha, error) {
	if bytes.HasPrefix(conteudo, []byte("PK\x03\x04")) || bytes.HasPrefix(conteudo, []byte("\xd0\xcf\x11\xe0")) {
		return Planilha{}, invalida("Este é um arquivo do Excel. No Excel, use Salvar como e escolha CSV UTF-8 (separado por vírgulas).")
	}
	texto := decodificar(conteudo)
	if strings.ContainsRune(texto, 0) {
		return Planilha{}, invalida("Este arquivo não é uma planilha CSV.")
	}
	antes := 0
	// O Excel às vezes põe esta linha antes dos títulos.
	if primeira, resto, _ := strings.Cut(texto, "\n"); strings.HasPrefix(strings.ToLower(primeira), "sep=") {
		texto, antes = resto, 1
	}
	leitor := csv.NewReader(strings.NewReader(texto))
	leitor.Comma, leitor.FieldsPerRecord = separador(texto), -1
	cabecalho, erro := leitor.Read()
	if errors.Is(erro, io.EOF) {
		return Planilha{}, invalida("A planilha está vazia.")
	}
	if erro != nil {
		return Planilha{}, aspas(erro, antes)
	}
	planilha := Planilha{Ignoradas: []string{}}
	posicoes, erro := planilha.lerCabecalho(cabecalho)
	if erro != nil {
		return Planilha{}, erro
	}
	for {
		campos, erro := leitor.Read()
		if errors.Is(erro, io.EOF) {
			break
		}
		if erro != nil {
			return Planilha{}, aspas(erro, antes)
		}
		numero, _ := leitor.FieldPos(0)
		linha, vazia := Linha{Numero: numero + antes}, true
		for posicao, campo := range campos {
			if posicao < len(posicoes) && posicoes[posicao] >= 0 {
				valor := semProtecao(strings.TrimSpace(strings.ReplaceAll(campo, "\u00a0", " ")))
				linha.valores[posicoes[posicao]] = valor
				vazia = vazia && valor == ""
			}
		}
		if vazia {
			continue
		}
		if len(planilha.Linhas) == maximoLinhas {
			return Planilha{}, invalida("A planilha tem mais de %d linhas. Divida em arquivos menores.", maximoLinhas)
		}
		planilha.Linhas = append(planilha.Linhas, linha)
	}
	if len(planilha.Linhas) == 0 {
		return Planilha{}, invalida("A planilha só tem os títulos. Preencha uma linha para cada opção de produto.")
	}
	return planilha, nil
}

// lerCabecalho diz a coluna de cada posição, ou -1 se for para ignorar.
func (planilha *Planilha) lerCabecalho(cabecalho []string) ([]coluna, error) {
	conhecidas := map[string]coluna{}
	for posicao, titulo := range titulos {
		conhecidas[simplificar(titulo)] = coluna(posicao)
	}
	var posicoes []coluna
	for _, titulo := range cabecalho {
		titulo = strings.TrimSpace(titulo)
		chave := simplificar(titulo)
		achada, existe := conhecidas[chave]
		if !existe {
			achada, existe = apelidos[chave]
		}
		if !existe {
			if chave != "" && chave != simplificar(tituloDoMotivo) {
				planilha.Ignoradas = append(planilha.Ignoradas, titulo)
			}
			achada = -1
		} else if slices.Contains(posicoes, achada) {
			return nil, invalida("A coluna %s aparece duas vezes.", titulos[achada])
		}
		posicoes = append(posicoes, achada)
	}
	for _, obrigatoria := range []coluna{codigo, sku} {
		if !slices.Contains(posicoes, obrigatoria) {
			return nil, invalida("Falta a coluna %s. A primeira linha precisa ter os títulos, como no modelo.", titulos[obrigatoria])
		}
	}
	return posicoes, nil
}

func aspas(erro error, antes int) error {
	var leitura *csv.ParseError
	if errors.As(erro, &leitura) {
		return invalida("Há aspas fora do lugar perto da linha %d. Tire as aspas ou salve a planilha de novo pelo Excel.", leitura.StartLine+antes)
	}
	return erro
}

// separador é o que mais aparece nos títulos, sem contar o que está entre aspas.
func separador(texto string) rune {
	quantos, dentro := map[rune]int{}, false
	for _, letra := range texto {
		if letra == '"' {
			dentro = !dentro
		}
		if letra == '\n' && !dentro {
			break
		}
		if !dentro {
			quantos[letra]++
		}
	}
	melhor := ';'
	for _, opcao := range []rune{',', '\t'} {
		if quantos[opcao] > quantos[melhor] {
			melhor = opcao
		}
	}
	return melhor
}

// O Windows antigo usa estes códigos para símbolos que o Latin-1 não tem.
var windows1252 = []rune("€\u0081‚ƒ„…†‡ˆ‰Š‹Œ\u008dŽ\u008f\u0090‘’“”•–—˜™š›œ\u009džŸ")

func decodificar(conteudo []byte) string {
	for marca, ordem := range map[string]binary.ByteOrder{"\xff\xfe": binary.LittleEndian, "\xfe\xff": binary.BigEndian} {
		if resto, tem := bytes.CutPrefix(conteudo, []byte(marca)); tem {
			letras := make([]uint16, len(resto)/2)
			for posicao := range letras {
				letras[posicao] = ordem.Uint16(resto[posicao*2:])
			}
			return string(utf16.Decode(letras))
		}
	}
	if utf8.Valid(conteudo) {
		return strings.TrimPrefix(string(conteudo), marcaUTF8)
	}
	var texto strings.Builder
	for _, letra := range conteudo {
		if letra >= 0x80 && letra < 0xa0 {
			texto.WriteRune(windows1252[letra-0x80])
		} else {
			texto.WriteRune(rune(letra))
		}
	}
	return texto.String()
}

// O Excel executa o que começa com estes sinais. O apóstrofo na frente faz virar texto.
const sinaisDeFormula = "=+-@\t"

func comProtecao(valor string) string {
	if valor != "" && strings.ContainsRune(sinaisDeFormula, rune(valor[0])) {
		return "'" + valor
	}
	return valor
}

func semProtecao(valor string) string {
	if resto, tem := strings.CutPrefix(valor, "'"); tem && resto != "" && strings.ContainsRune(sinaisDeFormula, rune(resto[0])) {
		return resto
	}
	return valor
}

func escrever(linhas [][]string) string {
	var saida strings.Builder
	saida.WriteString(marcaUTF8)
	escritor := csv.NewWriter(&saida)
	escritor.Comma, escritor.UseCRLF = ';', true
	_ = escritor.WriteAll(linhas) // na memória não há como falhar
	return saida.String()
}

const comecoDoExemplo = "EXEMPLO-"

// Modelo é a planilha para baixar. As linhas de exemplo são recusadas se ficarem no arquivo.
func Modelo() string {
	return escrever([][]string{
		titulos[:],
		{"EXEMPLO-1", "Stencil Girassol", "Girassóis para pano de copa.", "Stencils", "Centro, Baby", "eCraft", "EXEMPLO-1-20", "Tamanho", "20 x 20 cm", "24,90", "10", "50", "20", "0,5", "20", "não"},
		{"EXEMPLO-1", "", "", "", "", "", "EXEMPLO-1-30", "", "30 x 30 cm", "32,90", "8", "80", "30", "0,5", "30", ""},
		{"EXEMPLO-2", "Caneta para tecido, azul", "Não sai na lavagem.", "Canetas de tecido", "", "Marca", "EXEMPLO-2", "", "", "14,90", "25", "20", "14", "2", "2", "sim"},
	})
}
