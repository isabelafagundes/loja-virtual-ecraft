package http

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"

	"ecraft/backend/application/component"
	"ecraft/backend/application/service"
	"ecraft/backend/domain/carrinho"
	"ecraft/backend/domain/frete"
	"ecraft/backend/domain/produto"
	"ecraft/backend/infrastructure/repo"
	mock "ecraft/backend/infrastructure/service"
)

func carrinhoDeTeste(vitrine *component.VitrineComponent, frete service.FreteService) *component.CarrinhoComponent {
	return &component.CarrinhoComponent{Produtos: vitrine.Produtos, Estoques: vitrine.Estoques, Configuracao: vitrine.Configuracao, Frete: frete}
}

func calcular(t *testing.T, rotas *http.ServeMux, corpo string) carrinho.ResumoCarrinho {
	t.Helper()
	var resumo carrinho.ResumoCarrinho
	pedir(t, rotas, "POST", "/api/carrinho", corpo, http.StatusOK, &resumo)
	return resumo
}

func TestCarrinhoNaAPI(t *testing.T) {
	contexto := context.Background()
	banco, rotas := lojaMySQL(t)
	produtos, estoques := repo.NovoProdutoMySQLRepo(banco), repo.NovoEstoqueMySQLRepo(banco)
	if erro := repo.CarregarExemplo(contexto, time.Now(), repo.NovoDepartamentoMySQLRepo(banco), produtos, estoques); erro != nil {
		t.Fatal(erro)
	}
	opcoes := func(endereco string) []produto.Variacao {
		item, erro := produtos.ObterPorEndereco(contexto, endereco)
		if erro != nil {
			t.Fatal(erro)
		}
		return item.Dados().Variacoes
	}
	flores, orquideas, cisnes := opcoes("flores-do-campo"), opcoes("orquideas"), opcoes("cisnes")
	item := func(sku, quantidade string) string { return `{"sku":"` + sku + `","quantidade":` + quantidade + `}` }

	t.Run("vazio", func(t *testing.T) {
		texto := pedir(t, rotas, "POST", "/api/carrinho", `{"itens":[],"cep":"01001000"}`, http.StatusOK, nil)
		if !strings.Contains(texto, `"itens":[]`) || !strings.Contains(texto, `"opcoes":[]`) || strings.Contains(texto, "null") {
			t.Error(texto)
		}
	})

	t.Run("quantidade acima do estoque, esgotado e SKU que não existe", func(t *testing.T) {
		resumo := calcular(t, rotas, `{"itens":[`+item(strings.ToLower(cisnes[0].SKU), "9")+`,`+item(flores[2].SKU, "1")+`,`+item("NAO-EXISTE", "1")+`]}`)
		if resumo.Itens[0].Situacao != carrinho.Reduzido || resumo.Itens[0].Quantidade != 3 || resumo.Produtos != 47_70 || resumo.Itens[0].Foto.Arquivo == "" {
			t.Errorf("%+v", resumo.Itens[0])
		}
		if resumo.Itens[1].Situacao != carrinho.Esgotado || resumo.Itens[2].Situacao != carrinho.ForaDaLoja || resumo.Quantidade != 3 {
			t.Errorf("%+v", resumo)
		}
	})

	t.Run("frete por região, com a postagem no prazo", func(t *testing.T) {
		resumo := calcular(t, rotas, `{"itens":[`+item(flores[1].SKU, "1")+`],"cep":"01001-000"}`)
		barata, rapida := resumo.Entrega.Opcoes[0], resumo.Entrega.Opcoes[1]
		if barata.Valor != 14_90 || barata.DiasMinimos != 5 || barata.DiasMaximos != 7 || rapida.Valor != 22_90 || resumo.Entrega.Escolhida != barata.ID {
			t.Errorf("%+v", resumo.Entrega)
		}
		if resumo.Total != 24_90+14_90 || resumo.FreteGratis.Falta != 75_10 {
			t.Errorf("%+v", resumo)
		}
	})

	t.Run("frete grátis só na mais barata, SEDEX inteiro", func(t *testing.T) {
		itens := `"itens":[` + item(orquideas[1].SKU, "4") + `],"cep":"69900000"`
		if gratis := calcular(t, rotas, `{`+itens+`}`); gratis.Entrega.Opcoes[0].Valor != 0 || gratis.Total != 131_60 || gratis.Parcelamento.Vezes != 3 {
			t.Errorf("%+v", gratis)
		}
		if sedex := calcular(t, rotas, `{`+itens+`,"servico":"rapida"}`); sedex.Entrega.Escolhida != "rapida" || sedex.Total != 131_60+44_90 {
			t.Errorf("%+v", sedex)
		}
	})

	t.Run("CEP errado avisa sem esconder os produtos", func(t *testing.T) {
		resumo := calcular(t, rotas, `{"itens":[`+item(flores[1].SKU, "2")+`],"cep":"123"}`)
		if resumo.Entrega.Aviso != "Confira o CEP: ele tem 8 números." || len(resumo.Entrega.Opcoes) != 0 || resumo.Total != 49_80 {
			t.Errorf("%+v", resumo)
		}
	})

	t.Run("preço alterado e produto arquivado valem na hora", func(t *testing.T) {
		mudar := func(endereco string, mudanca func(*produto.Dados)) {
			item, erro := produtos.ObterPorEndereco(contexto, endereco)
			if erro != nil {
				t.Fatal(erro)
			}
			dados := item.Dados()
			mudanca(&dados)
			if erro := produtos.Salvar(contexto, produto.CarregarProduto(dados)); erro != nil {
				t.Fatal(erro)
			}
		}
		mudar("flores-do-campo", func(dados *produto.Dados) { dados.Variacoes[1].Preco = 30_00 })
		mudar("orquideas", func(dados *produto.Dados) { dados.Situacao = produto.Arquivado })
		resumo := calcular(t, rotas, `{"itens":[`+item(flores[1].SKU, "2")+`,`+item(orquideas[1].SKU, "1")+`]}`)
		if resumo.Produtos != 60_00 || resumo.Itens[1].Situacao != carrinho.ForaDaLoja || resumo.Itens[1].Nome == "" || resumo.Itens[1].Quantidade != 0 {
			t.Errorf("%+v", resumo)
		}
	})

	t.Run("pedidos errados", func(t *testing.T) {
		pedir(t, rotas, "POST", "/api/carrinho", `{`, http.StatusBadRequest, nil)
		pedir(t, rotas, "POST", "/api/carrinho", `{"itens":[`+item("A", "0")+`]}`, http.StatusUnprocessableEntity, nil)
		pedir(t, rotas, "GET", "/api/carrinho", "", http.StatusMethodNotAllowed, nil)
	})
}

