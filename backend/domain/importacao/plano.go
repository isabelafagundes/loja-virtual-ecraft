package importacao

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
	"time"

	"ecraft/backend/domain"
	"ecraft/backend/domain/departamento"
	"ecraft/backend/domain/estoque"
	"ecraft/backend/domain/produto"
)

const Motivo = "Importação de planilha"

type Acao string

const (
	Criar     Acao = "criar"
	Atualizar Acao = "atualizar"
	Rejeitar  Acao = "rejeitar"
)

// LinhaDaPrevia mostra o que vai acontecer com uma linha.
type LinhaDaPrevia struct {
	domain.ObjetoDeValor `json:"-"`
	Numero               int    `json:"numero"`
	Codigo               string `json:"codigo"`
	SKU                  string `json:"sku"`
	Nome                 string `json:"nome"`
	Opcao                string `json:"opcao"`
	Acao                 Acao   `json:"acao"`
	Motivo               string `json:"motivo"`
	// Preco e Saldo são os que vão valer. SaldoAtual é o de hoje.
	Preco      domain.Dinheiro `json:"precoCentavos"`
	SaldoAtual int             `json:"saldoAtual"`
	Saldo      int             `json:"saldo"`
}

// Contagem é a quantidade nova de um SKU.
type Contagem struct {
	domain.ObjetoDeValor
	Visto, Saldo int
}

// ProdutoPlanejado está pronto para gravar.
type ProdutoPlanejado struct {
	domain.ObjetoDeValor
	Produto *produto.Produto
	Novo    bool
	// Contagens tem o SKU em minúsculas. Fora dela, o estoque não muda.
	Contagens map[string]Contagem
	// linhas são as posições no plano.
	linhas []int
}

type Plano struct {
	domain.ObjetoDeValor
	Linhas   []LinhaDaPrevia
	Produtos []ProdutoPlanejado
	// DepartamentosNovos são os nomes que a planilha cita e a loja não tem.
	DepartamentosNovos []string
	// Departamentos precisam ser gravados antes dos produtos.
	Departamentos []*departamento.Departamento
	Ignoradas     []string
	originais     []Linha
}

// Loja é o que já existe, para comparar com a planilha.
type Loja struct {
	domain.ObjetoDeValor
	Produtos      []*produto.Produto
	Departamentos []*departamento.Departamento
	Estoques      []*estoque.Estoque
}

type montagem struct {
	plano     Plano
	porCodigo map[string]*produto.Produto
	// donoDoSKU traz o código do produto. donoDoEndereco, a identificação.
	donoDoSKU, donoDoEndereco map[string]string
	estoques                  map[string]*estoque.Estoque
	menu                      []departamento.Dados
	mudados                   map[string]bool
	// primeiraLinha é onde cada SKU aparece pela primeira vez.
	primeiraLinha      map[string]int
	criarDepartamentos bool
	novoID             func() string
	agora              time.Time
}

// Montar decide linha por linha. Uma linha ruim não atrapalha as outras do mesmo produto.
// Sem criarDepartamentos, a linha que cita um departamento novo é recusada.
func Montar(planilha Planilha, loja Loja, criarDepartamentos bool, novoID func() string, agora time.Time) Plano {
	plano := montarPlano(planilha, loja, criarDepartamentos, novoID, agora)
	if criarDepartamentos {
		return plano
	}
	// Diz tudo o que seria criado, e mostra o erro que continuaria mesmo aceitando os departamentos.
	completo := montarPlano(planilha, loja, true, novoID, agora)
	plano.DepartamentosNovos = completo.DepartamentosNovos
	for posicao, linha := range completo.Linhas {
		if linha.Acao == Rejeitar && plano.Linhas[posicao].Acao == Rejeitar {
			plano.Linhas[posicao].Motivo = linha.Motivo
		}
	}
	return plano
}

