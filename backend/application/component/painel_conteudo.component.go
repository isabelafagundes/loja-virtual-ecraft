package component

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
	"time"

	"ecraft/backend/application/service"
	"ecraft/backend/domain"
	"ecraft/backend/domain/administrador"
	"ecraft/backend/domain/ajuda"
	"ecraft/backend/domain/banner"
	"ecraft/backend/domain/configuracao"
	"ecraft/backend/domain/contato"
	"ecraft/backend/domain/frete"
	"ecraft/backend/domain/home"
	"ecraft/backend/domain/mensagem"
	"ecraft/backend/domain/produto"
	"ecraft/backend/domain/termobuscado"
)

type BannerNoPainel struct {
	domain.ObjetoDeValor `json:"-"`
	banner.Dados
	Situacao banner.Situacao `json:"situacao"`
}

func (component *PainelComponent) ObterBanners(contexto context.Context) ([]BannerNoPainel, error) {
	todos, erro := component.Vitrine.Banners.ObterTodos(contexto)
	lista := []BannerNoPainel{}
	for _, item := range todos {
		lista = append(lista, BannerNoPainel{Dados: item.Dados(), Situacao: item.Situacao(component.Agora())})
	}
	return lista, erro
}

// SalvarBanner cria quando não há ID, sempre no fim do carrossel. A ordem muda em OrdenarBanners.
func (component *PainelComponent) SalvarBanner(contexto context.Context, dados banner.Dados) error {
	todos, erro := component.Vitrine.Banners.ObterTodos(contexto)
	if erro != nil {
		return erro
	}
	fotoAtual := ""
	if dados.ID == "" {
		dados.ID, dados.Ordem = strings.ToLower(rand.Text()), 0
		for _, item := range todos {
			dados.Ordem = max(dados.Ordem, item.Dados().Ordem+1)
		}
	} else {
		posicao := slices.IndexFunc(todos, func(item *banner.Banner) bool { return item.Dados().ID == dados.ID })
		if posicao < 0 {
			return banner.NovoBannerNaoEncontrado()
		}
		fotoAtual, dados.Ordem = todos[posicao].Dados().Foto, todos[posicao].Dados().Ordem
	}
	if dados.Foto != fotoAtual && !component.Fotos.Existe(dados.Foto) {
		return domain.NovoDadoErrado("foto", "Escolha uma foto para o banner.")
	}
	if strings.HasPrefix(dados.Destino, "/") {
		caminho, _, _ := strings.Cut(dados.Destino, "#")
		caminho, _, _ = strings.Cut(caminho, "?")
		_, existe, erro := component.Vitrine.DescreverPagina(contexto, caminho)
		if erro != nil {
			return erro
		}
		if !existe {
			return domain.NovoDadoErrado("destino", "Não achamos esta página na loja. Confira o endereço.")
		}
	}
	return component.Vitrine.Banners.Salvar(contexto, dados)
}

func (component *PainelComponent) ExcluirBanner(contexto context.Context, id string) error {
	return component.Vitrine.Banners.Excluir(contexto, id)
}

type BannersMudaram struct{ domain.FalhaDominio }

// OrdenarBanners precisa receber todos os IDs, na ordem nova.
func (component *PainelComponent) OrdenarBanners(contexto context.Context, ids []string) error {
	todos, erro := component.Vitrine.Banners.ObterTodos(contexto)
	if erro != nil {
		return erro
	}
	for _, item := range todos {
		if len(ids) != len(todos) || !slices.Contains(ids, item.Dados().ID) {
			return BannersMudaram{domain.NovaFalhaDominio(domain.Conflito, "BANNERS_MUDARAM", "Os banners mudaram enquanto você olhava. Carregue a página de novo.")}
		}
	}
	for _, item := range todos {
		dados := item.Dados()
		if nova := slices.Index(ids, dados.ID); nova != dados.Ordem {
			dados.Ordem = nova
			if erro := component.Vitrine.Banners.Salvar(contexto, dados); erro != nil {
				return erro
			}
		}
	}
	return nil
}

