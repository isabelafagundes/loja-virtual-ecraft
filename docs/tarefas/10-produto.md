# Tarefa 10 — Página de produto e frete

**Depende de:** 09
**Requisitos:** RF-02, RF-03, RF-04, RF-05, RF-10, RF-26, RF-27

## Objetivo
Escolher a opção e saber preço, prazo e frete.

## O que fazer
- [x] Galeria, opções, quantidade, descrição e medidas
- [x] `FreteService` simulado, com prazo somado à postagem
- [x] Frete grátis só no serviço mais barato; o SEDEX é cobrado inteiro
- [x] Combine com e barra fixa de compra

## Testes
**Unidade**
- [x] Regras de frete grátis e de prazo

**Integração**
- [x] Cotação de frete: CEP válido, inválido e serviço fora do ar

**E2E**
- [x] Trocar opção muda preço e estoque
- [x] Opção indisponível não pode ser escolhida
- [x] Calcular frete

## Pronto quando
- [x] Comparação com o protótipo
- [x] Checklist de conclusão do [README](README.md) cumprido

## Resultado
Galeria, opções, quantidade limitada ao estoque, medidas, Combine com e barra fixa no celular. O frete vem do `FreteService` simulado, com valores inventados por região do CEP, e já soma os dias de postagem. O frete grátis vale só para o serviço mais barato e o SEDEX é cobrado inteiro. Frete fora do ar vira aviso, sem esconder o produto. O programa se recusa a iniciar em produção enquanto não houver um serviço de frete de verdade.
