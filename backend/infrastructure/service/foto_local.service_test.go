package service

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"hash/crc32"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	contratos "ecraft/backend/application/service"
)

func pngDeTeste(t *testing.T, largura, altura int, cor color.Color) []byte {
	t.Helper()
	foto := image.NewNRGBA(image.Rect(0, 0, largura, altura))
	for y := range altura {
		for x := range largura {
			foto.Set(x, y, cor)
		}
	}
	var saida bytes.Buffer
	if erro := png.Encode(&saida, foto); erro != nil {
		t.Fatal(erro)
	}
	return saida.Bytes()
}

func TestGuardarFoto(t *testing.T) {
	fotos := &FotoLocalService{Pasta: filepath.Join(t.TempDir(), "fotos"), Site: fstest.MapFS{"fotos/da-loja.webp": {Data: []byte("x")}, "index.html": {Data: []byte("x")}}}
	conteudo := pngDeTeste(t, 2400, 1000, color.NRGBA{R: 200, G: 40, B: 10, A: 255})
	nome, erro := fotos.Guardar(context.Background(), conteudo)
	if erro != nil {
		t.Fatal(erro)
	}
	if repetido, erro := fotos.Guardar(context.Background(), conteudo); erro != nil || repetido != nome {
		t.Errorf("a mesma foto ganhou outro nome: %s, %v", repetido, erro)
	}
	for pasta, esperado := range map[string]image.Point{"": {X: 1200, Y: 500}, "pequenas": {X: 400, Y: 166}, "previa": {X: 1200, Y: 500}} {
		arquivo, erro := os.Open(filepath.Join(fotos.Pasta, pasta, nome))
		if erro != nil {
			t.Fatal(erro)
		}
		aberta, erro := jpeg.Decode(arquivo)
		arquivo.Close()
		if erro != nil || aberta.Bounds().Size() != esperado {
			t.Fatalf("%s: %v, %v", pasta, aberta.Bounds(), erro)
		}
		if vermelho, verde, _, _ := aberta.At(50, 50).RGBA(); vermelho>>8 < 190 || verde>>8 > 50 {
			t.Errorf("%s: a cor mudou", pasta)
		}
	}
	if sobras, _ := filepath.Glob(filepath.Join(fotos.Pasta, "*", "parcial-*")); len(sobras) > 0 {
		t.Error(sobras)
	}
	for arquivo, existe := range map[string]bool{nome: true, "da-loja.webp": true, "outra.jpg": false, "../index.html": false, `..\index.html`: false, `pequenas\x`: false, "pequenas": false, "": false} {
		if fotos.Existe(arquivo) != existe {
			t.Errorf("%q", arquivo)
		}
	}
}

func TestTransparenteViraBranco(t *testing.T) {
	aberta, _ := png.Decode(bytes.NewReader(pngDeTeste(t, 10, 10, color.NRGBA{})))
	if vermelho, _, _, _ := diminuir(sobreBranco(aberta), 5).At(2, 2).RGBA(); vermelho>>8 != 255 {
		t.Error("o fundo não ficou branco")
	}
}

func TestRecusaOQueNaoEFoto(t *testing.T) {
	fotos := &FotoLocalService{Pasta: filepath.Join(t.TempDir(), "fotos"), Site: fstest.MapFS{}}
	inteira := pngDeTeste(t, 50, 50, color.Black)
	// Só o cabeçalho diz que ela é enorme.
	gigante := bytes.Clone(inteira)
	binary.BigEndian.PutUint32(gigante[16:], 60_000)
	binary.BigEndian.PutUint32(gigante[20:], 60_000)
	binary.BigEndian.PutUint32(gigante[29:], crc32.ChecksumIEEE(gigante[12:29]))
	for nome, caso := range map[string]struct {
		conteudo []byte
		trecho   string
	}{
		"vazio": {nil, "não é uma foto"}, "página": {[]byte("<html><script>"), "não é uma foto"}, "desenho com código": {[]byte("<svg onload=alert(1)>"), "não é uma foto"},
		"gif": {[]byte("GIF89a\x01\x00\x01\x00"), "não é uma foto"}, "cortada": {inteira[:60], "não é uma foto"}, "gigante": {gigante, "grande demais"},
	} {
		_, erro := fotos.Guardar(context.Background(), caso.conteudo)
		if !errors.As(erro, new(contratos.FotoRecusada)) || !strings.Contains(erro.Error(), caso.trecho) {
			t.Errorf("%s: %v", nome, erro)
		}
	}
	if _, erro := os.Stat(fotos.Pasta); !os.IsNotExist(erro) {
		t.Error("gravou algo recusado")
	}
}
