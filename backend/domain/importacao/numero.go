package importacao

import (
	"regexp"
	"strconv"
	"strings"
)

var (
	numeroBrasileiro = regexp.MustCompile(`^(\d{1,3}(?:\.\d{3})+|\d+)(?:,(\d+))?$`)
	numeroComPonto   = regexp.MustCompile(`^(\d+)\.(\d{1,2})$`)
	// O Excel troca um código comprido por 7,89E+12 e perde o fim dele.
	numeroEncurtado = regexp.MustCompile(`^\d[.,]\d+E\+\d+$`)
)

// lerNumero transforma "1.234,5" em 123450, com duas casas.
func lerNumero(texto string, casas int) (int, bool) {
	limpo := strings.ReplaceAll(strings.ReplaceAll(texto, "R$", ""), " ", "")
	partes := numeroBrasileiro.FindStringSubmatch(limpo)
	if partes == nil {
		partes = numeroComPonto.FindStringSubmatch(limpo)
	}
	if partes == nil {
		return 0, false
	}
	decimais := strings.TrimRight(partes[2], "0")
	if len(decimais) > casas {
		return 0, false
	}
	valor, erro := strconv.ParseInt(strings.ReplaceAll(partes[1], ".", "")+decimais+strings.Repeat("0", casas-len(decimais)), 10, 32)
	if erro != nil {
		return 0, false
	}
	return int(valor), true
}
