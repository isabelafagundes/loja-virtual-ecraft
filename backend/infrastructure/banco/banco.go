// Package banco abre a conexão com o MySQL e cuida das transações.
package banco

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/go-sql-driver/mysql"
)

const (
	erroChaveRepetida   = 1062
	erroEsperaDaTrava   = 1205
	erroTravasCruzadas  = 1213
	tentativasTransacao = 4
)

// Abrir recebe "usuario:senha@tcp(endereco:porta)/banco".
func Abrir(contexto context.Context, conexao string) (*sql.DB, error) {
	ajustes, erro := mysql.ParseDSN(conexao)
	if erro != nil {
		// O erro original pode repetir a senha.
		return nil, errors.New("ECRAFT_BANCO: use o formato usuario:senha@tcp(endereco:porta)/banco")
	}
	ajustes.ParseTime, ajustes.Loc, ajustes.Collation = true, time.UTC, "utf8mb4_0900_ai_ci"
	ajustes.Timeout = 5 * time.Second
	if ajustes.Params == nil {
		ajustes.Params = map[string]string{}
	}
	ajustes.Params["time_zone"] = "'+00:00'"
	// Sem o modo estrito, o MySQL corta textos grandes em silêncio.
	ajustes.Params["sql_mode"] = "'STRICT_ALL_TABLES,NO_ZERO_DATE,NO_ZERO_IN_DATE,ONLY_FULL_GROUP_BY,ERROR_FOR_DIVISION_BY_ZERO'"

	conector, erro := mysql.NewConnector(ajustes)
	if erro != nil {
		return nil, errors.New("ECRAFT_BANCO: configuração da conexão inválida")
	}
	banco := sql.OpenDB(conector)
	banco.SetMaxOpenConns(20)
	banco.SetMaxIdleConns(10)
	banco.SetConnMaxLifetime(3 * time.Minute)

	limite, cancelar := context.WithTimeout(contexto, 10*time.Second)
	defer cancelar()
	if erro := banco.PingContext(limite); erro != nil {
		banco.Close()
		return nil, fmt.Errorf("não consegui falar com o MySQL: %w", erro)
	}
	return banco, nil
}

// Transacao grava tudo ou nada. Se o MySQL cancelar por causa de outra gravação
// ao mesmo tempo, tenta de novo: por isso a função pode rodar mais de uma vez.
func Transacao(contexto context.Context, banco *sql.DB, executar func(*sql.Tx) error) error {
	var erro error
	for tentativa := range tentativasTransacao {
		if erro = umaTransacao(contexto, banco, executar); !temCodigo(erro, erroTravasCruzadas, erroEsperaDaTrava) {
			return erro
		}
		select {
		case <-contexto.Done():
			return contexto.Err()
		case <-time.After(time.Duration(tentativa+1) * 20 * time.Millisecond):
		}
	}
	return erro
}

func umaTransacao(contexto context.Context, banco *sql.DB, executar func(*sql.Tx) error) error {
	// ReadCommitted lê sempre o último valor gravado, inclusive depois de esperar uma trava.
	transacao, erro := banco.BeginTx(contexto, &sql.TxOptions{Isolation: sql.LevelReadCommitted})
	if erro != nil {
		return erro
	}
	defer transacao.Rollback() // sem efeito depois do Commit
	if erro := executar(transacao); erro != nil {
		return erro
	}
	return transacao.Commit()
}

func ChaveRepetida(erro error) bool { return temCodigo(erro, erroChaveRepetida) }

func temCodigo(erro error, codigos ...uint16) bool {
	var erroMySQL *mysql.MySQLError
	if !errors.As(erro, &erroMySQL) {
		return false
	}
	for _, codigo := range codigos {
		if erroMySQL.Number == codigo {
			return true
		}
	}
	return false
}
