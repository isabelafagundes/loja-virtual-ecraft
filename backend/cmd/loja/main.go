package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"sync"
	"syscall"
	"time"

	"ecraft/backend/application/component"
	contratos "ecraft/backend/application/service"
	"ecraft/backend/application/usecase"
	"ecraft/backend/infrastructure/banco"
	"ecraft/backend/infrastructure/configuracao"
	"ecraft/backend/infrastructure/migracao"
	"ecraft/backend/infrastructure/repo"
	"ecraft/backend/infrastructure/service"
	interfaces "ecraft/backend/interfaces/http"
)

func main() {
	if erro := executar(); erro != nil {
		slog.Error("a loja não pôde continuar", "erro", erro)
		os.Exit(1)
	}
}

func executar() error {
	if erro := configuracao.CarregarArquivo(".env"); erro != nil {
		return erro
	}
	ajustes, erro := configuracao.Carregar(os.Getenv)
	if erro != nil {
		return erro
	}

	contexto, parar := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer parar()

	conexao, erro := banco.Abrir(contexto, ajustes.Banco)
	if erro != nil {
		return erro
	}
	defer conexao.Close()
	if len(os.Args) > 1 {
		return executarComando(contexto, os.Args[1:], ajustes.Ambiente, conexao)
	}
	if erro := migracao.Subir(contexto, conexao); erro != nil {
		return erro
	}

	site := service.SiteComFotos{Site: os.DirFS(ajustes.PastaDoSite), Pasta: ajustes.PastaDeFotos}
	fotos := &service.FotoLocalService{Pasta: ajustes.PastaDeFotos, Site: site.Site}
	if _, erro := fs.Stat(site, "index.html"); erro != nil {
		if ajustes.Ambiente != configuracao.Desenvolvimento {
			return fmt.Errorf("ECRAFT_SITE: não achei o site compilado em %q", ajustes.PastaDoSite)
		}
		slog.Warn("site não compilado: só a API vai responder", "pasta", ajustes.PastaDoSite)
	}

	// Ainda não existe a ligação com a transportadora. Sem o frete, não há venda.
	if !ajustes.ServicosSimulados {
		return errors.New("o frete de verdade ainda não foi ligado: use ECRAFT_SERVICOS_SIMULADOS=true fora de producao")
	}
	vitrine := montarVitrine(conexao)
	carrinho := &component.CarrinhoComponent{Produtos: vitrine.Produtos, Estoques: vitrine.Estoques, Configuracao: vitrine.Configuracao, Frete: &service.FreteMockService{}}
	// Os testes não podem depender da internet.
	var cep contratos.CepService = service.NovoCepViaCepService()
	if ajustes.Ambiente == configuracao.Teste {
		cep = service.CepMockService{}
	}
	compra := &component.CompraComponent{
		Carrinho: carrinho, Configuracao: vitrine.Configuracao, Pedidos: usecase.NovoPedidoUseCase(repo.NovoPedidoMySQLRepo(conexao)),
		Fechamento: repo.NovoFechamentoPedidoMySQLService(conexao), Cep: cep, Agora: time.Now, Simulado: ajustes.ServicosSimulados,
	}
	provedor := service.NovoPagamentoMockService(time.Now)
	pagamento := &component.PagamentoComponent{
		Configuracao: compra.Configuracao, Pedidos: compra.Pedidos, Fechamento: compra.Fechamento,
		Provedor: provedor, Avisos: repo.NovoAvisoMySQLService(conexao), Notificacoes: repo.NovaNotificacaoMySQLService(conexao), Agora: time.Now,
	}
	correio := &service.EmailMockService{Pasta: ajustes.PastaDeEmails}
	fila := repo.NovaFilaDeEmailMySQLService(conexao)
	simulados := []string{"pagamento", "frete", "email"}
	if ajustes.Ambiente == configuracao.Teste {
		simulados = append(simulados, "cep")
	}
	google := &service.GoogleMockService{}
	conta := montarConta(conexao, vitrine)
	compra.Limite, compra.PedidosPorVisitante = conta.Limite, component.PedidosPorHora
	conta.Email, conta.Google, conta.EnderecoDaLoja, conta.Simulado = correio, google, ajustes.EnderecoDaLoja, ajustes.ServicosSimulados
	if ajustes.Ambiente == configuracao.Teste {
		// Todos os testes chegam do mesmo endereço.
		conta.TentativasPorVisitante, compra.PedidosPorVisitante = 10_000, 10_000
	}
	mensagens := &component.MensagemComponent{
		Mensagens: usecase.NovoMensagemUseCase(repo.NovoMensagemMySQLRepo(conexao)), Contato: vitrine.Contato, Email: correio, Limite: conta.Limite,
		EnderecoDaLoja: ajustes.EnderecoDaLoja, EnviosPorVisitante: component.EnviosPorHora, Agora: time.Now,
	}
	servidor := interfaces.NovoServidor(ajustes.Endereco(), interfaces.Opcoes{
		SomenteHTTPS:   ajustes.Ambiente == configuracao.Producao,
		Site:           site,
		EnderecoDaLoja: ajustes.EnderecoDaLoja,
		Saude:          conexao.PingContext,
		Vitrine:        vitrine,
		Carrinho:       carrinho,
		Compra:         compra,
		Pagamento:      pagamento,
		Conta:          conta,
		Mensagens:      mensagens,
		Painel: &component.PainelComponent{
			Conta: conta, Administradores: conta.Administradores, Pedidos: compra.Pedidos, Vitrine: vitrine, Fotos: fotos, Agora: time.Now,
			Cadastro:  usecase.NovoCadastroProdutoUseCase(repo.NovoProdutoMySQLRepo(conexao), repo.NovoCadastroProdutoMySQLService(conexao), fotos),
			Pagamento: pagamento, Etiquetas: &service.EtiquetaMockService{}, Notas: &service.NotaLocalService{Pasta: ajustes.PastaDeNotas},
			Frete: carrinho.Frete, Cep: cep, FilaDeEmail: fila, Simulados: simulados, Mensagens: mensagens.Mensagens,
		},
		Simulacao: &component.SimulacaoComponent{Pagamento: pagamento, Simulador: provedor, Google: google},
	})
	emails := &component.EmailComponent{
		Fila: fila, Pedidos: compra.Pedidos, Email: correio,
		EnderecoDaLoja: ajustes.EnderecoDaLoja, Agora: time.Now,
	}
	var rotinas sync.WaitGroup
	rotinas.Go(func() { repetir(contexto, time.Minute, "conferir pagamentos", pagamento.Conferir) })
	rotinas.Go(func() { repetir(contexto, 5*time.Second, "enviar e-mails", emails.Enviar) })
	rotinas.Go(func() { repetir(contexto, time.Minute, "avisar das mensagens", mensagens.Avisar) })
	rotinas.Go(func() { repetir(contexto, time.Hour, "limpar links e sessões", conta.Limpar) })
	rotinas.Go(func() { repetir(contexto, time.Hour, "apagar avisos antigos", pagamento.Limpar) })
	// O banco só pode fechar depois que as rotinas pararem.
	defer func() { parar(); rotinas.Wait() }()
	falha := make(chan error, 1)
	go func() { falha <- servidor.ListenAndServe() }()
	slog.Info("loja no ar", "endereco", ajustes.Endereco(), "ambiente", ajustes.Ambiente, "servicos_simulados", ajustes.ServicosSimulados)

	select {
	case erro := <-falha:
		return erro
	case <-contexto.Done():
	}
	slog.Info("encerrando")
	limite, cancelar := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancelar()
	if erro := servidor.Shutdown(limite); erro != nil && !errors.Is(erro, http.ErrServerClosed) {
		return erro
	}
	return nil
}

