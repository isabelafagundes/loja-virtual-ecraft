package service

import (
	"html/template"
	"strings"

	"ecraft/backend/domain/pedido"
)

// As cores são as da loja, em hexadecimal: programa de e-mail não entende oklch.
var modeloDeEmail = template.Must(template.New("email").Parse(`<!doctype html>
<html lang="pt-BR">
<head><meta charset="utf-8"><meta name="viewport" content="width=device-width"><title>{{.Assunto}}</title></head>
<body style="margin:0;padding:24px 12px;background:#eef3fd;color:#1b2540;font:18px/1.5 Verdana,Arial,sans-serif">
<div style="max-width:560px;margin:0 auto;padding:28px;background:#ffffff;border-radius:14px">
<p style="margin:0 0 20px;color:#0b46b3;font-size:24px;font-weight:bold">eCraft</p>
<h1 style="margin:0 0 16px;font-size:26px;line-height:1.25">{{.Titulo}}</h1>
{{range .Paragrafos}}<p style="margin:0 0 14px">{{.}}</p>
{{end}}{{if .Itens}}<ul style="margin:0 0 18px;padding-left:22px">{{range .Itens}}<li style="margin-bottom:6px">{{.}}</li>{{end}}</ul>
{{end}}<p style="margin:26px 0"><a href="{{.Botao.Endereco}}" style="display:inline-block;padding:15px 26px;background:#0b46b3;color:#ffffff;font-weight:bold;text-decoration:none;border-radius:7px">{{.Botao.Nome}}</a></p>
<p style="margin:0;color:#47506a;font-size:15px">Se o botão não abrir, copie este endereço:<br><span style="word-break:break-all">{{.Botao.Endereco}}</span></p>
</div>
</body>
</html>
`))

// montarEmail devolve as duas versões: com aparência e só texto.
func montarEmail(mensagem pedido.Mensagem) (html, texto string, erro error) {
	var pagina strings.Builder
	if erro := modeloDeEmail.Execute(&pagina, mensagem); erro != nil {
		return "", "", erro
	}
	linhas := append([]string{mensagem.Titulo}, mensagem.Paragrafos...)
	if len(mensagem.Itens) > 0 {
		linhas = append(linhas, "- "+strings.Join(mensagem.Itens, "\n- "))
	}
	linhas = append(linhas, mensagem.Botao.Nome+": "+mensagem.Botao.Endereco)
	return pagina.String(), strings.Join(linhas, "\n\n") + "\n", nil
}
