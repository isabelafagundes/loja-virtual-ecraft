# Tarefa 09 — Listagem, filtros e busca

**Depende de:** 08
**Requisitos:** RF-01, RF-06, RF-07, RF-08, RF-61

## Objetivo
Achar o produto certo.

## O que fazer
- [x] Página de departamento, subdepartamento, Saldão, novidades e busca
- [x] Filtros e ordenação guardados no endereço
- [x] Ver mais produtos
- [x] Selos Saldão, Novo e Sem estoque
- [x] Estados vazios

## Testes
**Unidade**
- [x] Leitura e escrita dos filtros no endereço

**Integração**
- [x] Página e API com filtros combinados

**E2E**
- [x] Filtrar, ordenar, abrir um produto e voltar com tudo mantido
- [x] Busca sem acento e sem resultado

## Pronto quando
- [x] Comparação com o protótipo
- [x] Checklist de conclusão do [README](README.md) cumprido

## Resultado
Departamento, tipo, Saldão, novidades, busca e todos os produtos usam a mesma tela. Filtros, ordem e páginas abertas ficam no endereço; ao voltar de um produto, a lista e a rolagem estão como antes. Cor, tamanho e marca só aparecem quando há mais de uma opção. A lista antiga continua na tela enquanto o filtro novo carrega. Endereço com filtro digitado errado é ignorado, e busca vazia não lista a loja toda.
