// Package configuracao lê as variáveis de ambiente do programa.
package configuracao

import (
	"bufio"
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"strconv"
	"strings"
)

type Ambiente string

const (
	Desenvolvimento Ambiente = "desenvolvimento"
	Teste           Ambiente = "teste"
	Producao        Ambiente = "producao"
)

type Configuracao struct {
	Ambiente          Ambiente
	Porta             int
	ServicosSimulados bool
	PastaDoSite       string
	// EnderecoDaLoja vai nos links do Google, das prévias e dos e-mails.
	EnderecoDaLoja string
	// PastaDeEmails recebe os e-mails simulados.
	PastaDeEmails string
	// PastaDeFotos recebe as fotos enviadas no painel. Precisa entrar na cópia de segurança.
	PastaDeFotos string
	// PastaDeNotas recebe os PDFs das notas fiscais, que têm CPF. Também entra na cópia de segurança.
	PastaDeNotas string
	// Banco tem a senha: nunca pode ir para o registro.
	Banco string
}

// Carregar recebe a função de leitura para os testes não mexerem no ambiente real.
func Carregar(ler func(string) string) (Configuracao, error) {
	var erros []error
	configuracao := Configuracao{
		Ambiente:      Ambiente(valorOu(ler("ECRAFT_AMBIENTE"), string(Desenvolvimento))),
		PastaDoSite:   valorOu(ler("ECRAFT_SITE"), "../frontend/dist"),
		PastaDeEmails: valorOu(ler("ECRAFT_PASTA_EMAILS"), "../.emails"),
		PastaDeFotos:  valorOu(ler("ECRAFT_PASTA_FOTOS"), "../.fotos"),
		PastaDeNotas:  valorOu(ler("ECRAFT_PASTA_NOTAS"), "../.notas"),
		Banco:         strings.TrimSpace(ler("ECRAFT_BANCO")),
	}
	if configuracao.Banco == "" {
		erros = append(erros, errors.New("ECRAFT_BANCO: falta o endereço do MySQL (no seu computador, rode node banco.mjs iniciar)"))
	}

	switch configuracao.Ambiente {
	case Desenvolvimento, Teste, Producao:
	default:
		erros = append(erros, fmt.Errorf("ECRAFT_AMBIENTE: %q não existe, use desenvolvimento, teste ou producao", configuracao.Ambiente))
	}

	porta, erro := strconv.Atoi(valorOu(ler("ECRAFT_PORTA"), "8080"))
	if erro != nil || porta < 1 || porta > 65535 {
		erros = append(erros, errors.New("ECRAFT_PORTA: use um número de 1 a 65535"))
	}
	configuracao.Porta = porta

	emProducao := configuracao.Ambiente == Producao
	configuracao.EnderecoDaLoja = strings.TrimSuffix(strings.TrimSpace(ler("ECRAFT_ENDERECO")), "/")
	if configuracao.EnderecoDaLoja == "" && !emProducao {
		configuracao.EnderecoDaLoja = fmt.Sprintf("http://127.0.0.1:%d", porta)
	}
	if endereco, erro := url.Parse(configuracao.EnderecoDaLoja); erro != nil || endereco.Host == "" || endereco.Path != "" || endereco.Scheme != "https" && (emProducao || endereco.Scheme != "http") {
		erros = append(erros, errors.New("ECRAFT_ENDERECO: use o endereço da loja, como https://lojaecraft.com"))
	}
	simulados, erro := strconv.ParseBool(valorOu(ler("ECRAFT_SERVICOS_SIMULADOS"), strconv.FormatBool(!emProducao)))
	if erro != nil {
		erros = append(erros, errors.New("ECRAFT_SERVICOS_SIMULADOS: use true ou false"))
	}
	configuracao.ServicosSimulados = simulados
	if emProducao && simulados {
		erros = append(erros, errors.New("ECRAFT_SERVICOS_SIMULADOS: serviços simulados são proibidos em producao"))
	}

	if len(erros) > 0 {
		return Configuracao{}, errors.Join(erros...)
	}
	return configuracao, nil
}

// Endereco só aceita conexões do próprio computador fora de produção.
func (configuracao Configuracao) Endereco() string {
	if configuracao.Ambiente == Producao {
		return fmt.Sprintf(":%d", configuracao.Porta)
	}
	return fmt.Sprintf("127.0.0.1:%d", configuracao.Porta)
}

// CarregarArquivo lê um .env, se existir. O que já está no ambiente tem preferência.
func CarregarArquivo(caminho string) error {
	arquivo, erro := os.Open(caminho)
	if errors.Is(erro, fs.ErrNotExist) {
		return nil
	}
	if erro != nil {
		return erro
	}
	defer arquivo.Close()

	leitor := bufio.NewScanner(arquivo)
	for numero := 1; leitor.Scan(); numero++ {
		linha := strings.TrimSpace(strings.TrimPrefix(leitor.Text(), "\ufeff"))
		if linha == "" || strings.HasPrefix(linha, "#") {
			continue
		}
		nome, valor, achou := strings.Cut(linha, "=")
		if !achou {
			// O conteúdo da linha não entra na mensagem: pode ser um segredo.
			return fmt.Errorf("%s, linha %d: falta o sinal de igual", caminho, numero)
		}
		nome = strings.TrimSpace(nome)
		if _, existe := os.LookupEnv(nome); existe {
			continue
		}
		if erro := os.Setenv(nome, strings.TrimSpace(valor)); erro != nil {
			return erro
		}
	}
	return leitor.Err()
}

func valorOu(valor, padrao string) string {
	if valor = strings.TrimSpace(valor); valor == "" {
		return padrao
	}
	return valor
}
