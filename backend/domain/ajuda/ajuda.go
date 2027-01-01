// Package ajuda cuida dos textos das páginas de ajuda e das políticas.
package ajuda

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"ecraft/backend/domain"
	"ecraft/backend/domain/configuracao"
	"ecraft/backend/domain/contato"
)

const letrasMaximas = 12_000

type TextoNaoEncontrado struct{ domain.FalhaDominio }

func NovoTextoNaoEncontrado() TextoNaoEncontrado {
	return TextoNaoEncontrado{domain.NovaFalhaDominio(domain.NaoEncontrado, "TEXTO_NAO_ENCONTRADO", "Não achamos esse texto.")}
}

// Dados do texto. O corpo nunca é HTML: a loja só conhece parágrafos, listas, passos e perguntas.
type Dados struct {
	ID          string    `json:"id"`
	Corpo       string    `json:"corpo"`
	MudadoEm    time.Time `json:"mudadoEm,omitzero"`
	Responsavel string    `json:"responsavel"`
}

type Texto struct {
	domain.Agregado
	dados Dados
}

// Assunto é uma parte fixa da página de ajuda. A família muda o texto, não a lista.
type Assunto struct {
	domain.ObjetoDeValor
	ID     string
	Titulo string
	Padrao string
	// Aprovado quer dizer que a família já viu o texto padrão, no protótipo.
	Aprovado bool
}

// Valores entram no lugar de {nome}, para o texto nunca discordar das configurações.
type Valor struct {
	domain.ObjetoDeValor `json:"-"`
	Nome                 string `json:"nome"`
	Texto                string `json:"texto"`
}

const aDefinir = "(a definir)"

var lugar = regexp.MustCompile(`\{([^{}\n]*)\}`)

func CriarTexto(id, corpo, responsavel string, agora time.Time) (*Texto, error) {
	if _, existe := buscar(id); !existe {
		return nil, NovoTextoNaoEncontrado()
	}
	corpo = strings.TrimSpace(strings.ReplaceAll(corpo, "\r\n", "\n"))
	switch {
	case corpo == "":
		return nil, domain.NovoDadoErrado("corpo", "Escreva o texto.")
	case utf8.RuneCountInString(corpo) > letrasMaximas:
		return nil, domain.NovoDadoErrado("corpo", "O texto está longo demais. Ele pode ter até 12.000 letras.")
	case strings.ContainsFunc(corpo, func(letra rune) bool { return unicode.IsControl(letra) && letra != '\n' && letra != '\t' }):
		return nil, domain.NovoDadoErrado("corpo", "Há uma letra que a loja não consegue mostrar. Escreva o texto de novo.")
	}
	for _, achado := range lugar.FindAllStringSubmatch(corpo, -1) {
		if !slices.ContainsFunc(Valores(configuracao.Padrao(), contato.CarregarContato(contato.Dados{})), func(valor Valor) bool { return valor.Nome == achado[1] }) {
			return nil, domain.NovoDadoErrado("corpo", "Não conhecemos "+achado[0]+". Confira a lista do que pode ficar entre chaves.")
		}
	}
	return CarregarTexto(Dados{ID: id, Corpo: corpo, MudadoEm: agora.UTC(), Responsavel: responsavel}), nil
}

func CarregarTexto(dados Dados) *Texto { return &Texto{dados: dados} }

func (texto *Texto) Dados() Dados { return texto.dados }

// Parte é um assunto com o texto que vale agora.
type Parte struct {
	domain.ObjetoDeValor `json:"-"`
	Dados
	Titulo string `json:"titulo"`
	// Provisorio é um rascunho nosso, que a família ainda não revisou. A loja avisa a cliente.
	Provisorio bool `json:"provisorio"`
}

// Juntar segue a ordem dos assuntos e usa o texto padrão onde a família não escreveu.
func Juntar(escritos []*Texto) []Parte {
	partes := []Parte{}
	for _, assunto := range Assuntos {
		parte := Parte{Dados: Dados{ID: assunto.ID, Corpo: assunto.Padrao}, Titulo: assunto.Titulo, Provisorio: !assunto.Aprovado}
		for _, texto := range escritos {
			if texto.dados.ID == assunto.ID {
				parte.Dados, parte.Provisorio = texto.dados, false
			}
		}
		partes = append(partes, parte)
	}
	return partes
}

// Preencher troca {frete-gratis} pelo valor de hoje.
func Preencher(corpo string, valores []Valor) string {
	return lugar.ReplaceAllStringFunc(corpo, func(achado string) string {
		for _, valor := range valores {
			if achado == "{"+valor.Nome+"}" {
				return valor.Texto
			}
		}
		return achado
	})
}

func Valores(regras *configuracao.Configuracao, contato *contato.Contato) []Valor {
	dados, empresa := regras.Dados(), contato.Dados()
	regioes := "todo o Brasil"
	if len(dados.FreteGratisEstados) > 0 {
		regioes = "estes estados: " + strings.Join(dados.FreteGratisEstados, ", ")
	}
	formas := []string{}
	for _, forma := range dados.Formas {
		formas = append(formas, configuracao.NomesDasFormas[forma])
	}
	valores := []Valor{
		{Nome: "frete-gratis", Texto: dados.FreteGratisMinimo.String()}, {Nome: "regioes-do-frete-gratis", Texto: regioes},
		{Nome: "parcelas", Texto: fmt.Sprint(dados.ParcelasMaximas)}, {Nome: "minimo-para-parcelar", Texto: dados.ParcelamentoMinimo.String()},
		{Nome: "formas-de-pagamento", Texto: emLista(formas)},
		{Nome: "prazo-do-pix", Texto: duracao(dados.ReservaPix)}, {Nome: "prazo-do-boleto", Texto: duracao(dados.ReservaBoleto)},
		{Nome: "dias-para-postar", Texto: plural(dados.DiasParaPostar, "dia útil", "dias úteis")},
		{Nome: "whatsapp", Texto: contato.WhatsAppFormatado()}, {Nome: "email", Texto: empresa.Email}, {Nome: "horario", Texto: empresa.Horario},
		{Nome: "razao-social", Texto: empresa.RazaoSocial}, {Nome: "cnpj", Texto: contato.CNPJFormatado()}, {Nome: "endereco", Texto: empresa.Endereco},
	}
	for posicao := range valores {
		if valores[posicao].Texto == "" {
			valores[posicao].Texto = aDefinir
		}
	}
	return valores
}

func emLista(itens []string) string {
	if len(itens) < 2 {
		return strings.Join(itens, "")
	}
	return strings.Join(itens[:len(itens)-1], ", ") + " ou " + itens[len(itens)-1]
}

func duracao(tempo time.Duration) string {
	switch {
	case tempo%(24*time.Hour) == 0:
		return plural(int(tempo/(24*time.Hour)), "dia", "dias")
	case tempo%time.Hour == 0:
		return plural(int(tempo/time.Hour), "hora", "horas")
	}
	return plural(int(tempo/time.Minute), "minuto", "minutos")
}

func plural(quantos int, um, varios string) string {
	if quantos == 1 {
		return "1 " + um
	}
	return fmt.Sprint(quantos, " ", varios)
}

func buscar(id string) (Assunto, bool) {
	posicao := slices.IndexFunc(Assuntos, func(assunto Assunto) bool { return assunto.ID == id })
	if posicao < 0 {
		return Assunto{}, false
	}
	return Assuntos[posicao], true
}
