package banner

import (
	"strings"
	"testing"
	"time"
)

func valido() Dados {
	return Dados{ID: "b1", Titulo: "Stencils feitos por nós", TextoBotao: "Ver", Destino: "/departamento/stencils", Foto: "a.webp", DescricaoFoto: "Rosas", FocoX: 70, Ativo: true}
}

func TestNoAr(t *testing.T) {
	inicio := time.Date(2026, 12, 1, 3, 0, 0, 0, time.UTC)
	fim := inicio.AddDate(0, 0, 10)
	for nome, caso := range map[string]struct {
		mudar func(*Dados)
		agora time.Time
		noAr  bool
	}{
		"sem datas":            {func(*Dados) {}, inicio, true},
		"desligado":            {func(d *Dados) { d.Ativo = false }, inicio, false},
		"antes de começar":     {func(d *Dados) { d.Inicio = inicio }, inicio.Add(-time.Second), false},
		"na hora de começar":   {func(d *Dados) { d.Inicio = inicio }, inicio, true},
		"antes de acabar":      {func(d *Dados) { d.Inicio, d.Fim = inicio, fim }, fim.Add(-time.Second), true},
		"na hora de acabar":    {func(d *Dados) { d.Inicio, d.Fim = inicio, fim }, fim, false},
		"só com data de fim":   {func(d *Dados) { d.Fim = fim }, inicio.AddDate(-1, 0, 0), true},
		"em outro fuso: igual": {func(d *Dados) { d.Inicio = inicio }, inicio.In(time.FixedZone("BR", -3*3600)), true},
	} {
		dados := valido()
		caso.mudar(&dados)
		banner, erro := CriarBanner(dados)
		if erro != nil {
			t.Fatal(nome, erro)
		}
		if banner.NoAr(caso.agora) != caso.noAr {
			t.Errorf("%s: esperava %v", nome, caso.noAr)
		}
	}
}

func TestCriarBannerInvalido(t *testing.T) {
	for nome, mudar := range map[string]func(*Dados){
		"sem título":           func(d *Dados) { d.Titulo = "  " },
		"sem descrição":        func(d *Dados) { d.DescricaoFoto = "" },
		"texto longo":          func(d *Dados) { d.Texto = strings.Repeat("a", 201) },
		"outro site":           func(d *Dados) { d.Destino = "https://outro.com" },
		"outro site sem http":  func(d *Dados) { d.Destino = "//outro.com" },
		"outro site com barra": func(d *Dados) { d.Destino = `/\outro.com` },
		"javascript":           func(d *Dados) { d.Destino = "javascript:alert(1)" },
		"foco fora da foto":    func(d *Dados) { d.FocoX = 101 },
		"fim antes do início":  func(d *Dados) { d.Inicio, d.Fim = time.Now(), time.Now().Add(-time.Hour) },
	} {
		dados := valido()
		mudar(&dados)
		if _, erro := CriarBanner(dados); erro == nil {
			t.Errorf("%s deveria ser recusado", nome)
		}
	}
}

func TestSituacao(t *testing.T) {
	inicio := time.Date(2026, 12, 1, 3, 0, 0, 0, time.UTC)
	dados := valido()
	dados.Inicio, dados.Fim = inicio, inicio.AddDate(0, 0, 10)
	for agora, esperada := range map[time.Time]Situacao{inicio.Add(-time.Second): Programado, inicio: NaLoja, dados.Fim: Encerrado} {
		if obtida := CarregarBanner(dados).Situacao(agora); obtida != esperada {
			t.Errorf("%v: %s, esperava %s", agora, obtida, esperada)
		}
	}
	dados.Ativo = false
	if CarregarBanner(dados).Situacao(inicio) != Desligado {
		t.Error("desligado vale mais que as datas")
	}
}
