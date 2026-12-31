# Tarefa 19 — Painel: acesso

**Depende de:** 18
**Requisitos:** RF-43

## Objetivo
Área da família, separada da loja.

## O que fazer
- [x] Entrada só para administradores cadastrados
- [x] Menu, tabelas e formulários do painel
- [x] Página inicial com pedidos a separar e estoque baixo
- [x] Comando para cadastrar o primeiro administrador

## Testes
**Unidade**
- [x] Regra de acesso

**Integração**
- [x] Toda rota do painel recusa visitante e cliente

**E2E**
- [x] Administrador entra, cliente é barrado

## Pronto quando
- [x] Teste percorre todas as rotas do painel
- [x] Checklist de conclusão do [README](README.md) cumprido

## Resultado
Mesmo login da loja, por e-mail ou Google. Entra no painel (/painel) quem está na lista de pessoas, conferida a cada chamada: quem sai da lista perde o acesso na hora. O painel pede para entrar de novo a cada 7 dias. A primeira pessoa é cadastrada pelo comando loja administrador, e as outras na tela Pessoas, onde ninguém tira a si mesmo. O início mostra os pedidos pagos a separar e as opções com estoque baixo. Toda rota nasce já com a conferência, e o teste percorre a lista delas como visitante e como cliente. O código do painel só é baixado por quem o abre. O pedido completo, com mudança de situação, é da tarefa 23.
