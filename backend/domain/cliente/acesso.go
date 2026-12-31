package cliente

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"time"
	"unicode"

	"ecraft/backend/domain"
	"ecraft/backend/domain/pedido"
)

type Meio string

const (
	PorLink   Meio = "link"
	PorGoogle Meio = "google"

	ValidadeDoLink   = time.Hour
	validadeDoGoogle = 15 * time.Minute
	voltaPadrao      = "/conta"
	letrasNaVolta    = 300
	letrasNoFavorito = 150
)

// Embaralhar é o que vai para o banco no lugar de um código secreto: quem ler o banco
// não consegue entrar na conta de ninguém. Os códigos são longos e sorteados, então basta o SHA-256.
func Embaralhar(codigo string) string {
	soma := sha256.Sum256([]byte(codigo))
	return hex.EncodeToString(soma[:])
}

// DadosDoAcesso é uma tentativa de entrar, por link ou pelo Google.
type DadosDoAcesso struct {
	// Codigo já vem embaralhado.
	Codigo string
	Meio   Meio
	// Email fica vazio no Google: só se sabe quem é na volta.
	Email string
	// Volta é a página em que ela estava.
	Volta string
	// Favorito é o endereço do produto que ela quis guardar antes de entrar. Pode ficar vazio.
	Favorito string
	CriadoEm time.Time
	VenceEm  time.Time
	UsadoEm  time.Time
}

// Destino é o que fazer depois de entrar.
type Destino struct {
	domain.ObjetoDeValor `json:"-"`
	Volta                string `json:"volta"`
	Favorito             string `json:"favorito"`
}

type Acesso struct {
	domain.Agregado
	dados DadosDoAcesso
}

type AcessoRecusado struct{ domain.FalhaDominio }

func NovoAcessoRecusado() error {
	return AcessoRecusado{domain.NovaFalhaDominio(domain.DadoInvalido, "ACESSO_RECUSADO", "Este link não vale mais: ele serve uma vez só e por 1 hora. Peça outro, é rapidinho.")}
}

func CriarAcessoPorLink(codigo, email string, destino Destino, agora time.Time) (*Acesso, error) {
	email, erro := CriarEmail(email)
	if erro != nil {
		return nil, erro
	}
	return criarAcesso(DadosDoAcesso{Codigo: Embaralhar(codigo), Meio: PorLink, Email: email}, destino, agora, ValidadeDoLink), nil
}

func CriarAcessoPorGoogle(estado string, destino Destino, agora time.Time) *Acesso {
	return criarAcesso(DadosDoAcesso{Codigo: Embaralhar(estado), Meio: PorGoogle}, destino, agora, validadeDoGoogle)
}

func criarAcesso(dados DadosDoAcesso, destino Destino, agora time.Time, validade time.Duration) *Acesso {
	dados.Volta, dados.CriadoEm, dados.VenceEm = CriarVolta(destino.Volta), agora, agora.Add(validade)
	if len(destino.Favorito) <= letrasNoFavorito {
		dados.Favorito = destino.Favorito
	}
	return CarregarAcesso(dados)
}

func CarregarAcesso(dados DadosDoAcesso) *Acesso { return &Acesso{dados: dados} }

func (acesso *Acesso) Dados() DadosDoAcesso { return acesso.dados }

// Usar só funciona uma vez, no prazo e pelo mesmo meio.
func (acesso *Acesso) Usar(meio Meio, agora time.Time) error {
	if acesso.dados.Meio != meio || !acesso.dados.UsadoEm.IsZero() || !agora.Before(acesso.dados.VenceEm) {
		return NovoAcessoRecusado()
	}
	acesso.dados.UsadoEm = agora
	return nil
}

// CriarVolta só aceita páginas da própria loja. Um link falso não pode levar a outro site.
func CriarVolta(texto string) string {
	estranho := func(letra rune) bool { return letra == '\\' || unicode.IsControl(letra) || unicode.IsSpace(letra) }
	if !strings.HasPrefix(texto, "/") || strings.HasPrefix(texto, "//") || strings.HasPrefix(texto, "/entrar") || len(texto) > letrasNaVolta || strings.ContainsFunc(texto, estranho) {
		return voltaPadrao
	}
	return texto
}

// EscreverLink monta o e-mail com o link de entrada.
func (acesso *Acesso) EscreverLink(codigo, enderecoDaLoja string) pedido.Mensagem {
	return pedido.Mensagem{
		Chave: "acesso-" + acesso.dados.Codigo[:16], Para: acesso.dados.Email, Assunto: "Seu link para entrar na eCraft", Titulo: "Entre na sua conta",
		Paragrafos: []string{"Toque no botão para entrar. Ele vale por 1 hora e só funciona uma vez.", "Se você não pediu para entrar, é só ignorar este e-mail."},
		Botao:      pedido.Botao{Nome: "Entrar na eCraft", Endereco: enderecoDaLoja + "/entrar/" + codigo},
	}
}
