# Tarefa 14 — Compra em 3 passos

**Depende de:** 13
**Requisitos:** RF-15, RF-16, RF-17, RF-18

## Objetivo
Da sacola à revisão, sem exigir conta.

## O que fazer
- [x] Seus dados, Entrega e Revisão, com opção de entrar na conta
- [x] Endereço pelo CEP, com preenchimento manual se a consulta falhar
- [x] Escolha do frete e resumo sempre visível

## Testes
**Unidade**
- [x] CPF, CEP, telefone e e-mail, no Go e no React

**Integração**
- [x] Criação do pedido pela API com dados inválidos e frete adulterado
- [x] ViaCEP simulado: achado, inexistente e fora do ar

**E2E**
- [x] Compra completa como visitante, no celular e no computador
- [x] Erros por campo e volta entre passos sem perder dados

## Pronto quando
- [x] Comparação com o protótipo
- [x] Checklist de conclusão do [README](README.md) cumprido

## Resultado
Compra em 3 passos sem conta, igual ao protótipo em 375 e 1280 (as diferenças são os controles de demonstração, que saíram, e o link Já tem conta? Entrar, que a tarefa pede). O servidor recalcula tudo e recusa com COMPRA_MUDOU se o total, o frete ou a quantidade não forem os que a cliente viu. O endereço vem do ViaCEP pelo servidor; fora do ar ou CEP inexistente, ela escreve à mão. O rascunho fica só na aba (sessionStorage) e é apagado ao fazer o pedido. A entrada na conta leva à página da tarefa 17.