type freteQuebrado struct{ erro error }

func (quebrado freteQuebrado) Servicos(context.Context) ([]frete.Servico, error) {
	return nil, quebrado.erro
}

func (quebrado freteQuebrado) Cotar(context.Context, frete.CEP, frete.Pacote) ([]frete.Servico, error) {
	return nil, quebrado.erro
}

func TestFreteForaDoAr(t *testing.T) {
	banco, _ := lojaMySQL(t)
	if erro := repo.CarregarExemplo(context.Background(), time.Now(), repo.NovoDepartamentoMySQLRepo(banco), repo.NovoProdutoMySQLRepo(banco), repo.NovoEstoqueMySQLRepo(banco)); erro != nil {
		t.Fatal(erro)
	}
	item, erro := repo.NovoProdutoMySQLRepo(banco).ObterPorEndereco(context.Background(), "cisnes")
	if erro != nil {
		t.Fatal(erro)
	}
	corpo := `{"itens":[{"sku":"` + item.Dados().Variacoes[0].SKU + `","quantidade":1}],"cep":"01001000"}`
	rotas := func(frete service.FreteService) *http.ServeMux {
		opcoes := opcoesDeTeste(siteDeTeste)
		opcoes.Carrinho = carrinhoDeTeste(&component.VitrineComponent{}, frete)
		opcoes.Carrinho.Produtos, opcoes.Carrinho.Estoques, opcoes.Carrinho.Configuracao = useCasesMySQL(banco)
		return novasRotas(opcoes)
	}

	resumo := calcular(t, rotas(&mock.FreteMockService{ForaDoAr: true}), corpo)
	if !strings.Contains(resumo.Entrega.Aviso, "Tente de novo") || resumo.Total != 15_90 {
		t.Errorf("os produtos precisam continuar na tela: %+v", resumo)
	}
	if resumo = calcular(t, rotas(freteQuebrado{}), corpo); !strings.Contains(resumo.Entrega.Aviso, "Nenhuma entrega") {
		t.Errorf("sem serviço para o CEP: %+v", resumo.Entrega)
	}
	if texto := pedir(t, rotas(freteQuebrado{errors.New("chave secreta")}), "POST", "/api/carrinho", corpo, http.StatusInternalServerError, nil); strings.Contains(texto, "secreta") {
		t.Error(texto)
	}
}
