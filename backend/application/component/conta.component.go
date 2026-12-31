package component

import (
	"context"
	"errors"
	"time"

	"ecraft/backend/application/service"
	"ecraft/backend/application/usecase"
	"ecraft/backend/domain"
	"ecraft/backend/domain/administrador"
	"ecraft/backend/domain/carrinho"
	"ecraft/backend/domain/cliente"
	"ecraft/backend/domain/produto"
)

const (
	linksPorEmail    = 5
	periodoPorEmail  = time.Hour
	periodoVisitante = 15 * time.Minute
)

type ContaComponent struct {
	Clientes        *usecase.ClienteUseCase
	Administradores *usecase.AdministradorUseCase
	Acessos         *usecase.AcessoUseCase
	Sessoes         *usecase.SessaoUseCase
	Carrinhos       *usecase.CarrinhoUseCase
	Pedidos         *usecase.PedidoUseCase
	Vitrine         *VitrineComponent
	Exclusao        service.ExclusaoContaService
	Email           service.EmailService
	Google          service.LoginGoogleService
	Limite          service.LimiteService
	EnderecoDaLoja  string
	// TentativasPorVisitante vale para cada endereço de internet, a cada 15 minutos.
	TentativasPorVisitante int
	Agora                  func() time.Time
	// Simulado devolve o link na resposta, porque nenhum e-mail sai de verdade.
	Simulado bool
}

// ResumoSessao diz ao navegador quem está usando a loja.
type ResumoSessao struct {
	domain.ObjetoDeValor `json:"-"`
	Entrou               bool   `json:"entrou"`
	Nome                 string `json:"nome"`
	Email                string `json:"email"`
	// Administra mostra o caminho do painel. Quem libera cada rota é o PainelComponent.
	Administra bool            `json:"administra"`
	Carrinho   []carrinho.Item `json:"carrinho"`
	// Favoritos são os endereços dos produtos, para pintar os corações.
	Favoritos []string `json:"favoritos"`
}

// Entrada é o resultado de entrar. O código da sessão vai só no cookie.
type Entrada struct {
	domain.ObjetoDeValor `json:"-"`
	Codigo               string       `json:"-"`
	Volta                string       `json:"volta"`
	Sessao               ResumoSessao `json:"sessao"`
}

type LinkPedido struct {
	domain.ObjetoDeValor `json:"-"`
	// LinkSimulado só existe na demonstração.
	LinkSimulado string `json:"linkSimulado,omitempty"`
}

// Visita é o que se sabe do navegador antes de ela entrar.
type Visita struct {
	Endereco string
	// Sessao é o código que já estava no cookie, se houver.
	Sessao   string
	Carrinho carrinho.Dados
}

func (component *ContaComponent) conferirLimite(visitante string) error {
	if component.Limite.Permitir("visitante "+visitante, component.TentativasPorVisitante, periodoVisitante) {
		return nil
	}
	return cliente.NovoMuitasTentativas("Foram muitas tentativas seguidas. Espere 15 minutos e tente de novo.")
}

// PedirLink responde igual para quem tem e para quem não tem conta: ninguém descobre
// por aqui se um e-mail compra na loja.
func (component *ContaComponent) PedirLink(contexto context.Context, visitante, email string, destino cliente.Destino) (LinkPedido, error) {
	if erro := component.conferirLimite(visitante); erro != nil {
		return LinkPedido{}, erro
	}
	conferido, erro := cliente.CriarEmail(email)
	if erro != nil {
		return LinkPedido{}, erro
	}
	if !component.Limite.Permitir("email "+conferido, linksPorEmail, periodoPorEmail) {
		return LinkPedido{}, cliente.NovoMuitasTentativas("Já mandamos alguns links para este e-mail. Procure o mais novo, também na pasta de spam, ou espere 1 hora.")
	}
	acesso, codigo, erro := component.Acessos.CriarLink(contexto, conferido, destino, component.Agora())
	if erro != nil {
		return LinkPedido{}, erro
	}
	if erro := component.Email.Enviar(contexto, acesso.EscreverLink(codigo, component.EnderecoDaLoja)); erro != nil {
		return LinkPedido{}, errors.Join(service.EmailForaDoAr{FalhaDominio: domain.NovaFalhaDominio(domain.Indisponivel, "EMAIL_FORA_DO_AR", "Não conseguimos mandar o e-mail agora. Tente de novo em instantes.")}, erro)
	}
	if component.Simulado {
		return LinkPedido{LinkSimulado: "/entrar/" + codigo}, nil
	}
	return LinkPedido{}, nil
}

func (component *ContaComponent) EntrarPorLink(contexto context.Context, codigo string, visita Visita) (Entrada, error) {
	if erro := component.conferirLimite(visita.Endereco); erro != nil {
		return Entrada{}, erro
	}
	acesso, erro := component.Acessos.Usar(contexto, codigo, cliente.PorLink, component.Agora())
	if erro != nil {
		return Entrada{}, erro
	}
	return component.entrar(contexto, acesso.Email, "", acesso, visita)
}

// IrParaGoogle devolve a página do Google e o estado, que fica num cookie até a volta.
func (component *ContaComponent) IrParaGoogle(contexto context.Context, visitante string, destino cliente.Destino) (endereco, estado string, erro error) {
	if erro := component.conferirLimite(visitante); erro != nil {
		return "", "", erro
	}
	if estado, erro = component.Acessos.CriarGoogle(contexto, destino, component.Agora()); erro != nil {
		return "", "", erro
	}
	endereco, erro = component.Google.Iniciar(contexto, estado)
	return endereco, estado, erro
}

