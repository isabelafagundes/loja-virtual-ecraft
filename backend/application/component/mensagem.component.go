package component

import (
	"context"
	"fmt"
	"time"

	"ecraft/backend/application/service"
	"ecraft/backend/application/usecase"
	"ecraft/backend/domain/cliente"
	"ecraft/backend/domain/mensagem"
)

// MensagemComponent recebe o que chega por "Falar com a gente" e avisa a família.
type MensagemComponent struct {
	Mensagens      *usecase.MensagemUseCase
	Contato        *usecase.ContatoUseCase
	Email          service.EmailService
	Limite         service.LimiteService
	EnderecoDaLoja string
	// EnviosPorVisitante vale para cada endereço de internet, a cada hora.
	EnviosPorVisitante int
	Agora              func() time.Time
}

const (
	// EnviosPorHora basta para uma pessoa e atrapalha um programa.
	EnviosPorHora   = 5
	enviosPorDia    = 300
	avisoValePor    = 3 * 24 * time.Hour
	mensagensNaTela = 200
)

// Enviar recebe também a isca: um campo que as pessoas não veem. Só um programa preenche,
// e ele não fica sabendo que a mensagem foi jogada fora.
func (component *MensagemComponent) Enviar(contexto context.Context, visitante, isca string, dados mensagem.Dados) error {
	nova, erro := mensagem.CriarMensagem(dados, component.Agora())
	if erro != nil {
		return erro
	}
	if isca != "" {
		return nil
	}
	if !component.Limite.Permitir("mensagem "+visitante, component.EnviosPorVisitante, time.Hour) {
		return cliente.NovoMuitasTentativas("Você já mandou algumas mensagens. Espere 1 hora para mandar outra.")
	}
	if !component.Limite.Permitir("mensagens do dia", enviosPorDia, 24*time.Hour) {
		return cliente.NovoMuitasTentativas("Recebemos mensagens demais hoje. Tente de novo amanhã.")
	}
	return component.Mensagens.Guardar(contexto, nova)
}

// Avisar manda um e-mail só para todas as novas. Se falhar, tenta de novo na próxima volta.
func (component *MensagemComponent) Avisar(contexto context.Context) error {
	agora := component.Agora()
	novas, erro := component.Mensagens.ObterPorAvisar(contexto, agora.Add(-avisoValePor))
	if erro != nil || len(novas) == 0 {
		return erro
	}
	loja, erro := component.Contato.Obter(contexto)
	if erro != nil {
		return erro
	}
	// Sem o e-mail da loja, as mensagens continuam aparecendo no painel.
	para := loja.Dados().Email
	if para == "" {
		return nil
	}
	aviso := mensagem.EscreverAviso(para, len(novas), component.EnderecoDaLoja)
	aviso.Chave = fmt.Sprintf("mensagens-ate-%d", novas[len(novas)-1])
	if erro := component.Email.Enviar(contexto, aviso); erro != nil {
		return erro
	}
	return component.Mensagens.MarcarAvisadas(contexto, novas, agora)
}
