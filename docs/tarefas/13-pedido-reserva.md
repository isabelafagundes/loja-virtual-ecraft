# Tarefa 13 — Pedido e reserva de estoque

**Depende de:** 12
**Requisitos:** RF-14, RF-18, RF-24, RF-36, RF-37, RNF Estoque

## Objetivo
Criar o pedido sem vender duas vezes a mesma peça.

## O que fazer
- [x] Agregado `Pedido` com situações e transições permitidas
- [x] `FechamentoPedidoService` numa transação só
- [x] Preço e nome gravados no momento da compra
- [x] Código de acompanhamento longo e aleatório
- [x] Repetir o envio não cria dois pedidos
- [x] Vendas entram na vitrine Mais vendidos (depois dos fixados) e na ordem Mais relevantes

## Testes
**Unidade**
- [x] Todas as transições permitidas e proibidas
- [x] Totais do pedido

**Integração**
- [x] Muitas compras simultâneas da última peça: só uma conclui
- [x] Falha no meio desfaz tudo

**E2E**
- [x] Coberto na 14

## Pronto quando
- [x] Critério de aceite 8 comprovado
- [x] Checklist de conclusão do [README](README.md) cumprido

## Resultado
Agregado `Pedido` e `FechamentoPedidoService`, que grava pedido e estoque na mesma transação. Critério de aceite 8 comprovado no MySQL: 20 compras simultâneas da última peça, só uma conclui e as outras não deixam nada gravado. O mesmo envio repetido 8 vezes ao mesmo tempo cria um pedido só. Falha no meio desfaz tudo. Mais vendidos e Mais relevantes contam as vendas pagas dos últimos 90 dias.
