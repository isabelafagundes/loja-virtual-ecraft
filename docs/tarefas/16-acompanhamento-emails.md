# Tarefa 16 — Acompanhamento e e-mails

**Depende de:** 15
**Requisitos:** RF-19, RF-36, RF-37, RF-38, RF-39

## Objetivo
A cliente sabe sempre onde está o pedido.

## O que fazer
- [x] Página do pedido por link seguro, incluindo cancelado e reembolsado
- [x] `EmailService` simulado, que grava as mensagens para conferência
- [x] Fila de e-mails com nova tentativa
- [x] E-mails de cada situação e de pagamento pendente

## Testes
**Unidade**
- [x] Textos dos e-mails por situação

**Integração**
- [x] Um e-mail por mudança, sem repetição, e nova tentativa após falha

**E2E**
- [x] Acompanhar pedido do pagamento à entrega

## Pronto quando
- [x] Página pública não mostra CPF
- [x] Checklist de conclusão do [README](README.md) cumprido

## Resultado
Página do pedido por link secreto de 26 letras, sem CPF nem telefone, com todas as situações, inclusive cancelado, reembolsado e pagamento a devolver. Ela percebe sozinha quando o pagamento cai. E-mails simulados gravados em .emails (ECRAFT_PASTA_EMAILS), fora do repositório: recebido, pendente, pago, enviado com rastreio, entregue, cancelado, reembolsado e devolução. Entram na fila junto com a mudança do pedido, saem uma vez só e, se falharem, tentam de novo com espera crescente. A separação não manda e-mail, como na RF-38. Cancelado e reembolsado foram testados na unidade e na integração, não no navegador real: o botão de reembolso é da tarefa 23.
