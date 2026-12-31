package produto

import (
	"fmt"
	"regexp"
	"strings"
	"time"

	"ecraft/backend/domain"
)

const letrasNoEndereco = 150

// O nome é dado pela loja quando a foto chega. Uma barra ou ".." levaria a outra pasta.
var formatoArquivo = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]*\.(webp|jpg|png)$`)

type (
	// ProdutoMudou avisa que outra pessoa salvou enquanto esta editava.
	ProdutoMudou        struct{ domain.FalhaDominio }
	SituacaoNaoExiste   struct{ domain.FalhaDominio }
	FotoNaoEncontrada   struct{ domain.FalhaDominio }
	CopiaNaoFoiPossivel struct{ domain.FalhaDominio }
)

func NovoProdutoMudou() error {
	return ProdutoMudou{domain.NovaFalhaDominio(domain.Conflito, "PRODUTO_MUDOU", "Outra pessoa mudou este produto enquanto você editava. Abra de novo para ver como ficou e refaça a sua mudança.")}
}

func NovoFotoNaoEncontrada() error {
	return FotoNaoEncontrada{domain.NovaFalhaDominio(domain.DadoInvalido, "FOTO_INVALIDA", "Uma das fotos não chegou à loja. Tire da lista e envie de novo.")}
}

// Editar troca o que a família escreve. A situação, a data de publicação e a versão não mudam por aqui.
// O endereço da página fica igual depois da primeira publicação, para os links já enviados não quebrarem.
func (produto *Produto) Editar(dados Dados) error {
	atual := produto.dados
	dados.ID, dados.Situacao, dados.PublicadoEm, dados.Versao = atual.ID, atual.Situacao, atual.PublicadoEm, atual.Versao
	if !atual.PublicadoEm.IsZero() {
		dados.Endereco = atual.Endereco
	}
	novo := CarregarProduto(dados)
	if erro := novo.validar(); erro != nil {
		return erro
	}
	if novo.NaLoja() {
		if erro := novo.conferirPendencias("Este produto está na loja, então não pode ficar sem"); erro != nil {
			return erro
		}
	}
	*produto = *novo
	return nil
}

func (produto *Produto) MudarSituacao(situacao Situacao, agora time.Time) error {
	switch situacao {
	case Publicado:
		return produto.Publicar(agora)
	case Rascunho:
		produto.Despublicar()
	case Arquivado:
		produto.Arquivar()
	default:
		return SituacaoNaoExiste{domain.NovaFalhaDominio(domain.DadoInvalido, "SITUACAO_INVALIDA", "Esta situação não existe.")}
	}
	return nil
}

// Enderecos são as opções para a página, da melhor para a que quase nunca se repete.
func (dados Dados) Enderecos() []string {
	var opcoes []string
	for _, texto := range []string{dados.Nome, dados.Nome + " " + dados.Codigo, "produto " + dados.Codigo} {
		endereco := domain.CriarEndereco(texto)
		if endereco != "" && len(endereco) <= letrasNoEndereco {
			opcoes = append(opcoes, endereco)
		}
	}
	return opcoes
}

// Duplicar prepara um rascunho igual, com código e SKUs que ninguém usa. Nada é gravado aqui.
func (produto *Produto) Duplicar(usado func(codigo string) bool) (Dados, error) {
	for numero := 2; numero < 1000; numero++ {
		copia, livre := produto.copiarCom(fmt.Sprintf("-%d", numero)), true
		if usado(copia.Codigo) {
			continue
		}
		for _, variacao := range copia.Variacoes {
			livre = livre && !usado(variacao.SKU)
		}
		if livre {
			return copia, nil
		}
	}
	return Dados{}, CopiaNaoFoiPossivel{domain.NovaFalhaDominio(domain.Conflito, "COPIA_NAO_FOI_POSSIVEL", "Já há cópias demais deste produto.")}
}

// copiarCom põe o final logo depois do código: ST-006-1 vira ST-006-2-1.
func (produto *Produto) copiarCom(final string) Dados {
	copia := produto.Dados()
	codigo := copia.Codigo
	copia.ID, copia.Endereco, copia.Situacao, copia.PublicadoEm, copia.Versao = "", "", Rascunho, time.Time{}, 0
	copia.Codigo = codigo + final
	copia.Nome += " (cópia)"
	for posicao := range copia.Variacoes {
		sku := &copia.Variacoes[posicao].SKU
		if len(*sku) >= len(codigo) && strings.EqualFold((*sku)[:len(codigo)], codigo) {
			*sku = codigo + final + (*sku)[len(codigo):]
		} else {
			*sku += final
		}
	}
	return copia
}