func (component *ContaComponent) EntrarPorGoogle(contexto context.Context, codigo, estado string, visita Visita) (Entrada, error) {
	if erro := component.conferirLimite(visita.Endereco); erro != nil {
		return Entrada{}, erro
	}
	acesso, erro := component.Acessos.Usar(contexto, estado, cliente.PorGoogle, component.Agora())
	if erro != nil {
		return Entrada{}, erro
	}
	identidade, erro := component.Google.Concluir(contexto, codigo)
	if erro != nil {
		return Entrada{}, erro
	}
	// Sem a confirmação, alguém poderia usar o e-mail de outra pessoa e ver os pedidos dela.
	if !identidade.EmailConfirmado {
		return Entrada{}, cliente.NovoAcessoRecusado()
	}
	return component.entrar(contexto, identidade.Email, identidade.Nome, acesso, visita)
}

func (component *ContaComponent) entrar(contexto context.Context, email, nome string, acesso cliente.DadosDoAcesso, visita Visita) (Entrada, error) {
	dona, erro := component.Clientes.ObterOuCriar(contexto, email, nome, component.Agora())
	if erro != nil {
		return Entrada{}, erro
	}
	if dona, erro = component.completar(contexto, dona, nome, acesso.Favorito); erro != nil {
		return Entrada{}, erro
	}
	junto, erro := component.Carrinhos.Juntar(contexto, dona.Dados().ID, visita.Carrinho)
	if erro != nil {
		return Entrada{}, erro
	}
	if erro := component.Sessoes.Fechar(contexto, visita.Sessao); erro != nil {
		return Entrada{}, erro
	}
	codigo, erro := component.Sessoes.Abrir(contexto, dona.Dados().ID, component.Agora())
	if erro != nil {
		return Entrada{}, erro
	}
	sessao, erro := component.resumirSessao(contexto, dona, junto)
	return Entrada{Codigo: codigo, Volta: acesso.Volta, Sessao: sessao}, erro
}

// QuemEntrou recusa com PrecisaEntrar quem não tem sessão. Toda rota da conta começa por aqui.
func (component *ContaComponent) QuemEntrou(contexto context.Context, codigo string) (*cliente.Cliente, error) {
	sessao, erro := component.Sessoes.Obter(contexto, codigo, component.Agora())
	if erro != nil {
		return nil, erro
	}
	return component.Clientes.ObterPorID(contexto, sessao.Cliente)
}

// completar guarda o que se soube na entrada: o nome do Google e o favorito que ela pediu antes.
func (component *ContaComponent) completar(contexto context.Context, dona *cliente.Cliente, nome, favorito string) (*cliente.Cliente, error) {
	id := ""
	if favorito != "" {
		// O produto pode ter saído da loja, ou o endereço ser inventado. Ela entra do mesmo jeito.
		if achado, erro := component.Vitrine.Produtos.ObterNaLojaPorEndereco(contexto, favorito); erro == nil {
			id = achado.Dados().ID
		} else if !errors.As(erro, new(produto.ProdutoNaoEncontrado)) {
			return nil, erro
		}
	}
	if id == "" && (nome == "" || dona.Dados().Nome != "") {
		return dona, nil
	}
	return component.Clientes.Alterar(contexto, dona.Dados().ID, func(dona *cliente.Cliente) error {
		dona.CompletarNome(nome)
		if id == "" {
			return nil
		}
		if erro := dona.Favoritar(id); !errors.As(erro, new(cliente.ContaCheia)) {
			return erro
		}
		return nil
	})
}

// ObterSessao não trata a visitante como erro: a loja pergunta isso em toda visita.
func (component *ContaComponent) ObterSessao(contexto context.Context, codigo string) (ResumoSessao, error) {
	dona, erro := component.QuemEntrou(contexto, codigo)
	if errors.As(erro, new(cliente.PrecisaEntrar)) {
		return ResumoSessao{Carrinho: []carrinho.Item{}, Favoritos: []string{}}, nil
	}
	if erro != nil {
		return ResumoSessao{}, erro
	}
	guardado, erro := component.Carrinhos.Obter(contexto, dona.Dados().ID)
	if erro != nil {
		return ResumoSessao{}, erro
	}
	return component.resumirSessao(contexto, dona, guardado)
}

func (component *ContaComponent) resumirSessao(contexto context.Context, dona *cliente.Cliente, guardado *carrinho.Carrinho) (ResumoSessao, error) {
	dados := dona.Dados()
	_, semAcesso := component.Administradores.ObterPorEmail(contexto, dados.Email)
	if semAcesso != nil && !errors.As(semAcesso, new(administrador.SemAcesso)) {
		return ResumoSessao{}, semAcesso
	}
	favoritos, erro := component.Vitrine.enderecosDe(contexto, dados.Favoritos)
	return ResumoSessao{Entrou: true, Nome: dados.Nome, Email: dados.Email, Administra: semAcesso == nil, Favoritos: favoritos, Carrinho: append([]carrinho.Item{}, guardado.Dados().Itens...)}, erro
}

func (component *ContaComponent) Sair(contexto context.Context, codigo string) error {
	return component.Sessoes.Fechar(contexto, codigo)
}

func (component *ContaComponent) GuardarCarrinho(contexto context.Context, codigo string, dados carrinho.Dados) error {
	dona, erro := component.QuemEntrou(contexto, codigo)
	if erro != nil {
		return erro
	}
	return component.Carrinhos.Trocar(contexto, dona.Dados().ID, dados)
}

// Limpar apaga links e sessões vencidos, e os dados dos pedidos que terminaram depois da exclusão da conta.
func (component *ContaComponent) Limpar(contexto context.Context) error {
	agora := component.Agora()
	return errors.Join(component.Acessos.ExcluirVencidos(contexto, agora), component.Sessoes.ExcluirVencidas(contexto, agora), component.Exclusao.EsquecerPedidos(contexto))
}
