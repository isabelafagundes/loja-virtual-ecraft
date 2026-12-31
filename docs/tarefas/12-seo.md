# Tarefa 12 — Google e prévia de links

**Depende de:** 11
**Requisitos:** RNF SEO, RNF Desempenho

## Objetivo
Produtos encontráveis e links bonitos no WhatsApp.

## O que fazer
- [x] Título, descrição, foto e preço no HTML entregue pelo Go
- [x] Dados estruturados de produto
- [x] Mapa do site e `robots.txt`
- [x] Fotos em tamanhos menores para o celular

## Testes
**Unidade**
- [x] Textos escapados contra código malicioso

**Integração**
- [x] HTML de produto, departamento e página inexistente (404)

**E2E**
- [x] Título muda ao navegar

## Pronto quando
- [x] Prévia conferida no HTML bruto
- [x] Checklist de conclusão do [README](README.md) cumprido

## Resultado
Título, descrição, preço, foto e dados estruturados saem prontos no HTML, com `sitemap.xml` e `robots.txt`. Página que não existe responde 404. Conferido no HTML bruto: todo endereço do mapa abre com o mesmo título no Go e no React. No celular, os cartões baixam a foto de 400 px. `node verificar.mjs` completo passou. A prévia real no WhatsApp só dá para conferir com a loja publicada.
