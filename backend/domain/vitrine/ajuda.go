package vitrine

import (
	"ecraft/backend/domain"
	"ecraft/backend/domain/contato"
)

// ResumoContato vem com os campos vazios enquanto a família não preencher.
type ResumoContato struct {
	domain.ObjetoDeValor `json:"-"`
	// WhatsApp é só o número, para o link. O outro é para ler.
	WhatsApp          string `json:"whatsapp"`
	WhatsAppFormatado string `json:"whatsappFormatado"`
	Email             string `json:"email"`
	Horario           string `json:"horario"`
	RazaoSocial       string `json:"razaoSocial"`
	CNPJ              string `json:"cnpj"`
	Endereco          string `json:"endereco"`
}

func ResumirContato(item *contato.Contato) ResumoContato {
	dados := item.Dados()
	return ResumoContato{WhatsApp: dados.WhatsApp, WhatsAppFormatado: item.WhatsAppFormatado(), Email: dados.Email, Horario: dados.Horario,
		RazaoSocial: dados.RazaoSocial, CNPJ: item.CNPJFormatado(), Endereco: dados.Endereco}
}

// ParteDaAjuda não diz quem escreveu nem quando.
type ParteDaAjuda struct {
	domain.ObjetoDeValor `json:"-"`
	ID                   string `json:"id"`
	Titulo               string `json:"titulo"`
	Corpo                string `json:"corpo"`
	Provisorio           bool   `json:"provisorio"`
}
