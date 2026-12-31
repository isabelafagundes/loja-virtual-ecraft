# Tarefa 04 — Domínio do catálogo

**Depende de:** 03
**Requisitos:** RF-01, RF-02, RF-03, RF-05, RF-10, RF-22, RF-24, RF-27, RF-28, RF-30, RF-56, RF-61

## Objetivo
Regras de produto, departamento, estoque e configuração, sem banco nem tela.

## O que fazer
- [x] `Dinheiro` em centavos
- [x] `Produto` com variações e fotos, e regras de publicação (foto, peso e medidas)
- [x] `Departamento` e subdepartamentos
- [x] `Estoque` com saldo e reserva
- [x] `Configuracao` com frete grátis, parcelamento e prazos
- [x] Contratos de repo e versões mock com o catálogo do protótipo

## Testes
**Unidade**
- [x] Todas as regras acima, com casos de borda (R$ 99,99 e R$ 100,00, estoque zero, SKU repetido)
- [x] Parcelas que não dividem exato

**Integração**
- [x] Contrato dos repos, num conjunto de testes que o MySQL vai reaproveitar

**E2E**
- [x] Coberto a partir da 08

## Pronto quando
- [x] Nenhuma importação de banco ou HTTP em `domain/`, conferida por teste
- [x] Checklist de conclusão do [README](README.md) cumprido

## Resultado
Concluída em 26/12/2026.

- Regras de produto, departamento, estoque, configuração e dinheiro com testes de unidade, incluindo R$ 99,99 e R$ 100,00, última peça e SKU repetido.
- 12 produtos e 4 departamentos do protótipo carregados pelas mesmas regras de um cadastro real. Medidas e marcas de exemplo são fictícias.
- O conjunto de testes de contrato passa no mock e será reaproveitado no MySQL.
- O teste de camadas foi provado com duas violações propositais, que ele reprovou.
- `node verificar.mjs` completo sem falhas.
