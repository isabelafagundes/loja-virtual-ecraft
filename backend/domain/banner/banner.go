// Package banner cuida das campanhas do alto da página inicial.
package banner

import (
	"strings"
	"time"
	"unicode/utf8"

	"ecraft/backend/domain"
)

type (
	BannerInvalido      struct{ domain.FalhaDominio }
	BannerNaoEncontrado struct{ domain.FalhaDominio }
)

func NovoBannerNaoEncontrado() BannerNaoEncontrado {
	return BannerNaoEncontrado{domain.NovaFalhaDominio(domain.NaoEncontrado, "BANNER_NAO_ENCONTRADO", "Não achamos esse banner.")}
}

func invalido(mensagem string) error {
	return BannerInvalido{domain.NovaFalhaDominio(domain.DadoInvalido, "BANNER_INVALIDO", mensagem)}
}

type Dados struct {
	ID       string `json:"id"`
	Etiqueta string `json:"etiqueta"`
	Titulo   string `json:"titulo"`
	// Destaque é o fim do título, que aparece em outra cor.
	Destaque   string `json:"destaque"`
	Texto      string `json:"texto"`
	TextoBotao string `json:"textoBotao"`
	// Destino é sempre uma página da própria loja: "/departamento/stencils".
	Destino       string `json:"destino"`
	Foto          string `json:"foto"`
	DescricaoFoto string `json:"descricaoFoto"`
	// FocoX diz, de 0 a 100, o ponto da foto que não pode ser cortado no celular.
	FocoX int  `json:"focoX"`
	Ordem int  `json:"ordem"`
	Ativo bool `json:"ativo"`
	// Sem data de início, vale desde já. Sem data de fim, não acaba.
	Inicio time.Time `json:"inicio"`
	Fim    time.Time `json:"fim"`
}

type Banner struct {
	domain.Agregado
	dados Dados
}

func CriarBanner(dados Dados) (*Banner, error) {
	for _, campo := range []struct {
		nome        string
		texto       *string
		limite      int
		obrigatorio bool
	}{
		{"a identificação", &dados.ID, 40, true}, {"a etiqueta", &dados.Etiqueta, 40, false},
		{"o título", &dados.Titulo, 80, true}, {"o destaque", &dados.Destaque, 80, false},
		{"o texto", &dados.Texto, 200, false}, {"o texto do botão", &dados.TextoBotao, 40, true},
		{"o destino", &dados.Destino, 255, true}, {"a foto", &dados.Foto, 255, true}, {"a descrição da foto", &dados.DescricaoFoto, 200, true},
	} {
		*campo.texto = strings.TrimSpace(*campo.texto)
		if campo.obrigatorio && *campo.texto == "" {
			return nil, invalido("Informe " + campo.nome + " do banner.")
		}
		if utf8.RuneCountInString(*campo.texto) > campo.limite {
			return nil, invalido("Encurte " + campo.nome + " do banner.")
		}
	}
	// "//site.com" e "/\site.com" levariam a cliente para fora da loja.
	if !strings.HasPrefix(dados.Destino, "/") || strings.HasPrefix(dados.Destino, "//") || strings.ContainsAny(dados.Destino, "\\\r\n\t") {
		return nil, invalido("O banner só pode levar a uma página da loja.")
	}
	if dados.FocoX < 0 || dados.FocoX > 100 {
		return nil, invalido("O ponto principal da foto vai de 0 a 100.")
	}
	if !dados.Fim.IsZero() && !dados.Fim.After(dados.Inicio) {
		return nil, invalido("O banner precisa terminar depois de começar.")
	}
	return CarregarBanner(dados), nil
}

func CarregarBanner(dados Dados) *Banner { return &Banner{dados: dados} }

func (banner *Banner) Dados() Dados { return banner.dados }

// NoAr inclui o instante do início e exclui o do fim.
func (banner *Banner) NoAr(agora time.Time) bool {
	return banner.dados.Ativo && !agora.Before(banner.dados.Inicio) && (banner.dados.Fim.IsZero() || agora.Before(banner.dados.Fim))
}
