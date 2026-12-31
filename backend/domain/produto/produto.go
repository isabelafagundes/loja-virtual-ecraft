// Package produto cuida do cadastro e da publicação dos produtos.
package produto

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"ecraft/backend/domain"
)

const (
	diasComoNovidade = 30
	tamanhoNome      = 120
	// Pegam um zero a mais ou a unidade trocada.
	precoMaximo    = 100_000_00
	pesoMaximo     = 100_000 // gramas
	medidaMaxima   = 10_000  // milímetros
	maximoOpcoes   = 100
	maximoFotos    = 20
	maximoDetalhes = 40
)

type Situacao string

const (
	Rascunho  Situacao = "rascunho"
	Publicado Situacao = "publicado"
	Arquivado Situacao = "arquivado"
)

type (
	ProdutoNaoEncontrado struct{ domain.FalhaDominio }
	ProdutoInvalido      struct{ domain.FalhaDominio }
	CodigoRepetido       struct{ domain.FalhaDominio }
	// ProdutoIncompleto traz tudo o que falta para publicar.
	ProdutoIncompleto struct {
		domain.FalhaDominio
		Pendencias []string
	}
)

func NovoProdutoNaoEncontrado() ProdutoNaoEncontrado {
	return ProdutoNaoEncontrado{domain.NovaFalhaDominio(domain.NaoEncontrado, "PRODUTO_NAO_ENCONTRADO", "Não achamos esse produto. Ele pode ter saído da loja.")}
}

func NovoCodigoRepetido(codigo string) CodigoRepetido {
	return CodigoRepetido{domain.NovaFalhaDominio(domain.Conflito, "CODIGO_REPETIDO", fmt.Sprintf("O código %s já é usado por outro produto.", codigo))}
}

func invalido(mensagem string) error {
	return ProdutoInvalido{domain.NovaFalhaDominio(domain.DadoInvalido, "PRODUTO_INVALIDO", mensagem)}
}

// Dados é a forma do produto fora do domínio: banco, importação e API do painel.
type Dados struct {
	ID        string `json:"id"`
	Codigo    string `json:"codigo"`
	Endereco  string `json:"endereco"`
	Nome      string `json:"nome"`
	Descricao string `json:"descricao"`
	Marca     string `json:"marca"`
	// Departamentos guarda chaves. Subdepartamentos, no formato "departamento/sub".
	Departamentos    []string         `json:"departamentos"`
	Subdepartamentos []string         `json:"subdepartamentos"`
	RotuloOpcao      string           `json:"rotuloOpcao"`
	Variacoes        []Variacao       `json:"variacoes"`
	Fotos            []Foto           `json:"fotos"`
	Caracteristicas  []Caracteristica `json:"caracteristicas"`
	Saldao           bool             `json:"saldao"`
	Situacao         Situacao         `json:"situacao"`
	PublicadoEm      time.Time        `json:"publicadoEm"`
	// Versao sobe a cada gravação. Zero é um produto que ainda não foi gravado.
	Versao int `json:"versao"`
}

type Variacao struct {
	domain.Entidade `json:"-"`
	SKU             string          `json:"sku"`
	Opcao           string          `json:"opcao"`
	Preco           domain.Dinheiro `json:"precoCentavos"`
	PesoGramas      int             `json:"pesoGramas"`
	LarguraMM       int             `json:"larguraMm"`
	AlturaMM        int             `json:"alturaMm"`
	ComprimentoMM   int             `json:"comprimentoMm"`
	// Principal é a opção que já vem escolhida e dá o preço da listagem.
	Principal bool `json:"principal"`
}

func (variacao Variacao) prontaParaFrete() bool {
	return variacao.PesoGramas > 0 && variacao.LarguraMM > 0 && variacao.AlturaMM > 0 && variacao.ComprimentoMM > 0
}

type Foto struct {
	domain.ObjetoDeValor `json:"-"`
	Arquivo              string `json:"arquivo"`
	Descricao            string `json:"descricao"`
}

type Caracteristica struct {
	domain.ObjetoDeValor `json:"-"`
	Nome                 string `json:"nome"`
	Valor                string `json:"valor"`
}

type Produto struct {
	domain.Agregado
	dados Dados
}

var formatoEndereco = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

// CriarProduto valida e começa sempre como rascunho.
func CriarProduto(dados Dados) (*Produto, error) {
	dados.Situacao, dados.PublicadoEm = Rascunho, time.Time{}
	produto := CarregarProduto(dados)
	if erro := produto.validar(); erro != nil {
		return nil, erro
	}
	return produto, nil
}

