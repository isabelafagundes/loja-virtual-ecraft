# Tarefa 15 — Pagamento simulado e prazos

**Depende de:** 14
**Requisitos:** RF-19, RF-20, RF-21, RF-22, RF-23, RF-24, RF-25

## Objetivo
Todo o ciclo do pagamento, pronto para trocar pelo Mercado Pago.

## O que fazer
- [x] Contrato `PagamentoService` e tela simulada
- [x] Notificação confirmada, com chave única
- [x] Pix em 30 minutos e boleto em 3 dias, com cancelamento e volta do estoque
- [x] Tentar de novo após recusa
- [x] Conferência periódica de pedidos pendentes

## Testes
**Unidade**
- [x] Prazos com relógio controlado
- [x] Parcelas permitidas em R$ 99,99 e R$ 100,00

**Integração**
- [x] Notificação repetida, fora de ordem e falsa
- [x] Pagamento no instante do vencimento

**E2E**
- [x] Pago, pendente, recusado e nova tentativa

## Pronto quando
- [x] Critério de aceite 2 comprovado
- [x] Voltar pelo navegador nunca marca como pago
- [x] Checklist de conclusão do [README](README.md) cumprido

## Resultado
Critério de aceite 2 comprovado com relógio controlado: o Pix é cancelado exatamente aos 30 minutos e as peças voltam. O pedido só vira pago por aviso assinado e confirmado com o provedor, ou pela conferência que roda a cada minuto e acha avisos perdidos. Avisos repetidos, falsos e fora de ordem não mudam nada a mais. Com o provedor fora do ar, a loja não cancela: espera a resposta. Pagamento depois do prazo volta a valer se ainda houver a peça; senão o valor aparece como a devolver. O simulador guarda os pagamentos só na memória, então reiniciar a loja esquece os que estavam pendentes. O cancelamento por prazo foi testado na integração, não no navegador, porque levaria 30 minutos.
