package service

import (
	"sync"
	"time"
)

type contagem struct {
	quantas int
	acaba   time.Time
}

// LimiteMemoriaService conta na memória. Serve enquanto a loja for um programa só; ao reiniciar, recomeça.
type LimiteMemoriaService struct {
	Agora func() time.Time

	trava     sync.Mutex
	contagens map[string]contagem
}

// O bastante para um dia cheio. Passando disso, as contagens vencidas saem da memória.
const contagensAntesDeLimpar = 10_000

func (limite *LimiteMemoriaService) Permitir(chave string, maximo int, periodo time.Duration) bool {
	limite.trava.Lock()
	defer limite.trava.Unlock()
	agora := limite.Agora()
	if limite.contagens == nil {
		limite.contagens = map[string]contagem{}
	}
	if len(limite.contagens) >= contagensAntesDeLimpar {
		for outra, guardada := range limite.contagens {
			if !agora.Before(guardada.acaba) {
				delete(limite.contagens, outra)
			}
		}
	}
	atual, existe := limite.contagens[chave]
	if !existe || !agora.Before(atual.acaba) {
		atual = contagem{acaba: agora.Add(periodo)}
	}
	if atual.quantas >= maximo {
		return false
	}
	atual.quantas++
	limite.contagens[chave] = atual
	return true
}