// CarregarProduto não valida: os dados já passaram por CriarProduto.
func CarregarProduto(dados Dados) *Produto {
	return &Produto{dados: copiar(dados)}
}

// Dados devolve uma cópia. Mudar a cópia não muda o produto.
func (produto *Produto) Dados() Dados { return copiar(produto.dados) }

func copiar(dados Dados) Dados {
	dados.Departamentos = slices.Clone(dados.Departamentos)
	dados.Subdepartamentos = slices.Clone(dados.Subdepartamentos)
	dados.Variacoes = slices.Clone(dados.Variacoes)
	dados.Fotos = slices.Clone(dados.Fotos)
	dados.Caracteristicas = slices.Clone(dados.Caracteristicas)
	return dados
}

func (produto *Produto) validar() error {
	dados := &produto.dados
	dados.Codigo, dados.Nome = strings.TrimSpace(dados.Codigo), strings.TrimSpace(dados.Nome)
	dados.RotuloOpcao = strings.TrimSpace(dados.RotuloOpcao)
	switch {
	case dados.ID == "":
		return invalido("O produto precisa de uma identificação.")
	case dados.Codigo == "":
		return invalido("Informe o código do produto.")
	case dados.Nome == "":
		return invalido("Informe o nome do produto.")
	case utf8.RuneCountInString(dados.Nome) > tamanhoNome:
		return invalido(fmt.Sprintf("O nome pode ter até %d letras.", tamanhoNome))
	case !formatoEndereco.MatchString(dados.Endereco):
		return invalido("O endereço da página só pode ter letras minúsculas sem acento, números e hífens.")
	case len(dados.Departamentos) == 0:
		return invalido("Escolha pelo menos um departamento.")
	case len(dados.Variacoes) == 0:
		return invalido("O produto precisa de pelo menos uma opção com preço.")
	case len(dados.Variacoes) > maximoOpcoes || len(dados.Fotos) > maximoFotos || len(dados.Caracteristicas) > maximoDetalhes:
		return invalido(fmt.Sprintf("Um produto pode ter até %d opções, %d fotos e %d características.", maximoOpcoes, maximoFotos, maximoDetalhes))
	case len(dados.Variacoes) > 1 && dados.RotuloOpcao == "":
		return invalido("Diga o que a cliente escolhe, como Cor ou Tamanho.")
	}
	if erro := validarTamanhos(*dados); erro != nil {
		return erro
	}
	for _, foto := range dados.Fotos {
		if !formatoArquivo.MatchString(foto.Arquivo) {
			return NovoFotoNaoEncontrada()
		}
	}
	for _, sub := range dados.Subdepartamentos {
		departamento, _, _ := strings.Cut(sub, "/")
		if !slices.Contains(dados.Departamentos, departamento) {
			return invalido("Há um subdepartamento de um departamento que não foi escolhido.")
		}
	}
	return validarVariacoes(dados.Variacoes)
}

// Os limites são os mesmos das colunas do banco.
func validarTamanhos(dados Dados) error {
	type texto struct {
		nome, valor string
		limite      int
	}
	textos := []texto{
		{"O código", dados.Codigo, 40}, {"O endereço da página", dados.Endereco, 150}, {"A descrição", dados.Descricao, 10_000},
		{"A marca", dados.Marca, 60}, {"O nome da escolha", dados.RotuloOpcao, 40},
	}
	for _, variacao := range dados.Variacoes {
		textos = append(textos, texto{"O código da opção", variacao.SKU, 40}, texto{"O nome da opção", variacao.Opcao, 60})
	}
	for _, foto := range dados.Fotos {
		textos = append(textos, texto{"O arquivo da foto", foto.Arquivo, 255}, texto{"A descrição da foto", foto.Descricao, 255})
	}
	for _, caracteristica := range dados.Caracteristicas {
		textos = append(textos, texto{"O nome da característica", caracteristica.Nome, 60}, texto{"A característica", caracteristica.Valor, 255})
	}
	for _, item := range textos {
		if utf8.RuneCountInString(item.valor) > item.limite {
			return invalido(fmt.Sprintf("%s pode ter até %d letras.", item.nome, item.limite))
		}
	}
	return nil
}

