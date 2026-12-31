package service

import (
	"context"

	"ecraft/backend/domain"
	"ecraft/backend/domain/estoque"
	"ecraft/backend/domain/produto"
)

// CadastroProdutoService grava o produto e o estoque das opções novas juntos, ou nenhum dos dois.
type CadastroProdutoService interface {
	// Salvar abre o estoque de cada SKU da lista e chama mudar para pôr a primeira quantidade.
	// Recusa como o ProdutoRepo.
	Salvar(contexto context.Context, novo *produto.Produto, skus []string, mudar func(*estoque.Estoque) error) error
}

// FotoRecusada diz por que o arquivo não serve.
type FotoRecusada struct{ domain.FalhaDominio }

func NovoFotoRecusada(mensagem string) error {
	return FotoRecusada{domain.NovaFalhaDominio(domain.DadoInvalido, "FOTO_INVALIDA", mensagem)}
}

// ArmazenamentoFotoService guarda as fotos que a família envia.
type ArmazenamentoFotoService interface {
	// Guardar confere se é mesmo uma foto, faz as cópias menores e devolve o nome dado por ele.
	Guardar(contexto context.Context, conteudo []byte) (string, error)
	Existe(arquivo string) bool
}
