package service

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io/fs"
	"os"
	"path/filepath"

	contratos "ecraft/backend/application/service"
)

// NotaLocalService guarda as notas numa pasta deste computador. Elas têm CPF e endereço:
// a pasta não faz parte do site.
type NotaLocalService struct{ Pasta string }

func (service *NotaLocalService) Guardar(_ context.Context, conteudo []byte) (string, error) {
	if !bytes.HasPrefix(conteudo, []byte("%PDF-")) {
		return "", contratos.NovaNotaRecusada()
	}
	soma := sha256.Sum256(conteudo)
	nome := hex.EncodeToString(soma[:])[:letrasNoNomeFoto] + ".pdf"
	return nome, gravarInteiro(service.Pasta, nome, conteudo, 0o700, 0o600)
}

func (service *NotaLocalService) Abrir(_ context.Context, arquivo string) ([]byte, error) {
	if arquivo == "" || filepath.Base(arquivo) != arquivo || !filepath.IsLocal(arquivo) {
		return nil, contratos.NovaNotaNaoEncontrada()
	}
	conteudo, erro := os.ReadFile(filepath.Join(service.Pasta, arquivo))
	if errors.Is(erro, fs.ErrNotExist) {
		return nil, contratos.NovaNotaNaoEncontrada()
	}
	return conteudo, erro
}
