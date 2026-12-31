package repo

import (
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/go-sql-driver/mysql"
)

func TestConversoes(t *testing.T) {
	if separarEstados("") != nil || len(separarEstados("SP,MG")) != 2 {
		t.Error("estados do frete grátis")
	}
	if dataOuNulo(time.Time{}).Valid || !dataOuNulo(time.Unix(1, 0)).Valid {
		t.Error("data nunca preenchida deve virar NULL")
	}
	if interrogacoes(0) != "" || interrogacoes(1) != "?" || interrogacoes(3) != "?, ?, ?" {
		t.Error("interrogações")
	}
	if obtido := semCuringas.Replace("50%_!"); obtido != "50!%!_!!" {
		t.Errorf("curingas: %s", obtido)
	}
}

func TestValorRepetido(t *testing.T) {
	repetido := fmt.Errorf("salvar: %w", &mysql.MySQLError{Number: 1062, Message: "Duplicate entry 'ST-1'x' for key 'produto.codigo_unico'"})
	if obtido := valorRepetido(repetido); obtido != "ST-1'x" {
		t.Errorf("%q", obtido)
	}
	if obtido := valorRepetido(errors.New("outra coisa")); obtido != "informado" {
		t.Errorf("%q", obtido)
	}
}
