package service

import (
	"testing"
	"time"
)

func TestLimiteDeTentativas(t *testing.T) {
	agora := time.Date(2026, 12, 27, 12, 0, 0, 0, time.UTC)
	limite := &LimiteMemoriaService{Agora: func() time.Time { return agora }}
	for range 3 {
		if !limite.Permitir("a", 3, time.Hour) {
			t.Fatal("recusou antes do limite")
		}
	}
	if limite.Permitir("a", 3, time.Hour) || !limite.Permitir("b", 3, time.Hour) {
		t.Error("o limite é de cada um")
	}
	agora = agora.Add(time.Hour)
	if !limite.Permitir("a", 3, time.Hour) {
		t.Error("o período acabou e continuou recusando")
	}
}
