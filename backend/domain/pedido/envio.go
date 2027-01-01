package pedido

import (
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"ecraft/backend/domain"
)

// NotaFiscal é emitida fora da loja. Aqui fica só a cópia.
type NotaFiscal struct {
	domain.ObjetoDeValor `json:"-"`
	Numero               string
	// Arquivo é o nome do PDF guardado. Tem CPF e endereço: só a família abre.
	Arquivo string
}

const letrasMaximasNoRastreio = 60

func (pedido *Pedido) Separar(responsavel string, agora time.Time) error {
	if erro := pedido.conferirSemDevolucao(); erro != nil {
		return erro
	}
	return pedido.mudar(EmSeparacao, responsavel, "", agora)
}

func (pedido *Pedido) Enviar(rastreio, responsavel string, agora time.Time) error {
	rastreio, erro := criarRastreio(rastreio)
	if erro != nil {
		return erro
	}
	if erro := pedido.conferirSemDevolucao(); erro != nil {
		return erro
	}
	if erro := pedido.mudar(Enviado, responsavel, "", agora); erro != nil {
		return erro
	}
	pedido.dados.Entrega.Rastreio = rastreio
	return nil
}

func (pedido *Pedido) Entregar(responsavel string, agora time.Time) error {
	return pedido.mudar(Entregue, responsavel, "", agora)
}

// CorrigirRastreio conserta um código digitado errado. A cliente recebe o novo por e-mail.
func (pedido *Pedido) CorrigirRastreio(rastreio string) error {
	rastreio, erro := criarRastreio(rastreio)
	if erro != nil {
		return erro
	}
	if pedido.dados.Situacao != Enviado {
		return naoPode("Só dá para corrigir o rastreio de um pedido que está a caminho.")
	}
	pedido.dados.Entrega.Rastreio = rastreio
	return nil
}

func criarRastreio(texto string) (string, error) {
	rastreio := strings.ToUpper(juntarEspacos(texto))
	if rastreio == "" || utf8.RuneCountInString(rastreio) > letrasMaximasNoRastreio {
		return "", domain.NovoDadoErrado("rastreio", "Escreva o código de rastreio, com até 60 letras.")
	}
	return rastreio, nil
}

// ConferirSePodeGerarEtiqueta vem antes da compra da etiqueta, que custa dinheiro.
func (pedido *Pedido) ConferirSePodeGerarEtiqueta() error {
	if pedido.dados.Situacao != EmSeparacao {
		return naoPode("A etiqueta é gerada enquanto o pedido está em separação.")
	}
	return pedido.conferirSemDevolucao()
}

// GuardarEtiqueta anota a etiqueta e o rastreio que veio com ela. O pedido só muda quando for postado.
func (pedido *Pedido) GuardarEtiqueta(etiqueta, rastreio string) error {
	if pedido.dados.Entrega.Etiqueta == etiqueta && etiqueta != "" {
		return nil
	}
	if erro := pedido.ConferirSePodeGerarEtiqueta(); erro != nil {
		return erro
	}
	rastreio, erro := criarRastreio(rastreio)
	if erro != nil {
		return erro
	}
	if etiqueta == "" || pedido.dados.Entrega.Etiqueta != "" {
		return naoPode("Este pedido já tem etiqueta.")
	}
	pedido.dados.Entrega.Etiqueta, pedido.dados.Entrega.Rastreio = etiqueta, rastreio
	return nil
}

// AnotarNota recebe o número da nota. Vazio apaga.
func (pedido *Pedido) AnotarNota(numero string) error {
	if erro := pedido.ConferirSeTemNota(); erro != nil {
		return erro
	}
	if numero = juntarEspacos(numero); utf8.RuneCountInString(numero) > 60 {
		return domain.NovoDadoErrado("nota", "O número da nota pode ter até 60 letras.")
	}
	pedido.dados.Nota.Numero = numero
	return nil
}

func (pedido *Pedido) GuardarArquivoDaNota(arquivo string) error {
	if erro := pedido.ConferirSeTemNota(); erro != nil {
		return erro
	}
	pedido.dados.Nota.Arquivo = arquivo
	return nil
}

func (pedido *Pedido) ConferirSeTemNota() error {
	if pedido.vendido() || pedido.dados.Situacao == Reembolsado {
		return nil
	}
	return naoPode("Só um pedido pago tem nota fiscal.")
}

func naoPode(mensagem string) error {
	return MudancaProibida{domain.NovaFalhaDominio(domain.Conflito, "MUDANCA_PROIBIDA", mensagem)}
}

type Passo string

// ProximoPasso é o que a família faz agora com o pedido. Vazio quando não há nada a fazer.
func (pedido *Pedido) ProximoPasso() Passo {
	if pedido.dados.Situacao != Enviado && pedido.conferirSemDevolucao() != nil {
		return ""
	}
	return map[Situacao]Passo{Pago: "separar", EmSeparacao: "enviar", Enviado: "entregar"}[pedido.dados.Situacao]
}

// Devolvendo quer dizer que o provedor ainda não respondeu sobre alguma devolução.
func (pedido *Pedido) Devolvendo() bool {
	return slices.ContainsFunc(pedido.dados.Reembolsos, func(reembolso Reembolso) bool { return reembolso.Situacao == ReembolsoAndando })
}