func montarPlano(planilha Planilha, loja Loja, criarDepartamentos bool, novoID func() string, agora time.Time) Plano {
	m := montagem{
		plano:     Plano{Linhas: []LinhaDaPrevia{}, DepartamentosNovos: []string{}, Ignoradas: planilha.Ignoradas, originais: planilha.Linhas},
		porCodigo: map[string]*produto.Produto{}, donoDoSKU: map[string]string{}, donoDoEndereco: map[string]string{}, estoques: map[string]*estoque.Estoque{},
		mudados: map[string]bool{}, primeiraLinha: map[string]int{}, criarDepartamentos: criarDepartamentos, novoID: novoID, agora: agora,
	}
	for _, item := range loja.Produtos {
		dados := item.Dados()
		m.porCodigo[strings.ToLower(dados.Codigo)] = item
		m.donoDoEndereco[dados.Endereco] = dados.ID
		for _, variacao := range dados.Variacoes {
			m.donoDoSKU[strings.ToLower(variacao.SKU)] = dados.Codigo
		}
	}
	for _, item := range loja.Estoques {
		m.estoques[strings.ToLower(item.Dados().SKU)] = item
	}
	for _, item := range loja.Departamentos {
		m.menu = append(m.menu, item.Dados())
	}
	var ordem []string
	grupos := map[string][]int{}
	for posicao, linha := range planilha.Linhas {
		m.plano.Linhas = append(m.plano.Linhas, LinhaDaPrevia{Numero: linha.Numero, Codigo: linha.valores[codigo], SKU: linha.valores[sku], Nome: linha.valores[nome], Opcao: linha.valores[opcao], Acao: Rejeitar})
		if codigoDoSKU := strings.ToLower(linha.valores[sku]); m.primeiraLinha[codigoDoSKU] == 0 {
			m.primeiraLinha[codigoDoSKU] = linha.Numero
		}
		chave := strings.ToLower(linha.valores[codigo])
		if grupos[chave] == nil {
			ordem = append(ordem, chave)
		}
		grupos[chave] = append(grupos[chave], posicao)
	}
	for _, chave := range ordem {
		m.montarProduto(chave, grupos[chave])
	}
	for _, dados := range m.menu {
		if m.mudados[dados.ID] {
			m.plano.Departamentos = append(m.plano.Departamentos, departamento.CarregarDepartamento(dados))
		}
	}
	return m.plano
}

func recusa(formato string, valores ...any) error {
	return PlanilhaInvalida{domain.NovaFalhaDominio(domain.DadoInvalido, "LINHA_INVALIDA", fmt.Sprintf(formato, valores...))}
}

// Estas colunas valem para o produto inteiro. Basta escrever numa das linhas dele.
var colunasDoProduto = []coluna{nome, descricao, departamentos, subdepartamentos, marca, rotuloOpcao, saldao}

