package usecase

import (
	"context"
	"time"

	"ecraft/backend/application/repo"
	"ecraft/backend/domain/mensagem"
)

type MensagemUseCase struct{ repo repo.MensagemRepo }

func NovoMensagemUseCase(repo repo.MensagemRepo) *MensagemUseCase { return &MensagemUseCase{repo} }

func (usecase *MensagemUseCase) Guardar(contexto context.Context, nova *mensagem.Mensagem) error {
	return usecase.repo.Salvar(contexto, nova)
}

func (usecase *MensagemUseCase) Marcar(contexto context.Context, id int64, respondida bool, responsavel string, agora time.Time) error {
	item, erro := usecase.repo.ObterPorID(contexto, id)
	if erro != nil {
		return erro
	}
	item.Marcar(respondida, responsavel, agora)
	return usecase.repo.Salvar(contexto, item)
}

func (usecase *MensagemUseCase) ObterUltimas(contexto context.Context, limite int) ([]*mensagem.Mensagem, error) {
	return usecase.repo.ObterUltimas(contexto, limite)
}

func (usecase *MensagemUseCase) ContarSemResposta(contexto context.Context) (int, error) {
	return usecase.repo.ContarSemResposta(contexto)
}

func (usecase *MensagemUseCase) Excluir(contexto context.Context, id int64) error {
	return usecase.repo.Excluir(contexto, id)
}

func (usecase *MensagemUseCase) ObterPorAvisar(contexto context.Context, depoisDe time.Time) ([]int64, error) {
	return usecase.repo.ObterPorAvisar(contexto, depoisDe)
}

func (usecase *MensagemUseCase) MarcarAvisadas(contexto context.Context, ids []int64, agora time.Time) error {
	return usecase.repo.MarcarAvisadas(contexto, ids, agora)
}
