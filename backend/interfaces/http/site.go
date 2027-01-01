package http

import (
	"bytes"
	"compress/gzip"
	"encoding/xml"
	"html/template"
	"io/fs"
	"log/slog"
	"net/http"
	"net/url"
	"path"
	"regexp"
	"strings"
	"sync"

	"ecraft/backend/application/component"
	"ecraft/backend/domain/vitrine"
)

type entrega struct {
	site    fs.FS
	vitrine *component.VitrineComponent
	// endereco é o da loja na internet, sem barra no fim.
	endereco string
	// compactados guarda cada arquivo já compactado, pelo nome.
	compactados *sync.Map
}

func registrarSite(rotas *http.ServeMux, opcoes Opcoes) {
	entrega := entrega{opcoes.Site, opcoes.Vitrine, strings.TrimSuffix(opcoes.EnderecoDaLoja, "/"), new(sync.Map)}
	rotas.HandleFunc("GET /robots.txt", entrega.robos)
	rotas.HandleFunc("GET /sitemap.xml", entrega.mapa)
	rotas.Handle("/", entrega)
}

// fotoEnviada tem o nome tirado do conteúdo.
var fotoEnviada = regexp.MustCompile(`^fotos/(pequenas/|previa/)?[0-9a-f]{32}\.jpg$`)

// tipoCompactavel traz só o código do site. Fotos e letras já são compactadas.
var tipoCompactavel = map[string]string{".js": "text/javascript; charset=utf-8", ".css": "text/css; charset=utf-8"}

// compactar diminui o arquivo uma vez só: o nome muda quando o conteúdo muda.
func (entrega entrega) compactar(nome string) ([]byte, error) {
	if pronto, existe := entrega.compactados.Load(nome); existe {
		return pronto.([]byte), nil
	}
	conteudo, erro := fs.ReadFile(entrega.site, nome)
	if erro != nil {
		return nil, erro
	}
	var saida bytes.Buffer
	compactador, erro := gzip.NewWriterLevel(&saida, gzip.BestCompression)
	if erro != nil {
		return nil, erro
	}
	if _, erro := compactador.Write(conteudo); erro != nil {
		return nil, erro
	}
	if erro := compactador.Close(); erro != nil {
		return nil, erro
	}
	entrega.compactados.Store(nome, saida.Bytes())
	return saida.Bytes(), nil
}

// ServeHTTP devolve os arquivos do React. Endereço que não é arquivo recebe o
// index.html, com o título e a descrição da página já escritos.
func (entrega entrega) ServeHTTP(resposta http.ResponseWriter, requisicao *http.Request) {
	if requisicao.Method != http.MethodGet && requisicao.Method != http.MethodHead {
		resposta.Header().Set("Allow", "GET, HEAD")
		http.Error(resposta, "Operação não permitida.", http.StatusMethodNotAllowed)
		return
	}
	nome := strings.TrimPrefix(path.Clean(requisicao.URL.Path), "/")
	if nome != "index.html" && entrega.temArquivo(nome) {
		if strings.HasPrefix(nome, "assets/") || fotoEnviada.MatchString(nome) {
			// O nome muda quando o conteúdo muda, então pode ficar guardado.
			resposta.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		}
		if tipo, compactavel := tipoCompactavel[path.Ext(nome)]; compactavel && strings.HasPrefix(nome, "assets/") {
			resposta.Header().Set("Vary", "Accept-Encoding")
			if strings.Contains(requisicao.Header.Get("Accept-Encoding"), "gzip") {
				if menor, erro := entrega.compactar(nome); erro == nil {
					resposta.Header().Set("Content-Type", tipo)
					resposta.Header().Set("Content-Encoding", "gzip")
					_, _ = resposta.Write(menor)
					return
				}
			}
		}
		http.ServeFileFS(resposta, requisicao, entrega.site, nome)
		return
	}
	if pequena, ehPequena := strings.CutPrefix(nome, "fotos/pequenas/"); ehPequena && entrega.temArquivo("fotos/"+pequena) {
		http.ServeFileFS(resposta, requisicao, entrega.site, "fotos/"+pequena)
		return
	}
	if strings.HasPrefix(nome, "assets/") || strings.HasPrefix(nome, "fotos/") {
		http.NotFound(resposta, requisicao)
		return
	}
	modelo, erro := fs.ReadFile(entrega.site, "index.html")
	if erro != nil {
		http.Error(resposta, "O site ainda não foi compilado.", http.StatusServiceUnavailable)
		return
	}
	entrega.pagina(resposta, requisicao, modelo)
}

func (entrega entrega) temArquivo(nome string) bool {
	informacao, erro := fs.Stat(entrega.site, nome)
	return erro == nil && !informacao.IsDir()
}

