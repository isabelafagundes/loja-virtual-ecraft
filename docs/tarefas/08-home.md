# Tarefa 08 — Home

**Depende de:** 07
**Requisitos:** RF-09, RF-47, RF-61

## Objetivo
Página inicial com banners e vitrines.

## O que fazer
- [x] Agregado `Banner` com período de exibição
- [x] Carrossel automático com botão Pausar
- [x] Departamentos, Novidades, Como comprar e Mais vendidos
- [x] Novidades de até 30 dias, com itens fixados primeiro
- [x] Textos dos banners sem citar tintas

## Testes
**Unidade**
- [x] Banner ativo conforme a data
- [x] Montagem das vitrines com e sem itens fixados

**Integração**
- [x] Rota da home com MySQL

**E2E**
- [x] Pausar funciona e respeita a redução de movimento
- [x] Cartões levam ao lugar certo

## Pronto quando
- [x] Comparação com o protótipo
- [x] Checklist de conclusão do [README](README.md) cumprido

## Resultado
Home no ar pela rota `GET /api/home`, com os agregados `Banner` (período, liga/desliga, só leva a páginas da loja) e `Home` (produtos fixados e bloco Como comprar). O carrossel troca a cada 8 segundos, espera quando o mouse ou o foco está nele, tem o botão Pausar e começa parado para quem pede menos movimento. Os textos não citam tintas. Mais vendidos mostra só os fixados até haver vendas (a conta automática entra na 13). O coração de favoritos entra na 18, junto com a conta.
