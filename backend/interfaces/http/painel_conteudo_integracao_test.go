package http

import (
	"bytes"
	"context"
	"image"
	"image/png"
	"strings"
	"testing"
	"time"

	"ecraft/backend/application/component"
	"ecraft/backend/application/service"
	"ecraft/backend/domain/banner"
	"ecraft/backend/domain/carrinho"
	"ecraft/backend/domain/contato"
	"ecraft/backend/domain/pedido"
	"ecraft/backend/domain/produto"
	"ecraft/backend/domain/termobuscado"
	"ecraft/backend/domain/vitrine"
)

func campoErrado(t *testing.T, corpo, campo string) {
	t.Helper()
	if !strings.Contains(corpo, `"campo":"`+campo+`"`) {
		t.Errorf("esperava o erro em %s: %s", campo, corpo)
	}
}

func TestMudarAsRegrasValeNaLojaENaoNosPedidosAntigos(t *testing.T) {
	c := abrirCaixa(t)
	ana := abrirPainel(t, c)
	antigo := c.comprar()
	var antes, depois pedido.ResumoPedido
	pedir(t, c.rotas, "GET", "/api/pedidos/"+antigo, "", 200, &antes)

	var regras component.RegrasNoPainel
	ana.pedir("GET", "/api/painel/regras", nil, 200, &regras)
	if regras.FreteGratisMinimo != 100_00 || regras.MinutosDoPix != 30 || regras.DiasDoBoleto != 3 || len(regras.Entregas) != 2 || len(regras.Estados) != 27 || len(regras.Formas) != 4 {
		t.Fatalf("%+v", regras)
	}
	regras.FreteGratisMinimo, regras.FreteGratisServico, regras.FreteGratisEstados = 15_00, "rapida", []string{"SP"}
	regras.ParcelamentoMinimo, regras.ParcelasMaximas, regras.DiasParaPostar, regras.MinutosDoPix, regras.Formas = 10_00, 6, 5, 60, []string{"pix", "cartao"}
	ana.pedir("PUT", "/api/painel/regras", regras, 204, nil)

	var vantagens vitrine.Vantagens
	pedir(t, c.rotas, "GET", "/api/vantagens", "", 200, &vantagens)
	if vantagens.FreteGratisMinimo != 15_00 || vantagens.FreteGratisNoBrasil || vantagens.ParcelasMaximas != 6 || len(vantagens.Formas) != 2 {
		t.Errorf("%+v", vantagens)
	}
	var resumo carrinho.ResumoCarrinho
	pedir(t, c.rotas, "POST", "/api/carrinho", emJSON(t, map[string]any{"itens": []map[string]any{{"sku": c.sku, "quantidade": 1}}, "cep": "01001000"}), 200, &resumo)
	if opcoes := resumo.Entrega.Opcoes; opcoes[0].ID != "rapida" || opcoes[0].Valor != 0 || opcoes[1].Valor != 14_90 || opcoes[0].DiasMinimos != 6 || resumo.Parcelamento.Vezes != 6 {
		t.Errorf("%+v", resumo)
	}

	// O pedido antigo segue com o frete, as parcelas e os prazos da compra. As formas são as de agora.
	pedir(t, c.rotas, "GET", "/api/pedidos/"+antigo, "", 200, &depois)
	if len(depois.Formas) != 2 {
		t.Error(depois.Formas)
	}
	depois.Formas = antes.Formas
	if emJSON(t, antes) != emJSON(t, depois) {
		t.Errorf("mudou:\n%+v\n%+v", antes, depois)
	}
	c.abrirPagamento(antigo)
	if corpo := pedir(t, c.rotas, "POST", "/api/simulacao/"+antigo+"/pagar", `{"forma":"boleto"}`, 422, nil); !strings.Contains(corpo, "FORMA_DESLIGADA") {
		t.Error(corpo)
	}
	c.pagar(antigo, pedido.Cartao, false)
	if novo := c.lerNoPainel(t, ana, antigo); novo.Total != antes.Total {
		t.Error(novo.Total)
	}

	for campo, mudar := range map[string]func(*component.RegrasNoPainel){
		"freteGratisMinimo":  func(r *component.RegrasNoPainel) { r.FreteGratisMinimo = -1 },
		"parcelasMaximas":    func(r *component.RegrasNoPainel) { r.ParcelasMaximas = 0 },
		"reservaPix":         func(r *component.RegrasNoPainel) { r.MinutosDoPix = 1 << 60 },
		"reservaBoleto":      func(r *component.RegrasNoPainel) { r.DiasDoBoleto = 0 },
		"formas":             func(r *component.RegrasNoPainel) { r.Formas = nil },
		"freteGratisServico": func(r *component.RegrasNoPainel) { r.FreteGratisServico = "drone" },
	} {
		errada := regras
		mudar(&errada)
		campoErrado(t, ana.pedir("PUT", "/api/painel/regras", errada, 422, nil), campo)
	}
}

