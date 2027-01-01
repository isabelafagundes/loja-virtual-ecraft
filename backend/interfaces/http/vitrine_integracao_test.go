package http

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"testing"
	"time"

	"ecraft/backend/application/component"
	"ecraft/backend/application/usecase"
	"ecraft/backend/domain/banner"
	"ecraft/backend/domain/configuracao"
	"ecraft/backend/domain/estoque"
	"ecraft/backend/domain/produto"
	"ecraft/backend/domain/vitrine"
	"ecraft/backend/infrastructure/banco/bancoteste"
	"ecraft/backend/infrastructure/repo"
	"ecraft/backend/infrastructure/service"
)

func vitrineDeTeste() *component.VitrineComponent {
	departamentos := repo.NovoDepartamentoMockRepo()
	return &component.VitrineComponent{
		Produtos: usecase.NovoProdutoUseCase(repo.NovoProdutoMockRepo(departamentos)), Departamentos: usecase.NovoDepartamentoUseCase(departamentos),
		Estoques: usecase.NovoEstoqueUseCase(repo.NovoEstoqueMockRepo()), Configuracao: usecase.NovoConfiguracaoUseCase(repo.NovoConfiguracaoMockRepo()),
		Termos: usecase.NovoTermoBuscadoUseCase(repo.NovoTermoBuscadoMockRepo()), Banners: usecase.NovoBannerUseCase(repo.NovoBannerMockRepo()),
		Home: usecase.NovoHomeUseCase(repo.NovoHomeMockRepo()), Vendas: usecase.NovoVendaUseCase(&repo.VendaMockRepo{}), Agora: time.Now,
	}
}

func lojaMySQL(t *testing.T) (*sql.DB, *http.ServeMux) {
	t.Helper()
	banco := bancoteste.Abrir(t, "http")
	return banco, novasRotas(opcoesMySQL(banco))
}