func (m *montagem) montarProduto(chave string, posicoes []int) {
	comum, daLinha := [quantasColunas]string{}, [quantasColunas]int{}
	for _, posicao := range posicoes {
		linha := m.plano.originais[posicao]
		for _, coluna := range colunasDoProduto {
			if comum[coluna] == "" && linha.valores[coluna] != "" {
				comum[coluna], daLinha[coluna] = linha.valores[coluna], linha.Numero
			}
		}
	}
	existente := m.porCodigo[chave]
	planejado := ProdutoPlanejado{Novo: existente == nil, Contagens: map[string]Contagem{}}
	dados := produto.Dados{Codigo: m.plano.originais[posicoes[0]].valores[codigo]}
	if existente != nil {
		dados = existente.Dados()
	} else {
		dados.ID = m.novoID()
	}
	menu, mudados, citados := slices.Clone(m.menu), maps.Clone(m.mudados), slices.Clone(m.plano.DepartamentosNovos)
	erroDoProduto := m.preencher(&dados, comum)
	for _, posicao := range posicoes {
		linha, previa := m.plano.originais[posicao], &m.plano.Linhas[posicao]
		if previa.Nome == "" {
			previa.Nome = dados.Nome
		}
		erro := conferirLinha(linha, comum, daLinha)
		if erro == nil {
			erro = erroDoProduto
		}
		var tentativa *produto.Produto
		var contagem *Contagem
		if erro == nil {
			tentativa, contagem, erro = m.aplicar(linha, dados, existente, previa)
		}
		if erro != nil {
			previa.Acao, previa.Motivo = Rejeitar, motivoDe(erro)
			continue
		}
		previa.Acao = Criar
		if m.donoDoSKU[strings.ToLower(linha.valores[sku])] != "" {
			previa.Acao = Atualizar
		}
		planejado.Produto, dados = tentativa, tentativa.Dados()
		planejado.linhas = append(planejado.linhas, posicao)
		if contagem != nil {
			planejado.Contagens[strings.ToLower(linha.valores[sku])] = *contagem
		}
	}
	if planejado.Produto == nil {
		// Um produto recusado não cria departamento.
		m.menu, m.mudados, m.plano.DepartamentosNovos = menu, mudados, citados
		return
	}
	// Só agora: um SKU repetido no arquivo não pode parecer que já existia.
	final := planejado.Produto.Dados()
	m.donoDoEndereco[final.Endereco] = final.ID
	for _, variacao := range final.Variacoes {
		m.donoDoSKU[strings.ToLower(variacao.SKU)] = final.Codigo
	}
	m.plano.Produtos = append(m.plano.Produtos, planejado)
}

func motivoDe(erro error) string {
	var conhecido domain.ErroDominio
	if errors.As(erro, &conhecido) {
		return conhecido.Error()
	}
	return "Não conseguimos gravar esta linha. Tente de novo."
}

// conferirLinha olha só o que está escrito nela.
func conferirLinha(linha Linha, comum [quantasColunas]string, daLinha [quantasColunas]int) error {
	switch {
	case linha.valores[codigo] == "":
		return recusa("Escreva o código do produto.")
	case strings.HasPrefix(strings.ToUpper(linha.valores[codigo]), comecoDoExemplo):
		return recusa("Esta é uma linha de exemplo do modelo. Apague.")
	case linha.valores[sku] == "":
		return recusa("Escreva o SKU, o código próprio desta opção.")
	}
	for _, coluna := range []coluna{codigo, sku} {
		if numeroEncurtado.MatchString(strings.ToUpper(linha.valores[coluna])) {
			return recusa("O Excel encurtou o código %s. Formate a coluna como Texto e escreva de novo.", linha.valores[coluna])
		}
	}
	for _, coluna := range colunasDoProduto {
		if valor := linha.valores[coluna]; valor != "" && !strings.EqualFold(valor, comum[coluna]) {
			return recusa("%s está diferente da linha %d, que é do mesmo produto.", titulos[coluna], daLinha[coluna])
		}
	}
	return nil
}

// preencher troca só o que a planilha traz: célula vazia mantém o que o produto já tem.
func (m *montagem) preencher(dados *produto.Dados, comum [quantasColunas]string) error {
	for coluna, destino := range map[coluna]*string{nome: &dados.Nome, descricao: &dados.Descricao, marca: &dados.Marca, rotuloOpcao: &dados.RotuloOpcao} {
		if comum[coluna] != "" {
			*destino = comum[coluna]
		}
	}
	switch simplificar(comum[saldao]) {
	case "":
	case "sim", "s", "x", "1", "verdadeiro":
		dados.Saldao = true
	case "nao", "n", "0", "falso":
		dados.Saldao = false
	default:
		return recusa("Em Saldão, escreva sim ou não.")
	}
	return m.escolherDepartamentos(dados, comum[departamentos], comum[subdepartamentos])
}

func separarNomes(texto string) []string {
	return strings.FieldsFunc(texto, func(letra rune) bool { return letra == ',' || letra == '|' || letra == ';' || letra == '\n' })
}

