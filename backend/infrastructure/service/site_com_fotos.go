package service

import (
	"io/fs"
	"os"
	"strings"
)

// SiteComFotos junta o site compilado e a pasta das fotos enviadas pela família.
type SiteComFotos struct {
	Site  fs.FS
	Pasta string
}

func (site SiteComFotos) Open(nome string) (fs.File, error) {
	if foto, ehFoto := strings.CutPrefix(nome, "fotos/"); ehFoto {
		if arquivo, erro := os.DirFS(site.Pasta).Open(foto); erro == nil {
			return arquivo, nil
		}
	}
	return site.Site.Open(nome)
}
