package configuracao

import (
	"fmt"
	"testing"
	"time"

	"ecraft/backend/domain"
)

func TestBeneficiosComecamExatamenteEmCemReais(t *testing.T) {
	casos := []struct {
		produtos, falta domain.Dinheiro
		gratis          bool
		parcelas        int
	}{
		{0, 10000, false, 1}, {9000, 1000, false, 1}, {9999, 1, false, 1}, {10000, 0, true, 3}, {25000, 0, true, 3},
	}
	for _, caso := range casos {
		padrao := Padrao()
		if padrao.TemFreteGratis(caso.produtos, "SP") != caso.gratis || padrao.Parcelas(caso.produtos) != caso.parcelas || padrao.FaltaParaFreteGratis(caso.produtos) != caso.falta {
			t.Errorf("%v: grátis %v, parcelas %d, falta %v", caso.produtos, padrao.TemFreteGratis(caso.produtos, "SP"), padrao.Parcelas(caso.produtos), padrao.FaltaParaFreteGratis(caso.produtos))
		}
	}
}

func TestFreteGratisPorEstado(t *testing.T) {
	dados := Padrao().Dados()
	dados.FreteGratisEstados = []string{"SP", "MG"}
	configuracao, erro := CriarConfiguracao(dados)
	if erro != nil {
		t.Fatal(erro)
	}
	if !configuracao.TemFreteGratis(10000, "MG") || configuracao.TemFreteGratis(10000, "AM") {
		t.Error("a região do frete grátis não foi respeitada")
	}
}

func TestCriarConfiguracao(t *testing.T) {
	if _, erro := CriarConfiguracao(Padrao().Dados()); erro != nil {
		t.Fatalf("o padrão deveria ser válido: %v", erro)
	}
	for nome, mudar := range map[string]func(*Dados){
		"mínimo negativo":    func(d *Dados) { d.FreteGratisMinimo = -1 },
		"zero parcelas":      func(d *Dados) { d.ParcelasMaximas = 0 },
		"parcelas demais":    func(d *Dados) { d.ParcelasMaximas = 13 },
		"pix curto":          func(d *Dados) { d.ReservaPix = time.Minute },
		"boleto curto":       func(d *Dados) { d.ReservaBoleto = time.Hour },
		"postagem negativa":  func(d *Dados) { d.DiasParaPostar = -1 },
		"estado inexistente": func(d *Dados) { d.FreteGratisEstados = []string{"XX"} },
		"alerta negativo":    func(d *Dados) { d.EstoqueBaixo = -1 },
		"mínimo alto demais": func(d *Dados) { d.ParcelamentoMinimo = 10_000_01 },
		"pix longo":          func(d *Dados) { d.ReservaPix = 25 * time.Hour },
		"boleto longo":       func(d *Dados) { d.ReservaBoleto = 16 * 24 * time.Hour },
		"postagem longa":     func(d *Dados) { d.DiasParaPostar = 31 },
		"alerta alto demais": func(d *Dados) { d.EstoqueBaixo = 1001 },
		"sem pagamento":      func(d *Dados) { d.Formas = nil },
		"forma inventada":    func(d *Dados) { d.Formas = []string{"cheque"} },
	} {
		dados := Padrao().Dados()
		mudar(&dados)
		if _, erro := CriarConfiguracao(dados); erro == nil {
			t.Errorf("aceitou %s", nome)
		}
	}
}

func TestParcelar(t *testing.T) {
	for valor, esperado := range map[domain.Dinheiro]Parcelamento{
		99_99:  {Vezes: 1, Valor: 99_99},
		100_00: {Vezes: 3, Valor: 33_34},
		129_90: {Vezes: 3, Valor: 43_30},
		0:      {Vezes: 1, Valor: 0},
	} {
		if obtido := Padrao().Parcelar(valor); obtido != esperado {
			t.Errorf("%d: %+v", valor, obtido)
		}
	}
}

func TestEstadosEFormasFicamEmOrdemESemRepetir(t *testing.T) {
	dados := Padrao().Dados()
	dados.FreteGratisEstados, dados.Formas = []string{"SP", "MG", "SP"}, []string{"boleto", "pix", "boleto"}
	criada, erro := CriarConfiguracao(dados)
	if erro != nil {
		t.Fatal(erro)
	}
	if obtido := fmt.Sprint(criada.Dados().FreteGratisEstados, criada.Dados().Formas); obtido != "[MG SP] [pix boleto]" {
		t.Error(obtido)
	}
}