func validarVariacoes(variacoes []Variacao) error {
	skus, opcoes, principais := map[string]bool{}, map[string]bool{}, 0
	for posicao := range variacoes {
		variacao := &variacoes[posicao]
		variacao.SKU, variacao.Opcao = strings.TrimSpace(variacao.SKU), strings.TrimSpace(variacao.Opcao)
		// Sem diferenciar maiúsculas: para a família, "st-1" e "ST-1" são a mesma peça.
		sku, opcao := strings.ToLower(variacao.SKU), strings.ToLower(variacao.Opcao)
		switch {
		case sku == "":
			return invalido("Toda opção precisa de um código próprio (SKU).")
		case skus[sku]:
			return invalido(fmt.Sprintf("O código %s aparece em mais de uma opção.", variacao.SKU))
		case len(variacoes) > 1 && opcao == "":
			return invalido("Toda opção precisa de um nome, como Azul ou 20 x 20 cm.")
		case opcoes[opcao]:
			return invalido(fmt.Sprintf("A opção %s aparece mais de uma vez.", variacao.Opcao))
		case variacao.Preco <= 0:
			return invalido(fmt.Sprintf("Informe um preço maior que zero para %s.", variacao.SKU))
		case variacao.Preco > precoMaximo:
			return invalido(fmt.Sprintf("Confira o preço de %s: ele passa de R$ 100.000,00.", variacao.SKU))
		case variacao.PesoGramas > pesoMaximo || max(variacao.LarguraMM, variacao.AlturaMM, variacao.ComprimentoMM) > medidaMaxima:
			return invalido(fmt.Sprintf("Confira o peso e as medidas de %s: estão grandes demais.", variacao.SKU))
		case variacao.PesoGramas < 0 || variacao.LarguraMM < 0 || variacao.AlturaMM < 0 || variacao.ComprimentoMM < 0:
			return invalido(fmt.Sprintf("Peso e medidas de %s não podem ser negativos.", variacao.SKU))
		}
		skus[sku], opcoes[opcao] = true, true
		if variacao.Principal {
			principais++
		}
	}
	if principais > 1 {
		return invalido("Só uma opção pode vir já escolhida.")
	}
	if principais == 0 {
		variacoes[0].Principal = true
	}
	return nil
}

// Publicar mostra o produto na loja. Voltar a publicar não o transforma em novidade.
func (produto *Produto) Publicar(agora time.Time) error {
	if erro := produto.conferirPendencias("Para publicar, falta:"); erro != nil {
		return erro
	}
	produto.dados.Situacao = Publicado
	if produto.dados.PublicadoEm.IsZero() {
		produto.dados.PublicadoEm = agora.UTC()
	}
	return nil
}

func (produto *Produto) conferirPendencias(comeco string) error {
	pendencias := produto.Pendencias()
	if len(pendencias) == 0 {
		return nil
	}
	return ProdutoIncompleto{domain.NovaFalhaDominio(domain.DadoInvalido, "PRODUTO_INCOMPLETO", comeco+" "+strings.Join(pendencias, "; ")+"."), pendencias}
}

// Pendencias é o que falta para o produto poder ir para a loja.
func (produto *Produto) Pendencias() []string {
	var pendencias []string
	if len(produto.dados.Fotos) == 0 {
		pendencias = append(pendencias, "pelo menos uma foto")
	}
	for _, variacao := range produto.dados.Variacoes {
		if !variacao.prontaParaFrete() {
			pendencias = append(pendencias, "peso e medidas de "+variacao.SKU)
		}
	}
	return pendencias
}

func (produto *Produto) Despublicar() { produto.dados.Situacao = Rascunho }
func (produto *Produto) Arquivar()    { produto.dados.Situacao = Arquivado }
func (produto *Produto) NaLoja() bool { return produto.dados.Situacao == Publicado }

func (produto *Produto) Novidade(agora time.Time) bool {
	return produto.NaLoja() && agora.Before(produto.dados.PublicadoEm.AddDate(0, 0, diasComoNovidade))
}

func (produto *Produto) Principal() Variacao {
	for _, variacao := range produto.dados.Variacoes {
		if variacao.Principal {
			return variacao
		}
	}
	return produto.dados.Variacoes[0]
}

// Titulo é o nome com a opção que dá o preço: "Stencil Cisnes, 20 x 20 cm".
func (produto *Produto) Titulo() string {
	if opcao := produto.Principal().Opcao; opcao != "" {
		return produto.dados.Nome + ", " + opcao
	}
	return produto.dados.Nome
}
