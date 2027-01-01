package service

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	_ "image/png" // só para saber abrir
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"

	contratos "ecraft/backend/application/service"
)

const (
	larguraGrande  = 1200
	larguraPequena = 400
	// Um arquivo pequeno pode abrir uma imagem gigante e acabar com a memória do servidor.
	pontosMaximos    = 25_000_000
	qualidadeDoJPEG  = 84
	naoEhFoto        = "Este arquivo não é uma foto que a loja consegue abrir. Use JPG ou PNG."
	pastaPequenas    = "pequenas"
	pastaDasPrevias  = "previa"
	letrasNoNomeFoto = 32
)

// FotoLocalService guarda as fotos numa pasta deste computador, com as cópias menores ao lado.
type FotoLocalService struct {
	Pasta string
	// Site tem as fotos que já vêm com a loja.
	Site fs.FS
	// Abrir uma foto grande gasta muita memória. Vai uma de cada vez.
	vez sync.Mutex
}

// Guardar grava uma imagem nova, feita aqui: nada do arquivo original vai para o site, nem
// a localização que o celular põe na foto. O nome vem do conteúdo, e o do arquivo enviado é ignorado.
func (service *FotoLocalService) Guardar(contexto context.Context, conteudo []byte) (string, error) {
	medidas, tipo, erro := image.DecodeConfig(bytes.NewReader(conteudo))
	if erro != nil || tipo != "jpeg" && tipo != "png" || medidas.Width < 1 || medidas.Height < 1 {
		return "", contratos.NovoFotoRecusada(naoEhFoto)
	}
	if medidas.Width > pontosMaximos/medidas.Height {
		return "", contratos.NovoFotoRecusada("Esta foto é grande demais. Diminua o tamanho e envie de novo.")
	}
	service.vez.Lock()
	defer service.vez.Unlock()
	original, _, erro := image.Decode(bytes.NewReader(conteudo))
	if erro != nil {
		return "", contratos.NovoFotoRecusada(naoEhFoto)
	}
	if erro := contexto.Err(); erro != nil {
		return "", erro
	}
	aberta := sobreBranco(original)
	grande, erro := emJPEG(diminuir(aberta, larguraGrande))
	if erro != nil {
		return "", erro
	}
	pequena, erro := emJPEG(diminuir(aberta, larguraPequena))
	if erro != nil {
		return "", erro
	}
	soma := sha256.Sum256(grande)
	nome := hex.EncodeToString(soma[:])[:letrasNoNomeFoto] + ".jpg"
	// A grande vem por último: se ela existe, as cópias também existem.
	for _, copia := range []struct {
		pasta    string
		conteudo []byte
	}{{pastaPequenas, pequena}, {pastaDasPrevias, grande}, {"", grande}} {
		if erro := gravarInteiro(filepath.Join(service.Pasta, copia.pasta), nome, copia.conteudo, 0o755, 0o644); erro != nil {
			return "", erro
		}
	}
	return nome, nil
}

func (service *FotoLocalService) Existe(arquivo string) bool {
	if !filepath.IsLocal(arquivo) || strings.ContainsAny(arquivo, `/\:`) {
		return false
	}
	if dados, erro := os.Stat(filepath.Join(service.Pasta, arquivo)); erro == nil && dados.Mode().IsRegular() {
		return true
	}
	dados, erro := fs.Stat(service.Site, "fotos/"+arquivo)
	return erro == nil && dados.Mode().IsRegular()
}

// gravarInteiro usa outro nome até terminar, para ninguém ver uma foto pela metade.
func gravarInteiro(pasta, nome string, conteudo []byte, permissaoDaPasta, permissao fs.FileMode) error {
	if erro := os.MkdirAll(pasta, permissaoDaPasta); erro != nil {
		return erro
	}
	parcial, erro := os.CreateTemp(pasta, "parcial-*")
	if erro != nil {
		return erro
	}
	defer os.Remove(parcial.Name())
	_, erro = parcial.Write(conteudo)
	if fechar := parcial.Close(); erro == nil {
		erro = fechar
	}
	if erro != nil {
		return erro
	}
	if erro := os.Chmod(parcial.Name(), permissao); erro != nil {
		return erro
	}
	return os.Rename(parcial.Name(), filepath.Join(pasta, nome))
}

func emJPEG(foto image.Image) ([]byte, error) {
	var saida bytes.Buffer
	erro := jpeg.Encode(&saida, foto, &jpeg.Options{Quality: qualidadeDoJPEG})
	return saida.Bytes(), erro
}

// sobreBranco tira a transparência, que o JPEG mostraria preta.
func sobreBranco(original image.Image) *image.RGBA {
	limites := original.Bounds()
	nova := image.NewRGBA(image.Rect(0, 0, limites.Dx(), limites.Dy()))
	draw.Draw(nova, nova.Bounds(), image.NewUniform(color.White), image.Point{}, draw.Src)
	draw.Draw(nova, nova.Bounds(), original, limites.Min, draw.Over)
	return nova
}

// diminuir tira a média dos pontos que viram um só. Uma foto que já é pequena não aumenta.
func diminuir(original *image.RGBA, largura int) *image.RGBA {
	larguraAntes, alturaAntes := original.Rect.Dx(), original.Rect.Dy()
	if larguraAntes <= largura {
		return original
	}
	altura := max(1, alturaAntes*largura/larguraAntes)
	nova := image.NewRGBA(image.Rect(0, 0, largura, altura))
	for y := range altura {
		deY, ateY := y*alturaAntes/altura, max(y*alturaAntes/altura+1, (y+1)*alturaAntes/altura)
		for x := range largura {
			deX, ateX := x*larguraAntes/largura, (x+1)*larguraAntes/largura
			var soma [3]int
			for linha := deY; linha < ateY; linha++ {
				inicio := linha * original.Stride
				for ponto := inicio + deX*4; ponto < inicio+ateX*4; ponto += 4 {
					soma[0] += int(original.Pix[ponto])
					soma[1] += int(original.Pix[ponto+1])
					soma[2] += int(original.Pix[ponto+2])
				}
			}
			pontos, destino := (ateY-deY)*(ateX-deX), y*nova.Stride+x*4
			for cor, valor := range soma {
				nova.Pix[destino+cor] = uint8((valor + pontos/2) / pontos)
			}
			nova.Pix[destino+3] = 255
		}
	}
	return nova
}