// repetir roda a tarefa logo e depois a cada intervalo, até a loja ser desligada.
func repetir(contexto context.Context, intervalo time.Duration, nome string, tarefa func(context.Context) error) {
	relogio := time.NewTicker(intervalo)
	defer relogio.Stop()
	for {
		if erro := tarefa(contexto); erro != nil && contexto.Err() == nil {
			slog.Error("a rotina falhou e vai tentar de novo", "rotina", nome, "erro", erro)
		}
		select {
		case <-contexto.Done():
			return
		case <-relogio.C:
		}
	}
}

// executarComando atende o que se faz pelo terminal, com a loja ligada ou não.
func executarComando(contexto context.Context, comando []string, ambiente configuracao.Ambiente, conexao *sql.DB) error {
	switch comando[0] {
	case "exemplo":
		return gravarExemplo(contexto, ambiente, conexao)
	case "administrador":
		return cadastrarAdministrador(contexto, comando[1:], conexao)
	}
	return fmt.Errorf("comando %q não existe, use exemplo ou administrador", comando[0])
}

// cadastrarAdministrador serve para a primeira pessoa. As outras ela cadastra no painel.
func cadastrarAdministrador(contexto context.Context, dados []string, conexao *sql.DB) error {
	if len(dados) < 2 {
		return errors.New(`diga o e-mail e o nome, assim: loja administrador ana@exemplo.com "Ana Exemplo"`)
	}
	if erro := migracao.Subir(contexto, conexao); erro != nil {
		return erro
	}
	pessoas := usecase.NovoAdministradorUseCase(repo.NovoAdministradorMySQLRepo(conexao))
	if erro := pessoas.Cadastrar(contexto, dados[0], strings.Join(dados[1:], " "), time.Now()); erro != nil {
		return erro
	}
	slog.Info("pronto: essa pessoa já pode entrar na loja com o e-mail dela e abrir /painel")
	return nil
}