func (c *caixa) lerNoPainel(t *testing.T, ana *navegador, codigo string) pedido.ResumoPedido {
	t.Helper()
	var resumo pedido.ResumoPedido
	ana.pedir("GET", "/api/pedidos/"+codigo, nil, 200, &resumo)
	return resumo
}

func TestBannersPeloPainel(t *testing.T) {
	c, ana := abrirCadastro(t)
	var saida bytes.Buffer
	if erro := png.Encode(&saida, image.NewGray(image.Rect(0, 0, 900, 400))); erro != nil {
		t.Fatal(erro)
	}
	var foto produto.Foto
	ana.enviarFoto(saida.Bytes(), 200, &foto)
	novo := func(titulo string) banner.Dados {
		return banner.Dados{Titulo: titulo, TextoBotao: "Ver", Destino: "/departamento/stencils?ordem=menor-preco", Foto: foto.Arquivo, DescricaoFoto: "Flores", FocoX: 40, Ativo: true}
	}
	naHome := func() string {
		var home vitrine.ResumoHome
		pedir(t, c.rotas, "GET", "/api/home", "", 200, &home)
		titulos := []string{}
		for _, item := range home.Banners {
			titulos = append(titulos, item.Titulo)
		}
		return strings.Join(titulos, ",")
	}
	depois := novo("Depois")
	depois.Inicio = time.Now().Add(time.Hour)
	for _, dados := range []banner.Dados{novo("Um"), novo("<script>alert(1)</script>"), depois} {
		ana.pedir("POST", "/api/painel/banners", dados, 204, nil)
	}
	if naHome() != "Um,<script>alert(1)</script>" {
		t.Error(naHome())
	}
	var lista []component.BannerNoPainel
	corpo := ana.pedir("GET", "/api/painel/banners", nil, 200, &lista)
	if len(lista) != 3 || lista[2].Situacao != banner.Programado || strings.Contains(corpo, "0001-01-01") {
		t.Fatal(corpo)
	}
	ana.pedir("PUT", "/api/painel/ordem-dos-banners", map[string]any{"ids": []string{lista[2].ID, lista[1].ID, lista[0].ID}}, 204, nil)
	ana.pedir("PUT", "/api/painel/ordem-dos-banners", map[string]any{"ids": []string{lista[2].ID}}, 409, nil)
	if naHome() != "<script>alert(1)</script>,Um" {
		t.Error(naHome())
	}
	mudado := lista[0].Dados
	mudado.Titulo = "Novo"
	ana.pedir("PUT", "/api/painel/banners/"+mudado.ID, mudado, 204, nil)
	ana.pedir("DELETE", "/api/painel/banners/"+lista[1].ID, nil, 204, nil)
	ana.pedir("DELETE", "/api/painel/banners/"+lista[1].ID, nil, 404, nil)
	ana.pedir("PUT", "/api/painel/banners/nada", mudado, 404, nil)
	if naHome() != "Novo" {
		t.Error(naHome())
	}
	for campo, mudar := range map[string]func(*banner.Dados){
		"foto":    func(d *banner.Dados) { d.Foto = "../../segredo" },
		"destino": func(d *banner.Dados) { d.Destino = "/produto/nao-existe" },
		"titulo":  func(d *banner.Dados) { d.Titulo = "" },
		"fim":     func(d *banner.Dados) { d.Inicio, d.Fim = time.Now(), time.Now().Add(-time.Hour) },
	} {
		errado := novo("x")
		mudar(&errado)
		campoErrado(t, ana.pedir("POST", "/api/painel/banners", errado, 422, nil), campo)
	}
	errado := novo("x")
	errado.Destino = "https://outro.com"
	campoErrado(t, ana.pedir("POST", "/api/painel/banners", errado, 422, nil), "destino")
}