func opcoesMySQL(banco *sql.DB) Opcoes {
	vitrine := &component.VitrineComponent{
		Produtos: usecase.NovoProdutoUseCase(repo.NovoProdutoMySQLRepo(banco)), Departamentos: usecase.NovoDepartamentoUseCase(repo.NovoDepartamentoMySQLRepo(banco)),
		Estoques: usecase.NovoEstoqueUseCase(repo.NovoEstoqueMySQLRepo(banco)), Configuracao: usecase.NovoConfiguracaoUseCase(repo.NovoConfiguracaoMySQLRepo(banco)),
		Termos: usecase.NovoTermoBuscadoUseCase(repo.NovoTermoBuscadoMySQLRepo(banco)), Banners: usecase.NovoBannerUseCase(repo.NovoBannerMySQLRepo(banco)),
		Home: usecase.NovoHomeUseCase(repo.NovoHomeMySQLRepo(banco)), Vendas: usecase.NovoVendaUseCase(repo.NovoPedidoMySQLRepo(banco)), Agora: time.Now,
		Contato: usecase.NovoContatoUseCase(repo.NovoContatoMySQLRepo(banco)), Textos: usecase.NovoTextoUseCase(repo.NovoTextoMySQLRepo(banco)),
	}
	carrinho := carrinhoDeTeste(vitrine, &service.FreteMockService{})
	compra := &component.CompraComponent{
		Carrinho: carrinho, Configuracao: vitrine.Configuracao, Pedidos: usecase.NovoPedidoUseCase(repo.NovoPedidoMySQLRepo(banco)),
		Fechamento: repo.NovoFechamentoPedidoMySQLService(banco), Cep: service.CepMockService{}, Agora: time.Now, Simulado: true,
	}
	provedor := service.NovoPagamentoMockService(time.Now)
	pagamento := &component.PagamentoComponent{
		Configuracao: vitrine.Configuracao, Pedidos: compra.Pedidos, Fechamento: compra.Fechamento, Provedor: provedor, Avisos: repo.NovoAvisoMySQLService(banco), Notificacoes: repo.NovaNotificacaoMySQLService(banco), Agora: time.Now,
	}
	google := &service.GoogleMockService{}
	conta := &component.ContaComponent{
		Administradores: usecase.NovoAdministradorUseCase(repo.NovoAdministradorMySQLRepo(banco)),
		Clientes:        usecase.NovoClienteUseCase(repo.NovoClienteMySQLRepo(banco)), Acessos: usecase.NovoAcessoUseCase(repo.NovoAcessoMySQLRepo(banco)),
		Sessoes: usecase.NovoSessaoUseCase(repo.NovoSessaoMySQLRepo(banco)), Carrinhos: usecase.NovoCarrinhoUseCase(repo.NovoCarrinhoMySQLRepo(banco)),
		Pedidos: usecase.NovoPedidoUseCase(repo.NovoPedidoMySQLRepo(banco)), Vitrine: vitrine, Exclusao: repo.NovaExclusaoContaMySQLService(banco),
		Email: &caixaDeEntrada{}, Google: google, Limite: &service.LimiteMemoriaService{Agora: time.Now}, TentativasPorVisitante: 1000, EnderecoDaLoja: "https://loja.test", Agora: time.Now, Simulado: true,
	}
	compra.Limite, compra.PedidosPorVisitante = conta.Limite, 1000
	fotos := &service.FotoLocalService{Site: siteDeTeste}
	painel := &component.PainelComponent{Fotos: fotos, Cadastro: usecase.NovoCadastroProdutoUseCase(repo.NovoProdutoMySQLRepo(banco), repo.NovoCadastroProdutoMySQLService(banco), fotos), Conta: conta, Administradores: conta.Administradores, Pedidos: compra.Pedidos, Vitrine: vitrine, Agora: time.Now,
		Pagamento: pagamento, Etiquetas: &service.EtiquetaMockService{}, Notas: &service.NotaLocalService{},
		Frete: carrinho.Frete, Cep: compra.Cep, FilaDeEmail: repo.NovaFilaDeEmailMySQLService(banco), Simulados: []string{"pagamento", "frete", "email", "cep"}, Mensagens: usecase.NovoMensagemUseCase(repo.NovoMensagemMySQLRepo(banco))}
	mensagens := &component.MensagemComponent{Mensagens: painel.Mensagens, Contato: vitrine.Contato, Email: conta.Email, Limite: conta.Limite, EnderecoDaLoja: conta.EnderecoDaLoja, EnviosPorVisitante: component.EnviosPorHora, Agora: time.Now}
	return Opcoes{Conta: conta, Mensagens: mensagens, Painel: painel, Site: siteDeTeste, Saude: banco.PingContext, Vitrine: vitrine, Carrinho: carrinho, Compra: compra, Pagamento: pagamento,
		Simulacao: &component.SimulacaoComponent{Pagamento: pagamento, Simulador: provedor, Google: google}}
}

func useCasesMySQL(banco *sql.DB) (*usecase.ProdutoUseCase, *usecase.EstoqueUseCase, *usecase.ConfiguracaoUseCase) {
	return usecase.NovoProdutoUseCase(repo.NovoProdutoMySQLRepo(banco)), usecase.NovoEstoqueUseCase(repo.NovoEstoqueMySQLRepo(banco)), usecase.NovoConfiguracaoUseCase(repo.NovoConfiguracaoMySQLRepo(banco))
}

func pedir(t *testing.T, rotas *http.ServeMux, metodo, endereco, corpo string, status int, destino any) string {
	t.Helper()
	var envio io.Reader
	if corpo != "" {
		envio = strings.NewReader(corpo)
	}
	gravador := httptest.NewRecorder()
	rotas.ServeHTTP(gravador, httptest.NewRequest(metodo, endereco, envio))
	if gravador.Code != status {
		t.Fatalf("%s %s: %d, esperava %d: %s", metodo, endereco, gravador.Code, status, gravador.Body)
	}
	texto := gravador.Body.String()
	if destino != nil {
		if erro := json.Unmarshal([]byte(texto), destino); erro != nil {
			t.Fatal(erro)
		}
	}
	return texto
}

