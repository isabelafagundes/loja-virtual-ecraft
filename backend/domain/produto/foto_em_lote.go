package produto

import (
	"regexp"
	"strconv"
	"strings"
)

// O número vem depois de um traço baixo, ou entre parênteses, como o Windows escreve nas cópias.
var finalDaFoto = regexp.MustCompile(`^(.+?)(?:_(\d{1,3})| ?\((\d{1,3})\))$`)

// CodigoDaFoto lê o nome do arquivo: ST-001.jpg é a primeira foto do ST-001, e ST-001_2.jpg, a segunda.
// Se o código termina em número com traço baixo, vale o nome inteiro. Devolve vazio se nenhum produto tem esse código.
func CodigoDaFoto(arquivo string, existe func(codigo string) bool) (codigo string, posicao int) {
	nome := arquivo
	if ponto := strings.LastIndex(nome, "."); ponto > 0 {
		nome = nome[:ponto]
	}
	nome = strings.TrimSpace(nome)
	if existe(nome) {
		return nome, 1
	}
	if partes := finalDaFoto.FindStringSubmatch(nome); partes != nil && existe(partes[1]) {
		posicao, _ = strconv.Atoi(partes[2] + partes[3])
		return partes[1], posicao
	}
	return "", 0
}

// JuntarFotos põe as novas no fim, sem repetir a que já está.
func (produto *Produto) JuntarFotos(novas []string) error {
	dados := produto.Dados()
	for _, arquivo := range novas {
		repetida := false
		for _, foto := range dados.Fotos {
			repetida = repetida || foto.Arquivo == arquivo
		}
		if !repetida {
			dados.Fotos = append(dados.Fotos, Foto{Arquivo: arquivo, Descricao: dados.Nome})
		}
	}
	return produto.Editar(dados)
}