func TestVitrinesTermosContatoETextosPeloPainel(t *testing.T) {
	c := abrirCaixa(t)
	ana := abrirPainel(t, c)

	var lista []component.ProdutoNaLista
	ana.pedir("GET", "/api/painel/produtos?q=cisnes", nil, 200, &lista)
	ana.pedir("PUT", "/api/painel/vitrines", map[string]any{"maisVendidos": []string{lista[0].ID}, "comoComprar": false}, 204, nil)
	ana.pedir("PUT", "/api/painel/vitrines", map[string]any{"maisVendidos": []string{"nada"}}, 404, nil)
	var vitrines component.VitrinesNoPainel
	ana.pedir("GET", "/api/painel/vitrines", nil, 200, &vitrines)
	if len(vitrines.MaisVendidos) != 1 || vitrines.MaisVendidos[0].Nome != lista[0].Nome || !vitrines.MaisVendidos[0].NaLoja || vitrines.ComoComprar {
		t.Errorf("%+v", vitrines)
	}
	var home vitrine.ResumoHome
	pedir(t, c.rotas, "GET", "/api/home", "", 200, &home)
	if len(home.MaisVendidos) != 1 || home.MaisVendidos[0].Endereco != "cisnes" || home.ComoComprar {
		t.Errorf("%+v", home.MaisVendidos)
	}

	for range 2 {
		pedir(t, c.rotas, "POST", "/api/buscas", `{"texto":"cisnes"}`, 204, nil)
	}
	ana.pedir("PUT", "/api/painel/termos", map[string]any{"texto": "cisnes", "oculto": true}, 204, nil)
	ana.pedir("PUT", "/api/painel/termos", map[string]any{"texto": "outro", "oculto": true}, 404, nil)
	if buscas := pedir(t, c.rotas, "GET", "/api/buscas", "", 200, nil); buscas != "[]" {
		t.Error(buscas)
	}
	var termos []termobuscado.Dados
	ana.pedir("GET", "/api/painel/termos", nil, 200, &termos)
	if len(termos) != 1 || !termos[0].Oculto || termos[0].Vezes != 2 {
		t.Errorf("%+v", termos)
	}

	var publico vitrine.ResumoContato
	pedir(t, c.rotas, "GET", "/api/contato", "", 200, &publico)
	if publico != (vitrine.ResumoContato{}) {
		t.Errorf("sem dados, nada é inventado: %+v", publico)
	}
	ana.pedir("PUT", "/api/painel/contato", contato.Dados{WhatsApp: "(11) 90000-0000", CNPJ: "11.222.333/0001-81", Email: "loja@exemplo.com"}, 204, nil)
	campoErrado(t, ana.pedir("PUT", "/api/painel/contato", contato.Dados{CNPJ: "11"}, 422, nil), "cnpj")
	pedir(t, c.rotas, "GET", "/api/contato", "", 200, &publico)
	if publico.WhatsApp != "11900000000" || publico.CNPJ != "11.222.333/0001-81" {
		t.Errorf("%+v", publico)
	}

	// O texto volta igual, sem virar código: quem mostra é o React, sempre como texto.
	ana.pedir("PUT", "/api/painel/textos/trocas", map[string]string{"corpo": "<img src=x onerror=alert(1)> escreva para {email}"}, 204, nil)
	campoErrado(t, ana.pedir("PUT", "/api/painel/textos/trocas", map[string]string{"corpo": "{senha}"}, 422, nil), "corpo")
	ana.pedir("PUT", "/api/painel/textos/outro", map[string]string{"corpo": "x"}, 404, nil)
	var partes []vitrine.ParteDaAjuda
	corpo := pedir(t, c.rotas, "GET", "/api/ajuda", "", 200, &partes)
	if strings.Contains(corpo, "<img") || strings.Contains(corpo, "Ana") {
		t.Error("o JSON precisa escapar < e não dizer quem escreveu:", corpo)
	}
	for _, parte := range partes {
		if parte.ID == "trocas" && (parte.Corpo != "<img src=x onerror=alert(1)> escreva para loja@exemplo.com" || parte.Provisorio) {
			t.Errorf("%+v", parte)
		}
		if parte.ID == "privacidade" && !parte.Provisorio {
			t.Error("ainda não foi revisada")
		}
	}
	var textos component.TextosNoPainel
	ana.pedir("GET", "/api/painel/textos", nil, 200, &textos)
	if len(textos.Partes) != len(partes) || textos.Partes[4].Responsavel != "Ana" || !strings.Contains(textos.Partes[4].Corpo, "{email}") || len(textos.Valores) < 10 {
		t.Errorf("%+v", textos)
	}
}