func (m *montagem) escolherDepartamentos(dados *produto.Dados, nomes, subs string) error {
	if nomes != "" {
		var escolhidos []string
		for _, texto := range separarNomes(nomes) {
			if texto = strings.TrimSpace(texto); texto == "" {
				continue
			}
			id, erro := m.acharDepartamento(texto)
			if erro != nil {
				return erro
			}
			if !slices.Contains(escolhidos, id) {
				escolhidos = append(escolhidos, id)
			}
		}
		dados.Departamentos = escolhidos
		dados.Subdepartamentos = slices.DeleteFunc(dados.Subdepartamentos, func(chave string) bool {
			id, _, _ := strings.Cut(chave, "/")
			return !slices.Contains(escolhidos, id)
		})
	}
	if subs == "" {
		return nil
	}
	var escolhidos []string
	for _, texto := range separarNomes(subs) {
		if texto = strings.TrimSpace(texto); texto == "" {
			continue
		}
		chave, erro := m.acharSubdepartamento(dados.Departamentos, texto)
		if erro != nil {
			return erro
		}
		if !slices.Contains(escolhidos, chave) {
			escolhidos = append(escolhidos, chave)
		}
	}
	dados.Subdepartamentos = escolhidos
	return nil
}

func (m *montagem) posicaoNoMenu(texto string) int {
	chave := domain.CriarEndereco(texto)
	return slices.IndexFunc(m.menu, func(item departamento.Dados) bool {
		return chave != "" && (item.ID == chave || domain.CriarEndereco(item.Nome) == chave)
	})
}

func (m *montagem) citarNovo(texto string) {
	if !slices.Contains(m.plano.DepartamentosNovos, texto) {
		m.plano.DepartamentosNovos = append(m.plano.DepartamentosNovos, texto)
	}
}

func (m *montagem) acharDepartamento(texto string) (string, error) {
	if posicao := m.posicaoNoMenu(texto); posicao >= 0 {
		return m.menu[posicao].ID, nil
	}
	ordem := 0
	for _, item := range m.menu {
		ordem = max(ordem, item.Ordem+1)
	}
	novo, erro := departamento.CriarDepartamento(departamento.Dados{ID: domain.CriarEndereco(texto), Nome: texto, Ordem: ordem})
	if erro != nil {
		return "", recusa("O departamento %s não pode ser criado. Confira o nome.", texto)
	}
	m.citarNovo(texto)
	if !m.criarDepartamentos {
		return "", recusa("O departamento %s não existe na loja.", texto)
	}
	m.menu = append(m.menu, novo.Dados())
	m.mudados[novo.Dados().ID] = true
	return novo.Dados().ID, nil
}

// acharSubdepartamento aceita "Baby" ou "Stencils > Baby", para quando há mais de um departamento.
func (m *montagem) acharSubdepartamento(donos []string, texto string) (string, error) {
	if dono, resto, tem := strings.Cut(texto, ">"); tem {
		posicao := m.posicaoNoMenu(dono)
		if posicao < 0 || !slices.Contains(donos, m.menu[posicao].ID) {
			return "", recusa("O subdepartamento %s é de um departamento que não está nesta linha.", texto)
		}
		donos, texto = []string{m.menu[posicao].ID}, strings.TrimSpace(resto)
	}
	chave := domain.CriarEndereco(texto)
	var achados []string
	for _, item := range m.menu {
		for _, sub := range item.Subdepartamentos {
			if slices.Contains(donos, item.ID) && chave != "" && (sub.ID == chave || domain.CriarEndereco(sub.Nome) == chave) {
				achados = append(achados, item.ID+"/"+sub.ID)
			}
		}
	}
	switch {
	case len(achados) == 1:
		return achados[0], nil
	case len(achados) > 1 || len(donos) != 1:
		return "", recusa("Diga de qual departamento é o subdepartamento %s, assim: Stencils > Baby.", texto)
	}
	posicao := slices.IndexFunc(m.menu, func(item departamento.Dados) bool { return item.ID == donos[0] })
	dono := m.menu[posicao]
	dono.Subdepartamentos = append(slices.Clone(dono.Subdepartamentos), departamento.Subdepartamento{ID: chave, Nome: texto})
	if _, erro := departamento.CriarDepartamento(dono); erro != nil {
		return "", recusa("O subdepartamento %s não pode ser criado. Confira o nome.", texto)
	}
	m.citarNovo(dono.Nome + " > " + texto)
	if !m.criarDepartamentos {
		return "", recusa("O subdepartamento %s não existe em %s.", texto, dono.Nome)
	}
	m.menu[posicao] = dono
	m.mudados[dono.ID] = true
	return dono.ID + "/" + chave, nil
}