type VitrinesNoPainel struct {
	domain.ObjetoDeValor `json:"-"`
	Novidades            []ProdutoEscolhido `json:"novidades"`
	MaisVendidos         []ProdutoEscolhido `json:"maisVendidos"`
	ComoComprar          bool               `json:"comoComprar"`
}

type ProdutoEscolhido struct {
	domain.ObjetoDeValor `json:"-"`
	ID                   string `json:"id"`
	Nome                 string `json:"nome"`
	// NaLoja falso: está escolhido, mas a cliente não vê.
	NaLoja bool `json:"naLoja"`
}

func (component *PainelComponent) ObterVitrines(contexto context.Context) (VitrinesNoPainel, error) {
	escolhas, erro := component.Vitrine.Home.Obter(contexto)
	if erro != nil {
		return VitrinesNoPainel{}, erro
	}
	todos, erro := component.Cadastro.Buscar(contexto, "")
	if erro != nil {
		return VitrinesNoPainel{}, erro
	}
	comNome := func(ids []string) []ProdutoEscolhido {
		escolhidos := []ProdutoEscolhido{}
		for _, id := range ids {
			if posicao := slices.IndexFunc(todos, func(item *produto.Produto) bool { return item.Dados().ID == id }); posicao >= 0 {
				escolhidos = append(escolhidos, ProdutoEscolhido{ID: id, Nome: todos[posicao].Dados().Nome, NaLoja: todos[posicao].NaLoja()})
			}
		}
		return escolhidos
	}
	dados := escolhas.Dados()
	return VitrinesNoPainel{Novidades: comNome(dados.Novidades), MaisVendidos: comNome(dados.MaisVendidos), ComoComprar: dados.ComoComprar}, nil
}

func (component *PainelComponent) SalvarVitrines(contexto context.Context, dados home.Dados) error {
	for _, id := range slices.Concat(dados.Novidades, dados.MaisVendidos) {
		if _, erro := component.Cadastro.ObterPorID(contexto, id); erro != nil {
			return erro
		}
	}
	return component.Vitrine.Home.Salvar(contexto, dados)
}

type RegrasNoPainel struct {
	domain.ObjetoDeValor `json:"-"`
	FreteGratisMinimo    domain.Dinheiro `json:"freteGratisMinimoCentavos"`
	FreteGratisEstados   []string        `json:"freteGratisEstados"`
	FreteGratisServico   string          `json:"freteGratisServico"`
	ParcelamentoMinimo   domain.Dinheiro `json:"parcelamentoMinimoCentavos"`
	ParcelasMaximas      int             `json:"parcelasMaximas"`
	MinutosDoPix         int             `json:"minutosDoPix"`
	DiasDoBoleto         int             `json:"diasDoBoleto"`
	DiasParaPostar       int             `json:"diasParaPostar"`
	EstoqueBaixo         int             `json:"estoqueBaixo"`
	Formas               []string        `json:"formas"`
	// Só para montar a tela. Ao salvar, são ignorados.
	Entregas []EntregaPossivel `json:"entregas"`
	Estados  []string          `json:"estados"`
}

type EntregaPossivel struct {
	domain.ObjetoDeValor `json:"-"`
	ID                   string `json:"id"`
	Nome                 string `json:"nome"`
}

func (component *PainelComponent) ObterRegras(contexto context.Context) (RegrasNoPainel, error) {
	regras, erro := component.Vitrine.Configuracao.Obter(contexto)
	if erro != nil {
		return RegrasNoPainel{}, erro
	}
	servicos, erro := component.Frete.Servicos(contexto)
	if erro != nil {
		return RegrasNoPainel{}, erro
	}
	dados := regras.Dados()
	resumo := RegrasNoPainel{FreteGratisMinimo: dados.FreteGratisMinimo, FreteGratisEstados: append([]string{}, dados.FreteGratisEstados...), FreteGratisServico: dados.FreteGratisServico,
		ParcelamentoMinimo: dados.ParcelamentoMinimo, ParcelasMaximas: dados.ParcelasMaximas, MinutosDoPix: int(dados.ReservaPix / time.Minute),
		DiasDoBoleto: int(dados.ReservaBoleto / (24 * time.Hour)), DiasParaPostar: dados.DiasParaPostar, EstoqueBaixo: dados.EstoqueBaixo, Formas: dados.Formas,
		Entregas: []EntregaPossivel{}, Estados: configuracao.Estados}
	for _, servico := range servicos {
		resumo.Entregas = append(resumo.Entregas, EntregaPossivel{ID: servico.ID, Nome: servico.Nome})
	}
	return resumo, nil
}