func TestServicosENotificacoes(t *testing.T) {
	c := abrirCaixa(t)
	c.opcoes.Painel.Pagamento = c.opcoes.Pagamento
	ana := abrirPainel(t, c)
	codigo := c.comprar()
	corpo, assinatura, erro := c.provedor.Pagar(context.Background(), codigo, pedido.Cartao, false)
	if erro != nil {
		t.Fatal(erro)
	}
	c.avisar(corpo, assinatura, 204)
	c.avisar(corpo, assinatura, 204)
	for range 3 {
		c.avisar(corpo, "falsa", 403)
	}
	var tela component.ServicosNoPainel
	ana.pedir("GET", "/api/painel/servicos", nil, 200, &tela)
	if len(tela.Notificacoes) != 2 {
		t.Fatalf("%+v", tela.Notificacoes)
	}
	for _, linha := range tela.Notificacoes {
		switch linha.Resultado {
		case service.AvisoTratado:
			if linha.Pedido == 0 || linha.Vezes != 2 || linha.Pagamento == "" {
				t.Errorf("%+v", linha)
			}
		case service.AvisoRecusado:
			if linha.Vezes != 3 {
				t.Errorf("os falsos dividem uma linha: %+v", linha)
			}
		default:
			t.Errorf("%+v", linha)
		}
	}
	for _, servico := range tela.Servicos {
		if !servico.Simulado || !servico.Funcionando || servico.Detalhe != "" {
			t.Errorf("%+v", servico)
		}
	}
	c.provedor.ForaDoAr = true
	if _, erro := c.banco.Exec("UPDATE email SET tentativas = 3"); erro != nil {
		t.Fatal(erro)
	}
	ana.pedir("GET", "/api/painel/servicos", nil, 200, &tela)
	if tela.Servicos[0].Funcionando || tela.Servicos[2].Funcionando || !strings.Contains(tela.Servicos[2].Detalhe, "e-mail") || !tela.Servicos[1].Funcionando {
		t.Errorf("%+v", tela.Servicos)
	}
	// Um provedor fora do ar não atrapalha a limpeza.
	c.provedor.ForaDoAr = false
	c.agora = c.agora.Add(91 * 24 * time.Hour)
	if erro := c.opcoes.Pagamento.Limpar(context.Background()); erro != nil {
		t.Fatal(erro)
	}
	ana.pedir("GET", "/api/painel/servicos", nil, 200, &tela)
	if len(tela.Notificacoes) != 0 {
		t.Errorf("depois de 90 dias são apagadas: %+v", tela.Notificacoes)
	}
}
