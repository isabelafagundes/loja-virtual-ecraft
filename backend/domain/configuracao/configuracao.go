// Package configuracao guarda as regras comerciais que a família ajusta no painel.
package configuracao

import (
	"slices"
	"time"

	"ecraft/backend/domain"
)

// NomesDasFormas são as formas de pagamento que a loja conhece.
var NomesDasFormas = map[string]string{"pix": "Pix", "cartao": "cartão de crédito", "boleto": "boleto", "saldo": "saldo do Mercado Pago"}

// ordemDasFormas é a ordem em que elas aparecem.
var ordemDasFormas = []string{"pix", "cartao", "boleto", "saldo"}

type Dados struct {
	FreteGratisMinimo domain.Dinheiro `json:"freteGratisMinimoCentavos"`
	// FreteGratisEstados vazio vale para o Brasil todo.
	FreteGratisEstados []string `json:"freteGratisEstados"`
	// FreteGratisServico vazio vale para a entrega mais barata.
	FreteGratisServico string          `json:"freteGratisServico"`
	ParcelamentoMinimo domain.Dinheiro `json:"parcelamentoMinimoCentavos"`
	ParcelasMaximas    int             `json:"parcelasMaximas"`
	ReservaPix         time.Duration   `json:"reservaPix"`
	ReservaBoleto      time.Duration   `json:"reservaBoleto"`
	DiasParaPostar     int             `json:"diasParaPostar"`
	EstoqueBaixo       int             `json:"estoqueBaixo"`
	// Formas de pagamento ligadas. Pelo menos uma.
	Formas []string `json:"formas"`
}

type Configuracao struct {
	domain.Agregado
	dados Dados
}

// Padrao traz os valores da especificação funcional.
func Padrao() *Configuracao {
	return CarregarConfiguracao(Dados{
		FreteGratisMinimo: 100_00, ParcelamentoMinimo: 100_00, ParcelasMaximas: 3,
		ReservaPix: 30 * time.Minute, ReservaBoleto: 3 * 24 * time.Hour, DiasParaPostar: 2, EstoqueBaixo: 5, Formas: ordemDasFormas,
	})
}

func CriarConfiguracao(dados Dados) (*Configuracao, error) {
	for _, regra := range []struct {
		quebrada bool
		campo    string
		mensagem string
	}{
		{foraDoValor(dados.FreteGratisMinimo), "freteGratisMinimo", "O valor vai de zero a R$ 10.000,00."},
		{foraDoValor(dados.ParcelamentoMinimo), "parcelamentoMinimo", "O valor vai de zero a R$ 10.000,00."},
		{dados.ParcelasMaximas < 1 || dados.ParcelasMaximas > 12, "parcelasMaximas", "O número de parcelas vai de 1 a 12."},
		{dados.ReservaPix < 5*time.Minute || dados.ReservaPix > 24*time.Hour, "reservaPix", "O prazo do Pix vai de 5 minutos a 24 horas."},
		{dados.ReservaBoleto < 24*time.Hour || dados.ReservaBoleto > 15*24*time.Hour, "reservaBoleto", "O prazo do boleto vai de 1 a 15 dias."},
		{dados.DiasParaPostar < 0 || dados.DiasParaPostar > 30, "diasParaPostar", "O prazo de postagem vai de 0 a 30 dias úteis."},
		{dados.EstoqueBaixo < 0 || dados.EstoqueBaixo > 1000, "estoqueBaixo", "O aviso de estoque baixo vai de 0 a 1.000 peças."},
		{slices.ContainsFunc(dados.FreteGratisEstados, func(estado string) bool { return !slices.Contains(Estados, estado) }), "freteGratisEstados", "Há um estado que não existe na lista do frete grátis."},
		{len(dados.FreteGratisServico) > 40, "freteGratisServico", "Escolha a entrega do frete grátis."},
		{len(dados.Formas) == 0, "formas", "Deixe pelo menos uma forma de pagamento ligada."},
		{slices.ContainsFunc(dados.Formas, func(forma string) bool { return NomesDasFormas[forma] == "" }), "formas", "Há uma forma de pagamento que a loja não conhece."},
	} {
		if regra.quebrada {
			return nil, domain.NovoDadoErrado(regra.campo, regra.mensagem)
		}
	}
	// Sem repetidos e sempre na mesma ordem.
	dados.FreteGratisEstados = manter(Estados, dados.FreteGratisEstados)
	dados.Formas = manter(ordemDasFormas, dados.Formas)
	return CarregarConfiguracao(dados), nil
}

func foraDoValor(valor domain.Dinheiro) bool { return valor < 0 || valor > 10_000_00 }

func manter(todos, escolhidos []string) []string {
	var ficam []string
	for _, item := range todos {
		if slices.Contains(escolhidos, item) {
			ficam = append(ficam, item)
		}
	}
	return ficam
}

func CarregarConfiguracao(dados Dados) *Configuracao {
	dados.FreteGratisEstados, dados.Formas = slices.Clone(dados.FreteGratisEstados), slices.Clone(dados.Formas)
	return &Configuracao{dados: dados}
}

func (configuracao *Configuracao) Dados() Dados {
	dados := configuracao.dados
	dados.FreteGratisEstados, dados.Formas = slices.Clone(dados.FreteGratisEstados), slices.Clone(dados.Formas)
	return dados
}

// TemFreteGratis considera só o valor dos produtos.
func (configuracao *Configuracao) TemFreteGratis(produtos domain.Dinheiro, estado string) bool {
	regioes := configuracao.dados.FreteGratisEstados
	return produtos > 0 && produtos >= configuracao.dados.FreteGratisMinimo && (len(regioes) == 0 || slices.Contains(regioes, estado))
}

func (configuracao *Configuracao) FaltaParaFreteGratis(produtos domain.Dinheiro) domain.Dinheiro {
	return max(0, configuracao.dados.FreteGratisMinimo-produtos)
}

// Parcelas diz em quantas vezes sem juros. O mínimo conta só os produtos, sem o frete.
func (configuracao *Configuracao) Parcelas(produtos domain.Dinheiro) int {
	if produtos <= 0 || produtos < configuracao.dados.ParcelamentoMinimo {
		return 1
	}
	return configuracao.dados.ParcelasMaximas
}

// Parcelamento é sempre sem juros.
type Parcelamento struct {
	domain.ObjetoDeValor `json:"-"`
	Vezes                int             `json:"vezes"`
	Valor                domain.Dinheiro `json:"valorCentavos"`
}

// Parcelar arredonda a parcela para cima, para nunca anunciar menos do que será cobrado.
func (configuracao *Configuracao) Parcelar(produtos domain.Dinheiro) Parcelamento {
	return configuracao.ParcelarTotal(produtos, produtos)
}

// ParcelarTotal divide o total, com o frete, mas quem dá direito às parcelas é o valor dos produtos.
func (configuracao *Configuracao) ParcelarTotal(produtos, total domain.Dinheiro) Parcelamento {
	return Dividir(total, configuracao.Parcelas(produtos))
}

// Dividir arredonda o centavo que sobra para cima.
func Dividir(total domain.Dinheiro, vezes int) Parcelamento {
	partes := domain.Dinheiro(vezes)
	return Parcelamento{Vezes: vezes, Valor: (total + partes - 1) / partes}
}

// Estados do país, pela sigla.
var Estados = []string{"AC", "AL", "AP", "AM", "BA", "CE", "DF", "ES", "GO", "MA", "MT", "MS", "MG", "PA", "PB", "PR", "PE", "PI", "RJ", "RN", "RS", "RO", "RR", "SC", "SP", "SE", "TO"}