func TestVitrineVazia(t *testing.T) {
	_, rotas := lojaMySQL(t)
	for endereco, esperado := range map[string]string{
		"/api/departamentos":      `[]`,
		"/api/buscas":             `[]`,
		"/api/sugestoes?q=flores": `[]`,
		"/api/sugestoes":          `[]`,
		"/api/home":               `{"banners":[],"novidades":[],"maisVendidos":[],"comoComprar":true}`,
		"/api/produtos":           `{"produtos":[],"total":0,"temMais":false,"opcoes":{"tipos":[],"marcas":[],"cores":[],"tamanhos":[]}}`,
	} {
		if texto := pedir(t, rotas, "GET", endereco, "", 200, nil); texto != esperado {
			t.Errorf("%s: %s", endereco, texto)
		}
	}
	pedir(t, rotas, "GET", "/api/produtos/nada", "", 404, nil)
}

func TestVitrineComCatalogo(t *testing.T) {
	banco, rotas := lojaMySQL(t)
	contexto, produtos, estoques := context.Background(), repo.NovoProdutoMySQLRepo(banco), repo.NovoEstoqueMySQLRepo(banco)
	if erro := repo.CarregarExemplo(contexto, time.Now(), repo.NovoDepartamentoMySQLRepo(banco), produtos, estoques); erro != nil {
		t.Fatal(erro)
	}
	listar := func(t *testing.T, consulta string) vitrine.Listagem {
		t.Helper()
		var listagem vitrine.Listagem
		pedir(t, rotas, "GET", "/api/produtos?"+consulta, "", 200, &listagem)
		return listagem
	}

	t.Run("menu", func(t *testing.T) {
		var menu []vitrine.ResumoDepartamento
		pedir(t, rotas, "GET", "/api/departamentos", "", 200, &menu)
		if len(menu) != 4 || menu[0].ID != "stencils" || len(menu[0].Subdepartamentos) != 5 {
			t.Errorf("%+v", menu)
		}
	})

	t.Run("home", func(t *testing.T) {
		banners, homes := repo.NovoBannerMySQLRepo(banco), repo.NovoHomeMySQLRepo(banco)
		if erro := repo.CarregarHomeExemplo(contexto, banners, homes, produtos); erro != nil {
			t.Fatal(erro)
		}
		vencido, erro := banner.CriarBanner(banner.Dados{ID: "vencido", Titulo: "Natal", TextoBotao: "Ver", Destino: "/saldao", Foto: "a.webp", DescricaoFoto: "A", Ativo: true, Fim: time.Now().Add(-time.Hour)})
		if erro != nil {
			t.Fatal(erro)
		}
		if erro := banners.Salvar(contexto, vencido); erro != nil {
			t.Fatal(erro)
		}
		var home vitrine.ResumoHome
		texto := pedir(t, rotas, "GET", "/api/home", "", 200, &home)
		if len(home.Banners) != 3 || home.Banners[0].Destino != "/departamento/stencils" || len(home.Novidades) != 4 || !home.Novidades[0].Novo ||
			len(home.MaisVendidos) != 4 || home.MaisVendidos[0].Endereco != "coracao-mae" || !home.ComoComprar {
			t.Errorf("%+v", home)
		}
		if strings.Contains(strings.ToLower(texto), "tinta") {
			t.Error("a loja não vende tintas:", texto)
		}
	})

	t.Run("vantagens seguem a configuração", func(t *testing.T) {
		regras := repo.NovoConfiguracaoMySQLRepo(banco)
		atual, erro := regras.Obter(contexto)
		if erro != nil {
			t.Fatal(erro)
		}
		dados := atual.Dados()
		dados.FreteGratisMinimo, dados.FreteGratisEstados = 150_00, []string{"SP"}
		if erro := regras.Salvar(contexto, configuracao.CarregarConfiguracao(dados)); erro != nil {
			t.Fatal(erro)
		}
		esperado := `{"freteGratisMinimoCentavos":15000,"freteGratisNoBrasil":false,"parcelamentoMinimoCentavos":10000,"parcelasMaximas":3,"formas":["pix","cartao","boleto","saldo"]}`
		if texto := pedir(t, rotas, "GET", "/api/vantagens", "", 200, nil); texto != esperado {
			t.Error(texto)
		}
	})

	t.Run("filtros", func(t *testing.T) {
		for consulta, esperado := range map[string]int{
			"": 12, "departamento=stencils": 7, "departamento=stencils&sub=baby": 1, "novidades=1": 4, "q=coracao": 1,
			"departamento=stencils&sub=baby&preco=50-": 0, "q=zzz": 0, "q=" + url.QueryEscape("%"): 0, "cor=rosa": 1,
			"marca=" + url.QueryEscape("marca de exemplo"): 5,
		} {
			if listagem := listar(t, consulta); listagem.Total != esperado || len(listagem.Produtos) != esperado {
				t.Errorf("%q: %d, esperava %d", consulta, listagem.Total, esperado)
			}
		}
	})

	t.Run("ordem", func(t *testing.T) {
		precos := func(consulta string) []int {
			var valores []int
			for _, item := range listar(t, consulta).Produtos {
				valores = append(valores, int(item.Preco))
			}
			return valores
		}
		if menor := precos("ordem=menor"); !slices.IsSorted(menor) {
			t.Errorf("menor preço: %v", menor)
		}
		maior := precos("ordem=maior")
		slices.Reverse(maior)
		if !slices.IsSorted(maior) {
			t.Errorf("maior preço, ao contrário: %v", maior)
		}
		if novo := listar(t, "ordem=novo").Produtos; !novo[0].Novo || !novo[3].Novo || novo[4].Novo {
			t.Error("novidades não vieram primeiro")
		}
	})

	t.Run("parâmetros inválidos", func(t *testing.T) {
		for consulta, status := range map[string]int{
			"ordem=x": 422, "paginas=x": 422, "paginas=999": 422, "preco=abc": 422, "preco=50-20": 422, "sub=baby": 422,
			"q=" + strings.Repeat("a", 101): 422, "departamento=nada": 404, "departamento=stencils&sub=nada": 404,
		} {
			pedir(t, rotas, "GET", "/api/produtos?"+consulta, "", status, nil)
		}
	})

	t.Run("detalhe sem dados internos", func(t *testing.T) {
		var detalhe vitrine.ResumoDetalhe
		texto := pedir(t, rotas, "GET", "/api/produtos/flores-do-campo", "", 200, &detalhe)
		if detalhe.Titulo != "Stencil Flores do Campo, 20 x 20 cm" || len(detalhe.Opcoes) != 3 || detalhe.Opcoes[1].Disponivel != 12 || detalhe.Opcoes[2].Disponivel != 0 || len(detalhe.Relacionados) != 4 {
			t.Errorf("%+v", detalhe)
		}
		for _, interno := range []string{"pesoGramas", "larguraMm", "situacao", "publicadoEm", "saldo", "reservas", "exemplo-01"} {
			if strings.Contains(texto, `"`+interno) {
				t.Errorf("a resposta pública traz %s", interno)
			}
		}
	})

	t.Run("mais buscados", func(t *testing.T) {
		for _, texto := range []string{"Coração", "coracao", "flores", "flores", "flores", "palavrão que não existe", "st"} {
			pedir(t, rotas, "POST", "/api/buscas", fmt.Sprintf(`{"texto":%q}`, texto), 204, nil)
		}
		if texto := pedir(t, rotas, "GET", "/api/buscas", "", 200, nil); texto != `["flores","coração"]` {
			t.Error(texto)
		}
		pedir(t, rotas, "POST", "/api/buscas", "isto não é JSON", 400, nil)
		pedir(t, rotas, "POST", "/api/buscas", `{"texto":"`+strings.Repeat("a", 70_000)+`"}`, 400, nil)
	})

	t.Run("sugestões", func(t *testing.T) {
		var sugestoes []vitrine.ResumoProduto
		pedir(t, rotas, "GET", "/api/sugestoes?q=stencil", "", 200, &sugestoes)
		if len(sugestoes) != 4 {
			t.Errorf("%d sugestões", len(sugestoes))
		}
	})

	t.Run("reservar a última peça marca sem estoque e manda para o fim", func(t *testing.T) {
		for _, sku := range skusDe(t, produtos, "stencil-cisnes", "cisnes") {
			erro := estoques.Alterar(contexto, sku, func(item *estoque.Estoque) error {
				return item.Reservar("P1", item.Disponivel(), time.Now().Add(time.Hour))
			})
			if erro != nil {
				t.Fatal(erro)
			}
		}
		lista := listar(t, "departamento=stencils").Produtos
		if ultimo := lista[len(lista)-1]; ultimo.Endereco != "cisnes" || !ultimo.SemEstoque {
			t.Errorf("último: %+v", ultimo)
		}
	})

	t.Run("rascunho e arquivado nunca aparecem", func(t *testing.T) {
		for _, tirar := range []func(*produto.Produto){(*produto.Produto).Despublicar, (*produto.Produto).Arquivar} {
			item, erro := produtos.ObterPorEndereco(contexto, "flores-do-campo")
			if erro != nil {
				t.Fatal(erro)
			}
			tirar(item)
			if erro := produtos.Salvar(contexto, item); erro != nil {
				t.Fatal(erro)
			}
			pedir(t, rotas, "GET", "/api/produtos/flores-do-campo", "", 404, nil)
			for _, endereco := range []string{"/api/produtos", "/api/produtos?q=flores", "/api/sugestoes?q=flores", "/api/produtos/cisnes"} {
				if strings.Contains(pedir(t, rotas, "GET", endereco, "", 200, nil), `"flores-do-campo"`) {
					t.Errorf("apareceu em %s", endereco)
				}
			}
		}
	})
}

