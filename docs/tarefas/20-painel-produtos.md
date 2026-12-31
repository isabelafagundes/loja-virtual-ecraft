# Tarefa 20 — Painel: produtos e fotos

**Depende de:** 19
**Requisitos:** RF-01, RF-02, RF-03, RF-30, RF-44, RF-61

## Objetivo
Cadastrar e publicar produtos.

## O que fazer
- [x] Cada foto enviada ganha a cópia de 400 px (`fotos/pequenas/`) e a de prévia em JPEG (`fotos/previa/`), como as de exemplo
- [x] Criar, editar, duplicar, ativar, arquivar e marcar Saldão
- [x] Tabela de variações
- [x] Várias fotos de uma vez, com ordem e descrição
- [x] Departamentos e subdepartamentos

## Testes
**Unidade**
- [x] Duplicação gera SKUs novos

**Integração**
- [x] Envio de foto: tipo falso, grande demais e nome malicioso
- [x] Duas pessoas editando o mesmo produto

**E2E**
- [x] Cadastrar, publicar e ver na loja

## Pronto quando
- [x] Produto incompleto não publica e explica o motivo
- [x] Checklist de conclusão do [README](README.md) cumprido

## Resultado
No painel dá para cadastrar, editar, duplicar, publicar, tirar da loja, arquivar e pôr no Saldão. Cada opção tem código, preço, peso e medidas, digitados em reais e centímetros. Um produto sem foto ou sem medidas é salvo, mas não publicado, e a tela diz o que falta. Várias fotos sobem de uma vez, com ordem e descrição. O navegador diminui a foto e o servidor refaz a imagem, com a cópia pequena e a de prévia. Arquivo falso, grande demais ou com nome malicioso é recusado. Quem salva em cima da mudança de outra pessoa é avisado. O código (SKU) de uma opção salva não muda mais, e a página mantém o endereço depois da primeira publicação. Departamentos têm foto, posição e subdepartamentos, e só podem ser excluídos sem produtos.
