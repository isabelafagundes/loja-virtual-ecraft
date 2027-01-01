# Tarefa 23 — Painel: pedidos e reembolso

**Depende de:** 22
**Requisitos:** RF-29, RF-40, RF-41, RF-46

## Objetivo
Separar, enviar e reembolsar.

## O que fazer
- [x] Lista com filtros e detalhe
- [x] Separado, enviado e entregue
- [x] Etiqueta simulada e rastreio
- [x] Número ou PDF da nota fiscal
- [x] Reembolso total ou parcial, com motivo e responsável
- [x] Mostrar e devolver o dinheiro que entrou sem pedido para entregar (`Pedido.ADevolver`): pago fora do prazo, a menos ou em dobro

## Testes
**Unidade**
- [x] Reembolso nunca passa do valor pago

**Integração**
- [x] Reembolso repetido, falha no pagamento e e-mails

**E2E**
- [x] Do pedido pago ao entregue
- [x] Reembolso parcial e total

## Pronto quando
- [x] Critérios de aceite 5 e 6 comprovados
- [x] Checklist de conclusão do [README](README.md) cumprido

## Resultado
O painel tem a lista de pedidos, com busca por número, nome, e-mail, CPF ou celular e filtro por situação, e a página de cada pedido. Dali a família separa, gera e imprime a etiqueta simulada, informa ou corrige o rastreio, marca enviado e entregue e guarda o número e o PDF da nota, que só a família vê. O dinheiro volta inteiro ou em parte, com motivo, responsável e confirmação. Cada devolução é de um pagamento e nunca passa do que foi pago, mesmo com duas pessoas devolvendo ao mesmo tempo. Se o provedor não responder, a loja repete sozinha sem pagar duas vezes. Os produtos só voltam ao estoque na devolução total e se a pessoa marcar. Dinheiro que entrou sem pedido aparece no início do painel. A cliente recebe e-mail no envio, na correção do rastreio e em cada devolução. Critérios 5 e 6 cobertos por pedidos.spec.ts. Pagamento, etiqueta e e-mail seguem simulados até as tarefas 27 e 28.