func (component *PainelComponent) SalvarRegras(contexto context.Context, novas RegrasNoPainel) error {
	if novas.FreteGratisServico != "" {
		servicos, erro := component.Frete.Servicos(contexto)
		if erro != nil {
			return erro
		}
		if !slices.ContainsFunc(servicos, func(servico frete.Servico) bool { return servico.ID == novas.FreteGratisServico }) {
			return domain.NovoDadoErrado("freteGratisServico", "Esta entrega não existe mais. Escolha outra.")
		}
	}
	return component.Vitrine.Configuracao.Salvar(contexto, configuracao.Dados{FreteGratisMinimo: novas.FreteGratisMinimo, FreteGratisEstados: novas.FreteGratisEstados,
		FreteGratisServico: novas.FreteGratisServico, ParcelamentoMinimo: novas.ParcelamentoMinimo, ParcelasMaximas: novas.ParcelasMaximas,
		// O limite evita que um número enorme dê a volta e pareça pequeno.
		ReservaPix: time.Duration(min(max(novas.MinutosDoPix, 0), 100_000)) * time.Minute, ReservaBoleto: time.Duration(min(max(novas.DiasDoBoleto, 0), 1000)) * 24 * time.Hour,
		DiasParaPostar: novas.DiasParaPostar, EstoqueBaixo: novas.EstoqueBaixo, Formas: novas.Formas})
}

func (component *PainelComponent) ObterContato(contexto context.Context) (contato.Dados, error) {
	atual, erro := component.Vitrine.Contato.Obter(contexto)
	if erro != nil {
		return contato.Dados{}, erro
	}
	dados := atual.Dados()
	dados.WhatsApp, dados.CNPJ = atual.WhatsAppFormatado(), atual.CNPJFormatado()
	return dados, nil
}

func (component *PainelComponent) SalvarContato(contexto context.Context, dados contato.Dados) error {
	return component.Vitrine.Contato.Salvar(contexto, dados)
}

type TextosNoPainel struct {
	domain.ObjetoDeValor `json:"-"`
	Partes               []ajuda.Parte `json:"partes"`
	// Valores é o que pode ficar entre chaves, com o que aparece hoje.
	Valores []ajuda.Valor `json:"valores"`
}

func (component *PainelComponent) ObterTextos(contexto context.Context) (TextosNoPainel, error) {
	partes, erro := component.Vitrine.Textos.ObterPartes(contexto)
	if erro != nil {
		return TextosNoPainel{}, erro
	}
	valores, erro := component.Vitrine.valoresDosTextos(contexto)
	return TextosNoPainel{Partes: partes, Valores: valores}, erro
}

func (component *PainelComponent) SalvarTexto(contexto context.Context, quem *administrador.Administrador, id, corpo string) error {
	return component.Vitrine.Textos.Salvar(contexto, id, corpo, quem.Dados().Nome, component.Agora())
}

func (component *PainelComponent) ObterTermos(contexto context.Context) ([]termobuscado.Dados, error) {
	todos, erro := component.Vitrine.Termos.ObterTodos(contexto)
	lista := []termobuscado.Dados{}
	for _, item := range todos {
		lista = append(lista, item.Dados())
	}
	return lista, erro
}

func (component *PainelComponent) OcultarTermo(contexto context.Context, texto string, oculto bool) error {
	return component.Vitrine.Termos.Ocultar(contexto, texto, oculto)
}

type ServicosNoPainel struct {
	domain.ObjetoDeValor `json:"-"`
	Servicos             []SituacaoDoServico   `json:"servicos"`
	Notificacoes         []service.Notificacao `json:"notificacoes"`
}

type SituacaoDoServico struct {
	domain.ObjetoDeValor `json:"-"`
	ID                   string `json:"id"`
	Nome                 string `json:"nome"`
	Simulado             bool   `json:"simulado"`
	Funcionando          bool   `json:"funcionando"`
	Detalhe              string `json:"detalhe"`
}