func skusDe(t *testing.T, produtos *repo.ProdutoMySQLRepo, enderecos ...string) []string {
	t.Helper()
	for _, endereco := range enderecos {
		if item, erro := produtos.ObterPorEndereco(context.Background(), endereco); erro == nil {
			var skus []string
			for _, variacao := range item.Dados().Variacoes {
				skus = append(skus, variacao.SKU)
			}
			return skus
		}
	}
	t.Fatalf("não achei %v", enderecos)
	return nil
}

func TestVitrineComMuitosProdutos(t *testing.T) {
	const quantos = 1000
	banco, rotas := lojaMySQL(t)
	produtos := repo.NovoProdutoMySQLRepo(banco)
	for numero := range quantos {
		codigo := fmt.Sprintf("P-%04d", numero)
		item, erro := produto.CriarProduto(produto.Dados{ID: codigo, Codigo: codigo, Endereco: strings.ToLower(codigo), Nome: "Produto " + codigo, Departamentos: []string{"x"},
			Fotos:     []produto.Foto{{Arquivo: "a.webp"}},
			Variacoes: []produto.Variacao{{SKU: codigo, Preco: 1000, PesoGramas: 1, LarguraMM: 1, AlturaMM: 1, ComprimentoMM: 1}}})
		if erro == nil {
			erro = item.Publicar(time.Now())
		}
		if erro == nil {
			erro = produtos.Salvar(context.Background(), item)
		}
		if erro != nil {
			t.Fatal(erro)
		}
	}
	for paginas, esperado := range map[int]int{1: 24, 2: 48, 42: quantos} {
		var listagem vitrine.Listagem
		inicio := time.Now()
		pedir(t, rotas, "GET", fmt.Sprintf("/api/produtos?paginas=%d", paginas), "", 200, &listagem)
		if len(listagem.Produtos) != esperado || listagem.Total != quantos || listagem.TemMais != (esperado < quantos) {
			t.Errorf("%d páginas: %d produtos, tem mais: %v", paginas, len(listagem.Produtos), listagem.TemMais)
		}
		if tempo := time.Since(inicio); tempo > 2*time.Second {
			t.Errorf("listar demorou %s", tempo)
		} else {
			t.Logf("%d páginas em %s", paginas, tempo)
		}
	}
	for _, endereco := range []string{"/api/home", "/api/produtos?q=p-0999", "/api/produtos?ordem=menor", "/api/sugestoes?q=produto", "/api/produtos/p-0500", "/sitemap.xml"} {
		inicio := time.Now()
		pedir(t, rotas, "GET", endereco, "", 200, nil)
		if tempo := time.Since(inicio); tempo > time.Second {
			t.Errorf("%s demorou %s", endereco, tempo)
		} else {
			t.Logf("%s em %s", endereco, tempo)
		}
	}
}
