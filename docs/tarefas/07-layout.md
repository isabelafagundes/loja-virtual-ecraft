# Tarefa 07 — Topo, rodapé e ajuda

**Depende de:** 06
**Requisitos:** RF-60, RF-62, RF-63

## Objetivo
Moldura de todas as telas, igual ao protótipo.

## O que fazer
- [x] Faixa de vantagens com valores da configuração
- [x] Topo com busca, sugestões, carrinho, conta e menu no celular
- [x] Rodapé e botão de ajuda
- [x] Aviso de cookies com opção de recusar
- [x] Correções: busca espremida perto de 1200px, topo sobre o banner, botão Ajuda sobre campos e alvos de 48px

## Testes
**Unidade**
- [x] States do menu, da ajuda e dos cookies

**Integração**
- [x] Faixa de vantagens usa a configuração da API

**E2E**
- [x] Menu, ajuda e busca por teclado e toque
- [x] Nenhum alvo principal menor que 48px
- [x] Sem rolagem lateral de 360 a 1920px

## Pronto quando
- [x] Comparação lado a lado com o protótipo
- [x] Checklist de conclusão do [README](README.md) cumprido

## Resultado
Topo, busca com sugestões, menu, rodapé, ajuda e aviso de cookies no ar, com a faixa azul lendo a configuração pela rota nova `GET /api/vantagens`. Corrigido em relação ao protótipo: a busca vai para a segunda linha quando não cabe (tela estreita ou letra grande); o Esc não apaga o texto digitado; a ajuda recebe o foco, fica acima do aviso de cookies e some enquanto se digita no celular; focar o menu não rola a página. As telas ainda não feitas mostram um aviso de construção. WhatsApp, e-mail, CNPJ e textos legais seguem "a definir".
