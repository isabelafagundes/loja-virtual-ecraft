package component

import (
	"context"
	"crypto/rand"
	"errors"
	"strings"

	"ecraft/backend/domain"
	"ecraft/backend/domain/administrador"
	"ecraft/backend/domain/importacao"
	"ecraft/backend/domain/produto"
)

// Importacao serve para a prévia e para o resultado: as linhas dizem o que vai acontecer, ou o que aconteceu.
type Importacao struct {
	domain.ObjetoDeValor `json:"-"`
	Linhas               []importacao.LinhaDaPrevia `json:"linhas"`
	DepartamentosNovos   []string                   `json:"departamentosNovos"`
	// Ignoradas são as colunas que a loja não conhece.
	Ignoradas []string `json:"ignoradas"`
	// Assinatura volta na hora de gravar, para valer só o que a pessoa viu.
	Assinatura string `json:"assinatura"`
	// Recusadas é a planilha com as linhas para corrigir. Vazia quando não há nenhuma.
	Recusadas string `json:"recusadas"`
}

func novaImportacao(plano importacao.Plano) Importacao {
	return Importacao{Linhas: plano.Linhas, DepartamentosNovos: plano.DepartamentosNovos, Ignoradas: plano.Ignoradas, Assinatura: plano.Assinatura(), Recusadas: plano.Recusadas()}
}

// PreverImportacao não grava nada.
func (component *PainelComponent) PreverImportacao(contexto context.Context, conteudo []byte, criarDepartamentos bool) (Importacao, error) {
	plano, erro := component.planejar(contexto, conteudo, criarDepartamentos)
	if erro != nil {
		return Importacao{}, erro
	}
	return novaImportacao(plano), nil
}

func (component *PainelComponent) planejar(contexto context.Context, conteudo []byte, criarDepartamentos bool) (importacao.Plano, error) {
	planilha, erro := importacao.Ler(conteudo)
	if erro != nil {
		return importacao.Plano{}, erro
	}
	var loja importacao.Loja
	if loja.Produtos, erro = component.Cadastro.Buscar(contexto, ""); erro != nil {
		return importacao.Plano{}, erro
	}
	if loja.Departamentos, erro = component.Vitrine.Departamentos.ObterTodos(contexto); erro != nil {
		return importacao.Plano{}, erro
	}
	if loja.Estoques, erro = component.Vitrine.Estoques.ObterVarios(contexto, planilha.SKUs()); erro != nil {
		return importacao.Plano{}, erro
	}
	return importacao.Montar(planilha, loja, criarDepartamentos, rand.Text, component.Agora()), nil
}

// Importar grava um produto por vez. Se um for recusado, os outros continuam.
func (component *PainelComponent) Importar(contexto context.Context, quem *administrador.Administrador, conteudo []byte, criarDepartamentos bool, assinatura string) (Importacao, error) {
	// Fechar a página no meio não pode deixar a planilha pela metade.
	contexto = context.WithoutCancel(contexto)
	plano, erro := component.planejar(contexto, conteudo, criarDepartamentos)
	if erro != nil {
		return Importacao{}, erro
	}
	if plano.Assinatura() != assinatura {
		return Importacao{}, importacao.NovoLojaMudou()
	}
	for _, novo := range plano.Departamentos {
		if erro := component.Vitrine.Departamentos.Salvar(contexto, novo); erro != nil {
			return Importacao{}, erro
		}
	}
	for _, planejado := range plano.Produtos {
		erro := component.Cadastro.Importar(contexto, planejado, quem.Dados().Nome, component.Agora())
		if erro == nil {
			continue
		}
		if !errors.As(erro, new(domain.ErroDominio)) {
			// O banco falhou: insistir nos outros só demoraria. Enviar de novo a mesma planilha é seguro.
			return Importacao{}, erro
		}
		plano.Recusar(planejado, erro)
	}
	return novaImportacao(plano), nil
}

// DonoDaFoto liga o nome de um arquivo a um produto. Sem produto, o ID vem vazio.
type DonoDaFoto struct {
	domain.ObjetoDeValor `json:"-"`
	Nome                 string `json:"nome"`
	Produto              string `json:"produto"`
	NomeDoProduto        string `json:"nomeDoProduto"`
	Posicao              int    `json:"posicao"`
}

func (component *PainelComponent) AcharDonosDasFotos(contexto context.Context, nomes []string) ([]DonoDaFoto, error) {
	todos, erro := component.Cadastro.Buscar(contexto, "")
	if erro != nil {
		return nil, erro
	}
	porCodigo := map[string]produto.Dados{}
	for _, item := range todos {
		dados := item.Dados()
		porCodigo[strings.ToLower(dados.Codigo)] = dados
	}
	donos := []DonoDaFoto{}
	for _, nome := range nomes {
		codigo, posicao := produto.CodigoDaFoto(nome, func(codigo string) bool { return porCodigo[strings.ToLower(codigo)].ID != "" })
		dados := porCodigo[strings.ToLower(codigo)]
		donos = append(donos, DonoDaFoto{Nome: nome, Produto: dados.ID, NomeDoProduto: dados.Nome, Posicao: posicao})
	}
	return donos, nil
}

func (component *PainelComponent) JuntarFotosAoProduto(contexto context.Context, id string, arquivos []string) (ProdutoDoPainel, error) {
	return component.montarProduto(contexto)(component.Cadastro.JuntarFotos(contexto, id, arquivos))
}