// aplicar põe a opção da linha no produto e confere com as mesmas regras do cadastro.
func (m *montagem) aplicar(linha Linha, dados produto.Dados, existente *produto.Produto, previa *LinhaDaPrevia) (*produto.Produto, *Contagem, error) {
	codigoDoSKU := strings.ToLower(linha.valores[sku])
	if dono := m.donoDoSKU[codigoDoSKU]; dono != "" && !strings.EqualFold(dono, dados.Codigo) {
		return nil, nil, recusa("O SKU %s já é do produto %s.", linha.valores[sku], dono)
	}
	if primeira := m.primeiraLinha[codigoDoSKU]; primeira < linha.Numero {
		return nil, nil, recusa("O SKU %s já aparece na linha %d.", linha.valores[sku], primeira)
	}
	dados.Variacoes = slices.Clone(dados.Variacoes)
	posicao := slices.IndexFunc(dados.Variacoes, func(variacao produto.Variacao) bool { return strings.EqualFold(variacao.SKU, codigoDoSKU) })
	if posicao < 0 {
		posicao = len(dados.Variacoes)
		dados.Variacoes = append(dados.Variacoes, produto.Variacao{SKU: linha.valores[sku]})
	}
	variacao := &dados.Variacoes[posicao]
	if erro := lerVariacao(linha, variacao); erro != nil {
		return nil, nil, erro
	}
	if variacao.Opcao != "" && dados.RotuloOpcao == "" {
		dados.RotuloOpcao = "Opção"
	}
	previa.Opcao, previa.Preco = variacao.Opcao, variacao.Preco
	contagem, erro := m.contar(linha, codigoDoSKU, previa)
	if erro != nil {
		return nil, nil, erro
	}
	dados.Endereco = ""
	for _, endereco := range dados.Enderecos() {
		if dono := m.donoDoEndereco[endereco]; dono == "" || dono == dados.ID {
			dados.Endereco = endereco
			break
		}
	}
	if existente == nil {
		novo, erro := produto.CriarProduto(dados)
		return novo, contagem, erro
	}
	if existente.NaLoja() && !variacao.ProntaParaFrete() {
		return nil, nil, recusa("Este produto está na loja: escreva o peso e as medidas desta opção.")
	}
	mudado := produto.CarregarProduto(existente.Dados())
	return mudado, contagem, mudado.Editar(dados)
}

