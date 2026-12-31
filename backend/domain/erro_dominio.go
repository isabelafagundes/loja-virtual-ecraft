package domain

type CategoriaErro int

const (
	DadoInvalido CategoriaErro = iota + 1
	NaoEncontrado
	Conflito
	SemPermissao
	// Indisponivel: um serviço de fora não respondeu. Tentar de novo pode resolver.
	Indisponivel
	// NaoEntrou: falta entrar na conta.
	NaoEntrou
	MuitasTentativas
)

// ErroDominio tem mensagem pronta para mostrar à cliente.
// Erro que não seja ErroDominio é falha interna e nunca é mostrado.
type ErroDominio interface {
	error
	Categoria() CategoriaErro
	Codigo() string
}

// FalhaDominio é a base que os erros tipados embutem, por exemplo:
//
//	type ProdutoNaoEncontrado struct{ domain.FalhaDominio }
type FalhaDominio struct {
	categoria CategoriaErro
	codigo    string
	mensagem  string
}

func NovaFalhaDominio(categoria CategoriaErro, codigo, mensagem string) FalhaDominio {
	return FalhaDominio{categoria: categoria, codigo: codigo, mensagem: mensagem}
}

// DadoErrado diz qual campo do formulário precisa de correção.
type DadoErrado struct {
	FalhaDominio
	campo string
}

func NovoDadoErrado(campo, mensagem string) DadoErrado {
	return DadoErrado{NovaFalhaDominio(DadoInvalido, "DADO_ERRADO", mensagem), campo}
}

func (erro DadoErrado) Campo() string { return erro.campo }

func (falha FalhaDominio) Error() string            { return falha.mensagem }
func (falha FalhaDominio) Categoria() CategoriaErro { return falha.categoria }
func (falha FalhaDominio) Codigo() string           { return falha.codigo }
