package configuracao

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCarregar(t *testing.T) {
	casos := []struct {
		nome      string
		variaveis map[string]string
		esperado  Configuracao
		erros     []string
	}{
		{"padrão de desenvolvimento", nil, Configuracao{Desenvolvimento, 8080, true, "../frontend/dist", "http://127.0.0.1:8080", "../.emails", "../.fotos", "../.notas", "mysql"}, nil},
		{"produção começa sem simuladores", map[string]string{"ECRAFT_AMBIENTE": "producao", "ECRAFT_PORTA": "80", "ECRAFT_SITE": "/site", "ECRAFT_ENDERECO": "https://lojaecraft.com/"}, Configuracao{Producao, 80, false, "/site", "https://lojaecraft.com", "../.emails", "../.fotos", "../.notas", "mysql"}, nil},
		{"produção sem endereço", map[string]string{"ECRAFT_AMBIENTE": "producao"}, Configuracao{}, []string{"ECRAFT_ENDERECO"}},
		{"produção só com https", map[string]string{"ECRAFT_AMBIENTE": "producao", "ECRAFT_ENDERECO": "http://lojaecraft.com"}, Configuracao{}, []string{"ECRAFT_ENDERECO"}},
		{"endereço com página", map[string]string{"ECRAFT_ENDERECO": "https://lojaecraft.com/loja"}, Configuracao{}, []string{"ECRAFT_ENDERECO"}},
		{"produção recusa simuladores", map[string]string{"ECRAFT_AMBIENTE": "producao", "ECRAFT_SERVICOS_SIMULADOS": "true"}, Configuracao{}, []string{"proibidos"}},
		{"ambiente desconhecido", map[string]string{"ECRAFT_AMBIENTE": "prod"}, Configuracao{}, []string{"ECRAFT_AMBIENTE"}},
		{"mostra todos os erros juntos", map[string]string{"ECRAFT_PORTA": "abc", "ECRAFT_SERVICOS_SIMULADOS": "talvez"}, Configuracao{}, []string{"ECRAFT_PORTA", "ECRAFT_SERVICOS_SIMULADOS"}},
		{"sem banco", map[string]string{"ECRAFT_BANCO": " "}, Configuracao{}, []string{"ECRAFT_BANCO"}},
		{"porta fora do limite", map[string]string{"ECRAFT_PORTA": "70000"}, Configuracao{}, []string{"ECRAFT_PORTA"}},
	}
	for _, caso := range casos {
		t.Run(caso.nome, func(t *testing.T) {
			obtido, erro := Carregar(func(nome string) string {
				if valor, existe := caso.variaveis[nome]; existe || nome != "ECRAFT_BANCO" {
					return valor
				}
				return "mysql"
			})
			if obtido != caso.esperado {
				t.Errorf("obtido %+v, esperado %+v", obtido, caso.esperado)
			}
			if (erro != nil) != (len(caso.erros) > 0) {
				t.Fatalf("erro inesperado: %v", erro)
			}
			for _, trecho := range caso.erros {
				if !strings.Contains(erro.Error(), trecho) {
					t.Errorf("faltou %q em %q", trecho, erro)
				}
			}
		})
	}
}

func TestEnderecoSoAbreParaForaEmProducao(t *testing.T) {
	if obtido := (Configuracao{Ambiente: Desenvolvimento, Porta: 8080}).Endereco(); obtido != "127.0.0.1:8080" {
		t.Error(obtido)
	}
	if obtido := (Configuracao{Ambiente: Producao, Porta: 80}).Endereco(); obtido != ":80" {
		t.Error(obtido)
	}
}

func TestCarregarArquivo(t *testing.T) {
	caminho := filepath.Join(t.TempDir(), ".env")
	gravar := func(conteudo string) {
		t.Helper()
		if erro := os.WriteFile(caminho, []byte(conteudo), 0o600); erro != nil {
			t.Fatal(erro)
		}
	}
	if erro := CarregarArquivo(caminho); erro != nil {
		t.Fatalf("arquivo ausente deveria ser aceito: %v", erro)
	}

	t.Setenv("ECRAFT_TESTE_FIXA", "do ambiente")
	t.Setenv("ECRAFT_TESTE_NOVA", "")
	os.Unsetenv("ECRAFT_TESTE_NOVA")
	gravar("\ufeff# comentário\r\n\r\nECRAFT_TESTE_FIXA=do arquivo\r\nECRAFT_TESTE_NOVA = a=b \r\n")
	if erro := CarregarArquivo(caminho); erro != nil {
		t.Fatal(erro)
	}
	if obtido := os.Getenv("ECRAFT_TESTE_FIXA"); obtido != "do ambiente" {
		t.Errorf("o ambiente perdeu a preferência: %q", obtido)
	}
	if obtido := os.Getenv("ECRAFT_TESTE_NOVA"); obtido != "a=b" {
		t.Errorf("valor lido: %q", obtido)
	}

	gravar("minha-senha-secreta")
	erro := CarregarArquivo(caminho)
	if erro == nil || strings.Contains(erro.Error(), "secreta") {
		t.Errorf("deveria falhar sem mostrar o conteúdo: %v", erro)
	}
}
