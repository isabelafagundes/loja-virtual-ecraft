// Package frete decide o que a cliente paga e quanto espera pela entrega.
package frete

import (
	"cmp"
	"slices"
	"strconv"
	"strings"

	"ecraft/backend/domain"
	"ecraft/backend/domain/configuracao"
	"ecraft/backend/domain/produto"
)

type (
	CEPInvalido       struct{ domain.FalhaDominio }
	FreteIndisponivel struct{ domain.FalhaDominio }
	CEPNaoEncontrado  struct{ domain.FalhaDominio }
	CEPForaDoAr       struct{ domain.FalhaDominio }
)

func NovoCEPNaoEncontrado() CEPNaoEncontrado {
	return CEPNaoEncontrado{domain.NovaFalhaDominio(domain.NaoEncontrado, "CEP_NAO_ENCONTRADO", "Não achamos esse CEP. Confira os números ou escreva o endereço.")}
}

func NovoCEPForaDoAr() CEPForaDoAr {
	return CEPForaDoAr{domain.NovaFalhaDominio(domain.Indisponivel, "CEP_FORA_DO_AR", "Não deu para buscar o endereço agora. Pode escrever nos campos abaixo.")}
}

// Local é o que se sabe de um CEP. Cidade pequena tem um CEP só, e aí não vem a rua.
type Local struct {
	domain.ObjetoDeValor `json:"-"`
	Rua                  string `json:"rua"`
	Bairro               string `json:"bairro"`
	Cidade               string `json:"cidade"`
	Estado               string `json:"estado"`
}

func NovoFreteIndisponivel() FreteIndisponivel {
	return FreteIndisponivel{domain.NovaFalhaDominio(domain.Indisponivel, "FRETE_INDISPONIVEL", "Não conseguimos calcular o frete agora. Tente de novo em alguns minutos.")}
}

// CEP guarda só os 8 números.
type CEP struct {
	domain.ObjetoDeValor
	numeros string
}

// CriarCEP aceita com ou sem traço e espaços.
func CriarCEP(texto string) (CEP, error) {
	numeros := strings.NewReplacer("-", "", ".", "", " ", "").Replace(texto)
	numero, erro := strconv.ParseUint(numeros, 10, 32)
	// O primeiro CEP do país é 01000-000.
	if erro != nil || len(numeros) != 8 || numero < 1000000 {
		return CEP{}, CEPInvalido{domain.NovaFalhaDominio(domain.DadoInvalido, "CEP_INVALIDO", "Confira o CEP: ele tem 8 números.")}
	}
	return CEP{numeros: numeros}, nil
}

func (cep CEP) Numeros() string { return cep.numeros }

// Faixas dos Correios. Cada uma vai até o começo da seguinte.
var faixas = []struct {
	inicio int
	estado string
}{
	{1000, "SP"}, {20000, "RJ"}, {29000, "ES"}, {30000, "MG"}, {40000, "BA"}, {49000, "SE"}, {50000, "PE"}, {57000, "AL"}, {58000, "PB"},
	{59000, "RN"}, {60000, "CE"}, {64000, "PI"}, {65000, "MA"}, {66000, "PA"}, {68900, "AP"}, {69000, "AM"}, {69300, "RR"}, {69400, "AM"},
	{69900, "AC"}, {70000, "DF"}, {72800, "GO"}, {73000, "DF"}, {73700, "GO"}, {76800, "RO"}, {77000, "TO"}, {78000, "MT"}, {79000, "MS"},
	{80000, "PR"}, {88000, "SC"}, {90000, "RS"},
}

func (cep CEP) Estado() string {
	estado := ""
	prefixo, _ := strconv.Atoi(cep.numeros[:min(5, len(cep.numeros))])
	for _, faixa := range faixas {
		if prefixo >= faixa.inicio {
			estado = faixa.estado
		}
	}
	return estado
}

// Pacote junta tudo o que vai na mesma caixa.
type Pacote struct {
	domain.ObjetoDeValor
	PesoGramas    int
	LarguraMM     int
	AlturaMM      int
	ComprimentoMM int
}

// Com empilha as peças: a altura soma, e a base é a da maior.
func (pacote Pacote) Com(variacao produto.Variacao, quantidade int) Pacote {
	pacote.PesoGramas += variacao.PesoGramas * quantidade
	pacote.AlturaMM += variacao.AlturaMM * quantidade
	pacote.LarguraMM = max(pacote.LarguraMM, variacao.LarguraMM)
	pacote.ComprimentoMM = max(pacote.ComprimentoMM, variacao.ComprimentoMM)
	return pacote
}

// Servico é o que a transportadora oferece: preço cheio e dias de viagem.
type Servico struct {
	domain.ObjetoDeValor
	ID          string
	Nome        string
	Valor       domain.Dinheiro
	DiasMinimos int
	DiasMaximos int
}

// Opcao é o que a cliente vê: já com o frete grátis e os dias de postagem.
type Opcao struct {
	domain.ObjetoDeValor `json:"-"`
	ID                   string          `json:"id"`
	Nome                 string          `json:"nome"`
	Valor                domain.Dinheiro `json:"valorCentavos"`
	DiasMinimos          int             `json:"diasMinimos"`
	DiasMaximos          int             `json:"diasMaximos"`
}

// Montar põe a mais barata primeiro. O frete grátis vale só para uma: a escolhida pela família ou, se ela
// não atender este CEP, a mais barata. As outras são cobradas inteiras.
func Montar(servicos []Servico, produtos domain.Dinheiro, estado string, regras *configuracao.Configuracao) []Opcao {
	ordenados := slices.Clone(servicos)
	slices.SortStableFunc(ordenados, func(a, b Servico) int {
		return cmp.Or(cmp.Compare(a.Valor, b.Valor), cmp.Compare(a.DiasMaximos, b.DiasMaximos))
	})
	gratis := -1
	if len(ordenados) > 0 && regras.TemFreteGratis(produtos, estado) {
		gratis = max(0, slices.IndexFunc(ordenados, func(servico Servico) bool { return servico.ID == regras.Dados().FreteGratisServico }))
	}
	postagem := regras.Dados().DiasParaPostar
	opcoes := []Opcao{}
	for posicao, servico := range ordenados {
		valor := servico.Valor
		if posicao == gratis {
			valor = 0
		}
		opcoes = append(opcoes, Opcao{ID: servico.ID, Nome: servico.Nome, Valor: valor,
			DiasMinimos: servico.DiasMinimos + postagem, DiasMaximos: servico.DiasMaximos + postagem})
	}
	slices.SortStableFunc(opcoes, func(a, b Opcao) int { return cmp.Compare(a.Valor, b.Valor) })
	return opcoes
}
