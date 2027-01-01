package repo

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"ecraft/backend/domain/configuracao"
)

type ConfiguracaoMySQLRepo struct{ banco *sql.DB }

func NovoConfiguracaoMySQLRepo(banco *sql.DB) *ConfiguracaoMySQLRepo {
	return &ConfiguracaoMySQLRepo{banco: banco}
}

func (repo *ConfiguracaoMySQLRepo) Obter(contexto context.Context) (*configuracao.Configuracao, error) {
	var dados configuracao.Dados
	var estados, formas string
	var pix, boleto int64
	erro := repo.banco.QueryRowContext(contexto, `SELECT frete_gratis_minimo_centavos, frete_gratis_estados, parcelamento_minimo_centavos,
		parcelas_maximas, reserva_pix_segundos, reserva_boleto_segundos, dias_para_postar, estoque_baixo, frete_gratis_servico, formas FROM configuracao WHERE id = 1`).
		Scan(&dados.FreteGratisMinimo, &estados, &dados.ParcelamentoMinimo, &dados.ParcelasMaximas, &pix, &boleto, &dados.DiasParaPostar, &dados.EstoqueBaixo, &dados.FreteGratisServico, &formas)
	if errors.Is(erro, sql.ErrNoRows) {
		return configuracao.Padrao(), nil
	}
	if erro != nil {
		return nil, erro
	}
	dados.FreteGratisEstados, dados.Formas = separar(estados), separar(formas)
	dados.ReservaPix, dados.ReservaBoleto = time.Duration(pix)*time.Second, time.Duration(boleto)*time.Second
	return configuracao.CarregarConfiguracao(dados), nil
}

func (repo *ConfiguracaoMySQLRepo) Salvar(contexto context.Context, nova *configuracao.Configuracao) error {
	dados := nova.Dados()
	_, erro := repo.banco.ExecContext(contexto, `REPLACE INTO configuracao (id, frete_gratis_minimo_centavos, frete_gratis_estados,
		parcelamento_minimo_centavos, parcelas_maximas, reserva_pix_segundos, reserva_boleto_segundos, dias_para_postar, estoque_baixo, frete_gratis_servico, formas)
		VALUES (1, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		dados.FreteGratisMinimo, strings.Join(dados.FreteGratisEstados, ","), dados.ParcelamentoMinimo, dados.ParcelasMaximas,
		int64(dados.ReservaPix/time.Second), int64(dados.ReservaBoleto/time.Second), dados.DiasParaPostar, dados.EstoqueBaixo, dados.FreteGratisServico, strings.Join(dados.Formas, ","))
	return erro
}

// separar devolve nada para texto vazio. Nos estados, vale o Brasil todo.
func separar(texto string) []string {
	if texto == "" {
		return nil
	}
	return strings.Split(texto, ",")
}
