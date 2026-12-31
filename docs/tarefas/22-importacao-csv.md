# Tarefa 22 — Painel: importação CSV

**Depende de:** 21
**Requisitos:** RF-50, RF-51, RF-52, RF-53, RF-54, RF-55, RF-56, RF-57

## Objetivo
Cadastrar muitos produtos de uma vez.

## O que fazer
- [x] Modelo para baixar, compatível com o Excel brasileiro
- [x] Prévia com criar, atualizar e rejeitar
- [x] Gravação após confirmar e arquivo com as linhas recusadas
- [x] Departamentos novos só com confirmação
- [x] Fotos em lote ligadas pelo código

## Testes
**Unidade**
- [x] Leitura de separadores, acentos, vírgula decimal e cada erro possível
- [x] Nome da foto para código

**Integração**
- [x] 1.000 linhas, atualização de existentes e histórico de estoque

**E2E**
- [x] Importar, corrigir, enviar fotos e publicar

## Pronto quando
- [x] Critério de aceite 4 comprovado
- [x] Checklist de conclusão do [README](README.md) cumprido

## Resultado
A tela Importar produtos tem o modelo para baixar e aceita o CSV do Excel e do Google Planilhas, com ponto e vírgula, vírgula ou tabulação. A prévia mostra o que será criado, atualizado ou precisa de correção, com o motivo. Só grava o que a pessoa viu: se a loja mudou depois da prévia, a gravação é recusada e a prévia nova aparece. As linhas recusadas voltam numa planilha para corrigir. Departamento novo só nasce com confirmação. Célula vazia não muda o que o produto já tem. As fotos são ligadas pelo código no nome do arquivo, e os produtos completos são publicados de uma vez. Cada planilha tem até 2.000 linhas; no teste, 1.000 linhas levaram cerca de 4 segundos. O critério de aceite 4 é coberto por importar.spec.ts.
