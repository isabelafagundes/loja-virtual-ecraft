package service

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"strings"

	"ecraft/backend/application/service"
	"ecraft/backend/domain/pedido"
)

// EtiquetaMockService imita o Melhor Envio. A etiqueta sai com o aviso de que não vale para postar.
type EtiquetaMockService struct {
	// ForaDoAr imita a transportadora sem responder. Só para testes.
	ForaDoAr bool
}

func (mock *EtiquetaMockService) Gerar(_ context.Context, dados pedido.Dados) (service.Etiqueta, error) {
	if mock.ForaDoAr {
		return service.Etiqueta{}, errors.New("a transportadora simulada está fora do ar")
	}
	return service.Etiqueta{ID: fmt.Sprintf("simulada-%d", dados.Numero), Rastreio: fmt.Sprintf("EXEMPLO%dBR", dados.Numero)}, nil
}

func (mock *EtiquetaMockService) Imprimir(_ context.Context, dados pedido.Dados) ([]byte, error) {
	if mock.ForaDoAr {
		return nil, errors.New("a transportadora simulada está fora do ar")
	}
	destino := dados.Destino
	rua := destino.Rua + ", " + destino.Numero
	if destino.Complemento != "" {
		rua += ", " + destino.Complemento
	}
	return montarPDF([]string{
		"ETIQUETA DE EXEMPLO", "Não vale para postar", "", dados.Entrega.Nome, "Rastreio: " + dados.Entrega.Rastreio, "", "Para:", dados.Comprador.Nome,
		rua, destino.Bairro, destino.Cidade + " - " + destino.Estado, "CEP " + destino.CEP[:min(5, len(destino.CEP))] + "-" + destino.CEP[min(5, len(destino.CEP)):], "", fmt.Sprintf("Pedido %d", dados.Numero),
	}), nil
}

// montarPDF escreve uma linha embaixo da outra, numa folha de 10 x 15 cm.
func montarPDF(linhas []string) []byte {
	var texto strings.Builder
	texto.WriteString("BT /F1 12 Tf 18 TL 20 395 Td\n")
	for _, linha := range linhas {
		// Uma linha longa continua embaixo.
		for letras := []rune(linha); ; letras = letras[42:] {
			fim := min(42, len(letras))
			texto.WriteString("(" + emTextoDePDF(letras[:fim]) + ") Tj T*\n")
			if len(letras) <= 42 {
				break
			}
		}
	}
	texto.WriteString("ET")
	partes := []string{
		"<< /Type /Catalog /Pages 2 0 R >>",
		"<< /Type /Pages /Kids [3 0 R] /Count 1 >>",
		"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 283 425] /Resources << /Font << /F1 4 0 R >> >> /Contents 5 0 R >>",
		"<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica /Encoding /WinAnsiEncoding >>",
		fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", texto.Len(), texto.String()),
	}
	var arquivo bytes.Buffer
	arquivo.WriteString("%PDF-1.4\n")
	indice := fmt.Sprintf("xref\n0 %d\n0000000000 65535 f \n", len(partes)+1)
	for posicao, parte := range partes {
		indice += fmt.Sprintf("%010d 00000 n \n", arquivo.Len())
		fmt.Fprintf(&arquivo, "%d 0 obj\n%s\nendobj\n", posicao+1, parte)
	}
	inicio := arquivo.Len()
	fmt.Fprintf(&arquivo, "%strailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", indice, len(partes)+1, inicio)
	return arquivo.Bytes()
}

// emTextoDePDF usa códigos no lugar de acentos e parênteses.
func emTextoDePDF(letras []rune) string {
	var saida strings.Builder
	for _, letra := range letras {
		switch {
		case letra == '(' || letra == ')' || letra == '\\' || letra > 126 && letra < 256:
			fmt.Fprintf(&saida, "\\%03o", letra)
		case letra < 32 || letra > 255:
			saida.WriteByte('?')
		default:
			saida.WriteRune(letra)
		}
	}
	return saida.String()
}
