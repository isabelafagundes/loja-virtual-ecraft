package cliente

import (
	"time"

	"ecraft/backend/domain"
)

// DuracaoDaSessao evita que ela precise abrir o e-mail a cada visita.
const DuracaoDaSessao = 60 * 24 * time.Hour

type DadosDaSessao struct {
	// Codigo já vem embaralhado.
	Codigo   string
	Cliente  string
	CriadaEm time.Time
	VenceEm  time.Time
}

// Sessao liga um navegador a uma conta.
type Sessao struct {
	domain.Agregado
	dados DadosDaSessao
}

func CriarSessao(codigo, cliente string, agora time.Time) *Sessao {
	return CarregarSessao(DadosDaSessao{Codigo: Embaralhar(codigo), Cliente: cliente, CriadaEm: agora, VenceEm: agora.Add(DuracaoDaSessao)})
}

func CarregarSessao(dados DadosDaSessao) *Sessao { return &Sessao{dados: dados} }

func (sessao *Sessao) Dados() DadosDaSessao { return sessao.dados }

func (sessao *Sessao) Vale(agora time.Time) bool { return agora.Before(sessao.dados.VenceEm) }
