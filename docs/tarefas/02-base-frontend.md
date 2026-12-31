# Tarefa 02 — Base do frontend e tema

**Depende de:** 01
**Requisitos:** RF-63, RNF Acessibilidade

## Objetivo
Projeto React com o tema do protótipo e a estrutura de pastas aprovada.

## O que fazer
- [x] Vite, React e TypeScript estrito em `frontend/`
- [x] `domain/tema/` gerando as variáveis CSS com os valores do protótipo
- [x] Fontes Gabarito e Atkinson servidas pela própria loja
- [x] State próprio com `useSyncExternalStore`, `app.module.ts`, rotas e cliente HTTP
- [x] Tamanho do texto em 3 níveis, lembrado no navegador
- [x] Página provisória e página não encontrada

## Testes
**Unidade**
- [x] Tema gera as variáveis esperadas
- [x] Contraste AA das cores do tema
- [x] Estado do tamanho do texto, inclusive com valor salvo inválido
- [x] Cliente HTTP: sucesso, erro da API e falta de conexão

**Integração**
- [x] Página lê a API simulada pelo módulo

**E2E**
- [x] Não se aplica (começa na 03)

## Pronto quando
- [x] `npm run build` sem erros de tipo
- [x] Visual confere com as cores e fontes do protótipo
- [x] Checklist de conclusão do [README](README.md) cumprido

## Resultado
Concluída em 26/12/2026.

- 32 testes de unidade e integração passando, análise, tipos e compilação sem erros.
- Contraste conferido por teste em 10 combinações de texto e fundo, todas AA ou melhor.
- Conferido no navegador, em tamanho de computador e de celular com a letra no máximo, inclusive com o servidor desligado.
- A análise do código impede que uma camada importe outra que não pode.
- A home e o topo são provisórios até as tarefas 07 e 08.