const (
	esperaDoServico      = 8 * time.Second
	notificacoesNoPainel = 50
	cepParaConferir      = "01001000"
	pedidoQueNaoExiste   = "conferencia-do-painel"
)

// ConferirServicos chama cada serviço de fora, todos ao mesmo tempo, e diz qual não respondeu.
func (component *PainelComponent) ConferirServicos(contexto context.Context) (ServicosNoPainel, error) {
	notificacoes, erro := component.Pagamento.Notificacoes.ObterUltimas(contexto, notificacoesNoPainel)
	if erro != nil {
		return ServicosNoPainel{}, erro
	}
	cep, erro := frete.CriarCEP(cepParaConferir)
	if erro != nil {
		return ServicosNoPainel{}, erro
	}
	conferencias := []struct {
		id, nome, falha string
		conferir        func(context.Context) error
	}{
		{"pagamento", "Pagamento (Mercado Pago)", "Não respondeu. Enquanto isso, ninguém consegue pagar.", func(contexto context.Context) error {
			_, erro := component.Pagamento.Provedor.BuscarDoPedido(contexto, pedidoQueNaoExiste)
			return erro
		}},
		{"frete", "Frete e etiquetas (Melhor Envio)", "Não respondeu. Enquanto isso, ninguém consegue fechar um pedido.", func(contexto context.Context) error {
			_, erro := component.Frete.Cotar(contexto, cep, frete.Pacote{PesoGramas: 100, LarguraMM: 200, AlturaMM: 20, ComprimentoMM: 200})
			return erro
		}},
		{"email", "E-mails para as clientes", "", func(contexto context.Context) error {
			atrasados, erro := component.FilaDeEmail.ContarAtrasados(contexto, component.Agora())
			if erro == nil && atrasados > 0 {
				return emailsAtrasados(atrasados)
			}
			return erro
		}},
		{"cep", "Endereço pelo CEP (ViaCEP)", "Não respondeu. A cliente ainda consegue comprar, escrevendo o endereço.", func(contexto context.Context) error {
			_, erro := component.Cep.Buscar(contexto, cep)
			return erro
		}},
	}
	resposta := ServicosNoPainel{Servicos: make([]SituacaoDoServico, len(conferencias)), Notificacoes: notificacoes}
	var espera sync.WaitGroup
	for posicao, conferencia := range conferencias {
		espera.Go(func() {
			limitado, cancelar := context.WithTimeout(contexto, esperaDoServico)
			defer cancelar()
			situacao := SituacaoDoServico{ID: conferencia.id, Nome: conferencia.nome, Simulado: slices.Contains(component.Simulados, conferencia.id), Funcionando: true}
			if erro := conferencia.conferir(limitado); erro != nil {
				situacao.Funcionando, situacao.Detalhe = false, conferencia.falha
				var atrasados emailsAtrasados
				if errors.As(erro, &atrasados) {
					situacao.Detalhe = atrasados.Error()
				}
			}
			resposta.Servicos[posicao] = situacao
		})
	}
	espera.Wait()
	return resposta, nil
}

type emailsAtrasados int

func (quantos emailsAtrasados) Error() string {
	if quantos == 1 {
		return "1 e-mail não saiu. A loja tenta de novo sozinha."
	}
	return fmt.Sprintf("%d e-mails não saíram. A loja tenta de novo sozinha.", int(quantos))
}

func (component *PainelComponent) ObterMensagens(contexto context.Context) ([]mensagem.Dados, error) {
	todas, erro := component.Mensagens.ObterUltimas(contexto, mensagensNaTela)
	lista := []mensagem.Dados{}
	for _, item := range todas {
		lista = append(lista, item.Dados())
	}
	return lista, erro
}

func (component *PainelComponent) MarcarMensagem(contexto context.Context, quem *administrador.Administrador, id int64, respondida bool) error {
	return component.Mensagens.Marcar(contexto, id, respondida, quem.Dados().Nome, component.Agora())
}

func (component *PainelComponent) ExcluirMensagem(contexto context.Context, id int64) error {
	return component.Mensagens.Excluir(contexto, id)
}
