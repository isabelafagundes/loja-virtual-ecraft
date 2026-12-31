package backend

import (
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// As camadas de dentro não conhecem as de fora. Veja docs/arquitetura.md.
func TestCamadas(t *testing.T) {
	const modulo = "ecraft/backend/"
	regras := map[string][]string{
		"domain":      {"domain"},
		"application": {"domain", "application"},
	}
	proibidasDaLinguagem := []string{"net/http", "database/sql", "os", "log/slog"}
	for camada, permitidas := range regras {
		conferidos := 0
		erro := filepath.WalkDir(camada, func(caminho string, entrada fs.DirEntry, erro error) error {
			if erro != nil || entrada.IsDir() || !strings.HasSuffix(caminho, ".go") {
				return erro
			}
			conferidos++
			arquivo, erro := parser.ParseFile(token.NewFileSet(), caminho, nil, parser.ImportsOnly)
			if erro != nil {
				return erro
			}
			for _, importacao := range arquivo.Imports {
				nome, _ := strconv.Unquote(importacao.Path.Value)
				interno, ehInterno := strings.CutPrefix(nome, modulo)
				externa := !ehInterno && strings.Contains(strings.Split(nome, "/")[0], ".")
				if externa || slices.Contains(proibidasDaLinguagem, nome) || ehInterno && !slices.Contains(permitidas, strings.Split(interno, "/")[0]) {
					t.Errorf("%s não pode importar %s", caminho, nome)
				}
			}
			return nil
		})
		if erro != nil || conferidos == 0 {
			t.Errorf("%s: %d arquivos conferidos, erro %v", camada, conferidos, erro)
		}
	}
}
