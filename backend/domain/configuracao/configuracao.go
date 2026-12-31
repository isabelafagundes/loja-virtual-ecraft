// Package configuracao guarda as regras comerciais que a família ajusta no painel.
package configuracao

import (
	"slices"
	"time"

	"ecraft/backend/domain"
)

type ConfiguracaoInvalida struct{ domain.FalhaDominio }

type Dados struct {
	FreteGratisMinimo domain.Dinheiro `json:"freteGratisMinimoCentavos"`
	// FreteGratisEstados vazio vale para o Brasil todo.
	FreteGratisEstados []string        `json:"freteGratisEstados"`
	ParcelamentoMinimo domain.Dinheiro `json:"parcelamentoMinimoCentavos"`
	ParcelasMaximas    int             `json:"parcelasMaximas"`
	ReservaPix         time.Duration   `json:"reservaPix"`
	ReservaBoleto      time.Duration   `json:"reservaBoleto"`
	DiasParaPostar     int             `json:"diasParaPostar"`
	EstoqueBaixo       int             `json:"estoqueBaixo"`
}

type Configuracao struct {
	domain.Agregado
	dados Dados
}

// Padrao traz os valores da especificação funcional.
func Padrao() *Configuracao {
	return CarregarConfiguracao(Dados{
		FreteGratisMinimo: 100_00, ParcelamentoMinimo: 100_00, ParcelasMaximas: 3,
		ReservaPix: 30 * time.Minute, ReservaBoleto: 3 * 24 * time.Hour, DiasParaPostar: 2, EstoqueBaixo: 5,
	})
}

func CriarConfiguracao(dados Dados) (*Configuracao, error) {
	for _, regra := range []struct {
		quebrada bool
		mensagem string
	}{
		{dados.FreteGratisMinimo < 0 || dados.ParcelamentoMinimo < 0, "Os valores mínimos não podem ser negativos."},
		{dados.ParcelasMaximas < 1 || dados.ParcelasMaximas > 12, "O número de parcelas vai de 1 a 12."},
		{dados.ReservaPix < 5*time.Minute || dados.ReservaPix > 24*time.Hour, "O prazo do Pix vai de 5 minutos a 24 horas."},
		{dados.ReservaBoleto < 24*time.Hour || dados.ReservaBoleto > 15*24*time.Hour, "O prazo do boleto vai de 1 a 15 dias."},
		{dados.DiasParaPostar < 0 || dados.DiasParaPostar > 30, "O prazo de postagem vai de 0 a 30 dias úteis."},
		{dados.EstoqueBaixo < 0, "O aviso de estoque baixo não pode ser negativo."},
		{slices.ContainsFunc(dados.FreteGratisEstados, func(estado string) bool { return !slices.Contains(estados, estado) }), "Há um estado que não existe na lista do frete grátis."},
	} {
		if regra.quebrada {
			return nil, ConfiguracaoInvalida{domain.NovaFalhaDominio(domain.DadoInvalido, "CONFIGURACAO_INVALIDA", regra.mensagem)}
		}
	}
	return CarregarConfiguracao(dados), nil
}

func CarregarConfiguracao(dados Dados) *Configuracao {
	dados.FreteGratisEstados = slices.Clone(dados.FreteGratisEstados)
	return &Configuracao{dados: dados}
}

func (configuracao *Configuracao) Dados() Dados {
	dados := configuracao.dados
	dados.FreteGratisEstados = slices.Clone(dados.FreteGratisEstados)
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

var estados = []string{"AC", "AL", "AP", "AM", "BA", "CE", "DF", "ES", "GO", "MA", "MT", "MS", "MG", "PA", "PB", "PR", "PE", "PI", "RJ", "RN", "RS", "RO", "RR", "SC", "SP", "SE", "TO"}