func (entrega entrega) pagina(resposta http.ResponseWriter, requisicao *http.Request, modelo []byte) {
	status := http.StatusOK
	caminho := "/" + strings.Trim(requisicao.URL.Path, "/")
	if caminho == "/index.html" {
		caminho = "/"
	}
	pagina, existe, erro := entrega.vitrine.DescreverPagina(requisicao.Context(), caminho)
	switch {
	case erro != nil:
		// A tela abre e avisa a cliente. O 503 pede ao Google para voltar depois.
		slog.Error("a página ficou sem título", "erro", erro)
		status, pagina = http.StatusServiceUnavailable, vitrine.PaginaInterna()
	case !existe:
		status = http.StatusNotFound
	}
	var cabeca bytes.Buffer
	if erro := cabecaDaPagina.Execute(&cabeca, entrega.montarCabeca(pagina)); erro != nil {
		slog.Error("a página ficou sem título", "erro", erro)
	} else if inicio, fim := bytes.Index(modelo, []byte("<title>")), bytes.Index(modelo, []byte("</title>")); inicio >= 0 && fim > inicio {
		modelo = bytes.Join([][]byte{modelo[:inicio], cabeca.Bytes(), modelo[fim+len("</title>"):]}, nil)
	}
	resposta.Header().Set("Content-Type", "text/html; charset=utf-8")
	resposta.Header().Set("Cache-Control", "no-cache")
	resposta.WriteHeader(status)
	_, _ = resposta.Write(modelo)
}

type cabeca struct {
	vitrine.Pagina
	Endereco string
	Foto     string
	Dados    map[string]any
}

// O html/template escapa tudo, inclusive dentro do JSON: o nome de um produto nunca vira código.
var cabecaDaPagina = template.Must(template.New("cabeca").Parse(`<title>{{.Titulo}}</title>
    <meta name="description" content="{{.Descricao}}" />
{{- if .Endereco}}
    <link rel="canonical" href="{{.Endereco}}" />
    <meta property="og:url" content="{{.Endereco}}" />
{{- else}}
    <meta name="robots" content="noindex" />
{{- end}}
    <meta property="og:site_name" content="eCraft" />
    <meta property="og:locale" content="pt_BR" />
    <meta property="og:type" content="{{if .Ofertas}}product{{else}}website{{end}}" />
    <meta property="og:title" content="{{.Nome}}" />
    <meta property="og:description" content="{{.Descricao}}" />
{{- if .Foto}}
    <meta property="og:image" content="{{.Foto}}" />
    <meta name="twitter:card" content="summary_large_image" />
{{- end}}
{{- if .Dados}}
    <script type="application/ld+json">{{.Dados}}</script>
{{- end}}`))

func (entrega entrega) montarCabeca(pagina vitrine.Pagina) cabeca {
	montada := cabeca{Pagina: pagina}
	if pagina.Caminho == "" {
		return montada
	}
	montada.Endereco = entrega.endereco + pagina.Caminho
	foto := pagina.Foto
	if foto == "" {
		foto = "banner-pano-de-copa.webp"
	}
	montada.Foto = entrega.fotoDaPrevia(foto)
	if len(pagina.Ofertas) == 0 {
		return montada
	}
	ofertas := []map[string]any{}
	for _, oferta := range pagina.Ofertas {
		situacao := "https://schema.org/OutOfStock"
		if oferta.Disponivel {
			situacao = "https://schema.org/InStock"
		}
		ofertas = append(ofertas, map[string]any{"@type": "Offer", "sku": oferta.SKU, "price": oferta.Preco.Decimal(), "priceCurrency": "BRL",
			"availability": situacao, "itemCondition": "https://schema.org/NewCondition", "url": montada.Endereco})
	}
	montada.Dados = map[string]any{"@context": "https://schema.org", "@type": "Product", "name": pagina.Nome, "description": pagina.Descricao,
		"sku": pagina.Codigo, "image": []string{montada.Foto}, "offers": ofertas}
	if pagina.Marca != "" {
		montada.Dados["brand"] = map[string]any{"@type": "Brand", "name": pagina.Marca}
	}
	return montada
}

// fotoDaPrevia prefere a cópia em JPEG: nem todo aplicativo de conversa mostra WebP.
func (entrega entrega) fotoDaPrevia(arquivo string) string {
	previa := "previa/" + strings.TrimSuffix(arquivo, path.Ext(arquivo)) + ".jpg"
	if entrega.temArquivo("fotos/" + previa) {
		arquivo = previa
	}
	return entrega.endereco + (&url.URL{Path: "/fotos/" + arquivo}).EscapedPath()
}

func (entrega entrega) robos(resposta http.ResponseWriter, _ *http.Request) {
	resposta.Header().Set("Content-Type", "text/plain; charset=utf-8")
	// A API fica liberada: sem ela, o Google veria as páginas em branco.
	_, _ = resposta.Write([]byte("User-agent: *\nAllow: /\n\nSitemap: " + entrega.endereco + "/sitemap.xml\n"))
}

func (entrega entrega) mapa(resposta http.ResponseWriter, requisicao *http.Request) {
	type pagina struct {
		Endereco string `xml:"loc"`
	}
	mapa := struct {
		XMLName xml.Name `xml:"http://www.sitemaps.org/schemas/sitemap/0.9 urlset"`
		Paginas []pagina `xml:"url"`
	}{}
	caminhos, erro := entrega.vitrine.ObterMapa(requisicao.Context())
	if erro != nil {
		responderErro(resposta, erro)
		return
	}
	for _, caminho := range caminhos {
		mapa.Paginas = append(mapa.Paginas, pagina{entrega.endereco + caminho})
	}
	conteudo, erro := xml.Marshal(mapa)
	if erro != nil {
		responderErro(resposta, erro)
		return
	}
	resposta.Header().Set("Content-Type", "application/xml; charset=utf-8")
	_, _ = resposta.Write(append([]byte(xml.Header), conteudo...))
}