// gravarExemplo põe na loja o catálogo fictício.
func gravarExemplo(contexto context.Context, ambiente configuracao.Ambiente, conexao *sql.DB) error {
	if ambiente == configuracao.Producao {
		return errors.New("o catálogo de exemplo é proibido em producao")
	}
	// Em teste, cada execução começa do zero.
	if ambiente == configuracao.Teste {
		if erro := migracao.DescerTudo(contexto, conexao); erro != nil {
			return erro
		}
	}
	if erro := migracao.Subir(contexto, conexao); erro != nil {
		return erro
	}
	erro := repo.CarregarExemplo(contexto, time.Now(), repo.NovoDepartamentoMySQLRepo(conexao), repo.NovoProdutoMySQLRepo(conexao), repo.NovoEstoqueMySQLRepo(conexao))
	if erro != nil {
		return erro
	}
	if erro := repo.CarregarHomeExemplo(contexto, repo.NovoBannerMySQLRepo(conexao), repo.NovoHomeMySQLRepo(conexao), repo.NovoProdutoMySQLRepo(conexao)); erro != nil {
		return erro
	}
	// Os mais buscados do protótipo.
	termos := usecase.NovoTermoBuscadoUseCase(repo.NovoTermoBuscadoMySQLRepo(conexao))
	for _, texto := range []string{"flores", "caneta para tecido", "pincel", "coração", "termocolante"} {
		if erro := termos.Contar(contexto, texto, time.Now()); erro != nil {
			return erro
		}
	}
	slog.Info("catálogo de exemplo gravado")
	return nil
}

func montarConta(conexao *sql.DB, vitrine *component.VitrineComponent) *component.ContaComponent {
	return &component.ContaComponent{
		Administradores: usecase.NovoAdministradorUseCase(repo.NovoAdministradorMySQLRepo(conexao)),
		Clientes:        usecase.NovoClienteUseCase(repo.NovoClienteMySQLRepo(conexao)), Acessos: usecase.NovoAcessoUseCase(repo.NovoAcessoMySQLRepo(conexao)),
		Sessoes: usecase.NovoSessaoUseCase(repo.NovoSessaoMySQLRepo(conexao)), Carrinhos: usecase.NovoCarrinhoUseCase(repo.NovoCarrinhoMySQLRepo(conexao)),
		Pedidos: usecase.NovoPedidoUseCase(repo.NovoPedidoMySQLRepo(conexao)), Vitrine: vitrine, Exclusao: repo.NovaExclusaoContaMySQLService(conexao),
		Limite: &service.LimiteMemoriaService{Agora: time.Now}, TentativasPorVisitante: 30, Agora: time.Now,
	}
}

func montarVitrine(conexao *sql.DB) *component.VitrineComponent {
	return &component.VitrineComponent{
		Produtos:      usecase.NovoProdutoUseCase(repo.NovoProdutoMySQLRepo(conexao)),
		Departamentos: usecase.NovoDepartamentoUseCase(repo.NovoDepartamentoMySQLRepo(conexao)),
		Estoques:      usecase.NovoEstoqueUseCase(repo.NovoEstoqueMySQLRepo(conexao)),
		Configuracao:  usecase.NovoConfiguracaoUseCase(repo.NovoConfiguracaoMySQLRepo(conexao)),
		Termos:        usecase.NovoTermoBuscadoUseCase(repo.NovoTermoBuscadoMySQLRepo(conexao)),
		Banners:       usecase.NovoBannerUseCase(repo.NovoBannerMySQLRepo(conexao)),
		Home:          usecase.NovoHomeUseCase(repo.NovoHomeMySQLRepo(conexao)),
		Vendas:        usecase.NovoVendaUseCase(repo.NovoPedidoMySQLRepo(conexao)),
		Contato:       usecase.NovoContatoUseCase(repo.NovoContatoMySQLRepo(conexao)),
		Textos:        usecase.NovoTextoUseCase(repo.NovoTextoMySQLRepo(conexao)),
		Agora:         time.Now,
	}
}
