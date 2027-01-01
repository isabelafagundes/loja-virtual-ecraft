package component

import (
	"context"
	"errors"
	"fmt"
	"time"

	"ecraft/backend/application/service"
	"ecraft/backend/application/usecase"
	"ecraft/backend/domain/pedido"
)

type EmailComponent struct {
	Fila           service.FilaDeEmailService
	Pedidos        *usecase.PedidoUseCase
	Email          service.EmailService
	EnderecoDaLoja string
	Agora          func() time.Time
}

const (
	primeiraEspera = time.Minute
	maiorEspera    = 6 * time.Hour
)

// Enviar manda o que está na fila. Um e-mail que falha não segura os outros e tenta de
// novo mais tarde, esperando cada vez mais.
func (component *EmailComponent) Enviar(contexto context.Context) error {
	prontos, erro := component.Fila.Prontos(contexto, component.Agora())
	if erro != nil {
		return erro
	}
	var falhas []error
	for _, email := range prontos {
		if erro := component.enviar(contexto, email); erro != nil {
			falhas = append(falhas, fmt.Errorf("e-mail %d (%s) do pedido %d, tentativa %d: %w", email.ID, email.Tipo, email.Pedido, email.Tentativas+1, erro))
		}
	}
	return errors.Join(falhas...)
}

func (component *EmailComponent) enviar(contexto context.Context, email service.EmailNaFila) error {
	pegou, erro := component.Fila.Pegar(contexto, email, component.Agora().Add(espera(email.Tentativas)))
	if erro != nil || !pegou {
		return erro
	}
	dono, erro := component.Pedidos.ObterPorNumero(contexto, email.Pedido)
	if erro != nil {
		return erro
	}
	if mensagem, vale := dono.Escrever(pedido.AvisoDeEmail{Tipo: email.Tipo, Referencia: email.Referencia}, component.EnderecoDaLoja); vale {
		mensagem.Chave = fmt.Sprintf("pedido-%d-%s-%d", email.Pedido, email.Tipo, email.ID)
		if erro := component.Email.Enviar(contexto, mensagem); erro != nil {
			return erro
		}
	}
	return component.Fila.Concluir(contexto, email.ID, component.Agora())
}

// espera dobra a cada falha: 1 minuto, 2, 4, até 6 horas.
func espera(tentativas int) time.Duration {
	return min(maiorEspera, primeiraEspera<<min(tentativas, 10))
}