func lerVariacao(linha Linha, variacao *produto.Variacao) error {
	if linha.valores[opcao] != "" {
		variacao.Opcao = linha.valores[opcao]
	}
	if texto := linha.valores[preco]; texto != "" {
		valor, certo := lerNumero(texto, 2)
		if !certo {
			return recusa("Não entendemos o preço %q. Exemplo: 24,90", texto)
		}
		variacao.Preco = domain.Dinheiro(valor)
	} else if variacao.Preco == 0 {
		return recusa("Escreva o preço.")
	}
	for _, medida := range []struct {
		coluna  coluna
		casas   int
		destino *int
		exemplo string
	}{{peso, 0, &variacao.PesoGramas, "só os gramas, como 50"}, {largura, 1, &variacao.LarguraMM, "os centímetros, como 20,5"}, {altura, 1, &variacao.AlturaMM, "os centímetros, como 0,5"}, {comprimento, 1, &variacao.ComprimentoMM, "os centímetros, como 20,5"}} {
		texto := linha.valores[medida.coluna]
		if texto == "" {
			continue
		}
		valor, certo := lerNumero(texto, medida.casas)
		if !certo {
			return recusa("Não entendemos %q em %s. Escreva %s.", texto, titulos[medida.coluna], medida.exemplo)
		}
		*medida.destino = valor
	}
	return nil
}

// contar confere a quantidade nova com as reservas de hoje. Vazio num SKU que já existe não muda nada.
func (m *montagem) contar(linha Linha, chave string, previa *LinhaDaPrevia) (*Contagem, error) {
	atual := m.estoques[chave]
	if atual == nil {
		atual = estoque.CarregarEstoque(estoque.Dados{SKU: linha.valores[sku]})
	}
	visto := atual.Dados().Saldo
	previa.SaldoAtual, previa.Saldo = visto, visto
	texto := linha.valores[quantidade]
	if texto == "" {
		if m.donoDoSKU[chave] != "" {
			return nil, nil
		}
		texto = "0"
	}
	saldo, certo := lerNumero(texto, 0)
	if !certo {
		return nil, recusa("Não entendemos o estoque %q. Escreva um número inteiro, como 10.", texto)
	}
	copia := estoque.CarregarEstoque(atual.Dados())
	if erro := copia.Recontar(visto, saldo, Motivo, Motivo, m.agora); erro != nil {
		return nil, erro
	}
	previa.Saldo = saldo
	return &Contagem{Visto: visto, Saldo: saldo}, nil
}

// Assinatura muda quando muda qualquer coisa que a prévia mostra. Assim só se grava o que a pessoa viu.
func (plano *Plano) Assinatura() string {
	soma := sha256.Sum256(fmt.Appendf(nil, "%q %q", fmt.Sprintf("%+v", plano.Linhas), plano.DepartamentosNovos))
	return hex.EncodeToString(soma[:])
}

// NovoLojaMudou avisa que a prévia ficou velha.
func NovoLojaMudou() error {
	return PlanilhaInvalida{domain.NovaFalhaDominio(domain.Conflito, "PREVIA_ANTIGA", "A loja mudou depois da prévia. Confira a prévia nova antes de gravar.")}
}

// SKUs são todos os da planilha, para buscar o estoque deles.
func (planilha Planilha) SKUs() []string {
	var skus []string
	for _, linha := range planilha.Linhas {
		if linha.valores[sku] != "" {
			skus = append(skus, linha.valores[sku])
		}
	}
	return skus
}

// Recusar devolve à planilha as linhas de um produto que não pôde ser gravado.
func (plano *Plano) Recusar(planejado ProdutoPlanejado, erro error) {
	for _, posicao := range planejado.linhas {
		plano.Linhas[posicao].Acao, plano.Linhas[posicao].Motivo = Rejeitar, motivoDe(erro)
	}
}

// Recusadas é a planilha só com as linhas para corrigir. Vazia quando deu tudo certo.
func (plano *Plano) Recusadas() string {
	linhas := [][]string{append(slices.Clone(titulos[:]), tituloDoMotivo)}
	for posicao, previa := range plano.Linhas {
		if previa.Acao != Rejeitar {
			continue
		}
		var campos []string
		for _, valor := range plano.originais[posicao].valores {
			campos = append(campos, comProtecao(valor))
		}
		linhas = append(linhas, append(campos, "Linha "+strconv.Itoa(previa.Numero)+": "+previa.Motivo))
	}
	if len(linhas) == 1 {
		return ""
	}
	return escrever(linhas)
}
