package vitrine

import (
	"strings"
	"unicode/utf8"

	"ecraft/backend/domain"
	"ecraft/backend/domain/departamento"
	"ecraft/backend/domain/produto"
)

const (
	nomeDaLoja        = "eCraft"
	letrasNaDescricao = 160
	descricaoDaLoja   = "Stencils feitos por nós, canetas de tecido, pincéis e termocolantes para o seu artesanato."
)

// Pagina é o que o Google e a prévia de links leem antes de a tela ser montada.
// Os títulos são os mesmos que o React mostra na aba.
type Pagina struct {
	domain.ObjetoDeValor
	Titulo string
	// Nome é o título sem o nome da loja, para a prévia no WhatsApp.
	Nome      string
	Descricao string
	Foto      string
	// Caminho é o endereço oficial, sem filtros. Vazio quer dizer que a página não deve aparecer no Google.
	Caminho string
	Ofertas []Oferta
	Marca   string
	Codigo  string
}

type Oferta struct {
	domain.ObjetoDeValor
	SKU        string
	Preco      domain.Dinheiro
	Disponivel bool
}

func novaPagina(nome, descricao, caminho string) Pagina {
	return Pagina{Titulo: nome + " — " + nomeDaLoja, Nome: nome, Descricao: resumirTexto(descricao), Caminho: caminho}
}

// PaginaSimples atende os endereços fixos. O falso quer dizer que o endereço não existe.
func PaginaSimples(caminho string) (Pagina, bool) {
	switch caminho {
	case "/":
		pagina := novaPagina(nomeDaLoja, descricaoDaLoja, caminho)
		pagina.Titulo = "eCraft — Stencils e Pintura"
		return pagina, true
	case "/produtos":
		return novaPagina("Todos os produtos", descricaoDaLoja, caminho), true
	case "/novidades":
		return novaPagina("Novidades", "O que chegou há pouco na loja. "+descricaoDaLoja, caminho), true
	case "/saldao":
		return novaPagina("Saldão", "Últimas peças, sempre com preço baixo. "+descricaoDaLoja, caminho), true
	case "/ajuda":
		return novaPagina("Ajuda", "Como comprar, pagar, acompanhar o pedido e falar com a gente.", caminho), true
	}
	return Pagina{}, false
}

// PaginaInterna existe, mas não deve aparecer no Google: busca, carrinho, compra e conta.
func PaginaInterna() Pagina { return novaPagina(nomeDaLoja, descricaoDaLoja, "") }

func PaginaNaoEncontrada() Pagina {
	return novaPagina("Página não encontrada", descricaoDaLoja, "")
}

// PaginaDoDepartamento recebe sub vazio para o departamento inteiro.
func PaginaDoDepartamento(item *departamento.Departamento, sub string) (Pagina, bool) {
	dados := item.Dados()
	pagina := novaPagina(dados.Nome, dados.Frase+" "+descricaoDaLoja, "/departamento/"+dados.ID)
	pagina.Foto = dados.Foto
	if sub == "" {
		return pagina, true
	}
	for _, existente := range dados.Subdepartamentos {
		if existente.ID == sub {
			daSub := novaPagina(existente.Nome, existente.Nome+", em "+dados.Nome+". "+descricaoDaLoja, pagina.Caminho+"/"+sub)
			daSub.Foto = dados.Foto
			return daSub, true
		}
	}
	return Pagina{}, false
}

// PaginaDoProduto põe o preço na descrição, que é o que aparece na prévia do WhatsApp.
func PaginaDoProduto(item *produto.Produto, disponiveis map[string]int) Pagina {
	dados := item.Dados()
	menor, maior := dados.Variacoes[0].Preco, dados.Variacoes[0].Preco
	var ofertas []Oferta
	for _, variacao := range dados.Variacoes {
		menor, maior = min(menor, variacao.Preco), max(maior, variacao.Preco)
		ofertas = append(ofertas, Oferta{SKU: variacao.SKU, Preco: variacao.Preco, Disponivel: disponiveis[variacao.SKU] > 0})
	}
	preco := menor.String()
	if maior > menor {
		preco = "A partir de " + preco
	}
	pagina := novaPagina(dados.Nome, preco+". "+dados.Descricao, "/produto/"+dados.Endereco)
	pagina.Ofertas, pagina.Marca, pagina.Codigo = ofertas, dados.Marca, dados.Codigo
	if len(dados.Fotos) > 0 {
		pagina.Foto = dados.Fotos[0].Arquivo
	}
	return pagina
}

// resumirTexto junta as linhas e corta entre duas palavras.
func resumirTexto(texto string) string {
	palavras := strings.Fields(texto)
	resumo := ""
	for _, palavra := range palavras {
		if utf8.RuneCountInString(resumo)+1+utf8.RuneCountInString(palavra) > letrasNaDescricao {
			return resumo + "…"
		}
		resumo = strings.TrimSpace(resumo + " " + palavra)
	}
	return resumo
}
