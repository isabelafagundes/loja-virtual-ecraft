package mensagem

import (
	"errors"
	"strings"
	"testing"
	"time"

	"ecraft/backend/domain"
)

var agora = time.Date(2026, 12, 31, 12, 0, 0, 0, time.UTC)

func valida() Dados {
	return Dados{Nome: " Maria \n Exemplo ", Email: "Maria@Exemplo.com", Telefone: "(11) 90000-0000", Assunto: "troca", Pedido: 1001, Texto: " Quero trocar.\r\nObrigada ", ID: 9, Responsavel: "x", RespondidaEm: agora}
}

func TestCriarLimpaEIgnoraOQueNaoEDaPessoa(t *testing.T) {
	criada, erro := CriarMensagem(valida(), agora)
	if erro != nil {
		t.Fatal(erro)
	}
	esperada := Dados{Nome: "Maria Exemplo", Email: "maria@exemplo.com", Telefone: "11900000000", Assunto: "troca", Pedido: 1001, Texto: "Quero trocar.\nObrigada", CriadaEm: agora}
	if criada.Dados() != esperada {
		t.Errorf("%+v", criada.Dados())
	}
}

func TestCriarRecusa(t *testing.T) {
	for nome, caso := range map[string]struct {
		campo string
		mudar func(*Dados)
	}{
		"sem nome":         {"nome", func(d *Dados) { d.Nome = " " }},
		"nome longo":       {"nome", func(d *Dados) { d.Nome = strings.Repeat("a", 121) }},
		"e-mail":           {"email", func(d *Dados) { d.Email = "maria" }},
		"telefone":         {"telefone", func(d *Dados) { d.Telefone = "123" }},
		"assunto":          {"assunto", func(d *Dados) { d.Assunto = "golpe" }},
		"pedido negativo":  {"pedido", func(d *Dados) { d.Pedido = -1 }},
		"sem texto":        {"texto", func(d *Dados) { d.Texto = " \n" }},
		"texto longo":      {"texto", func(d *Dados) { d.Texto = strings.Repeat("é", 3001) }},
		"letra de sistema": {"texto", func(d *Dados) { d.Texto = "oi\x00" }},
	} {
		dados := valida()
		caso.mudar(&dados)
		_, erro := CriarMensagem(dados, agora)
		var falha interface{ Campo() string }
		if !errors.As(erro, &falha) || falha.Campo() != caso.campo {
			t.Errorf("%s: %v", nome, erro)
		}
	}
	dados := valida()
	dados.Telefone, dados.Pedido, dados.Texto = "", 0, strings.Repeat("é", 3000)
	if _, erro := CriarMensagem(dados, agora); erro != nil {
		t.Error("telefone e pedido são opcionais:", erro)
	}
}

func TestMarcarEDesmarcar(t *testing.T) {
	item := CarregarMensagem(Dados{ID: 1})
	item.Marcar(true, "Ana", agora)
	if item.Dados().Responsavel != "Ana" || !item.Dados().RespondidaEm.Equal(agora) {
		t.Error(item.Dados())
	}
	item.Marcar(false, "Ana", agora)
	if item.Dados().Responsavel != "" || !item.Dados().RespondidaEm.IsZero() {
		t.Error(item.Dados())
	}
}

func TestAvisoNaoLevaOTextoDaPessoa(t *testing.T) {
	aviso := EscreverAviso("loja@exemplo.com", 2, "https://loja")
	if aviso.Assunto != "Chegaram mensagens na loja" || aviso.Botao.Endereco != "https://loja/painel/mensagens" {
		t.Errorf("%+v", aviso)
	}
}

var _ domain.ErroDominio = NovaMensagemNaoEncontrada()
