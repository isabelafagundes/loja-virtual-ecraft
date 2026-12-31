# Tarefa 21 — Painel: estoque

**Depende de:** 20
**Requisitos:** RF-45

## Objetivo
Ajustar saldo com histórico.

## O que fazer
- [x] Ajuste com motivo
- [x] Histórico com quem, quando e por quê
- [x] Alerta de estoque baixo

## Testes
**Unidade**
- [x] Ajuste nunca deixa saldo menor que o reservado

**Integração**
- [x] Ajuste durante uma compra

**E2E**
- [x] Ajustar e ver o reflexo na loja

## Pronto quando
- [x] Toda mudança de saldo tem registro
- [x] Checklist de conclusão do [README](README.md) cumprido

## Resultado
A tela Estoque mostra, de cada opção, o que está na prateleira, o reservado e o que pode ser vendido, com busca e filtro do que está acabando. O ajuste pede a quantidade contada e o motivo, e o histórico mostra quem mudou, quando e por quê. A quantidade nunca fica abaixo do reservado. Se houve venda enquanto a pessoa contava, a loja avisa e mostra o número novo, sem desfazer a venda. O alerta aparece também no início do painel. Os testes fazem compras e ajustes ao mesmo tempo e conferem que cada mudança de saldo tem registro. Quem sai de 0 a 5 peças entra no alerta: esse limite será editável na tarefa das configurações.
