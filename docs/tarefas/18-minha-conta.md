# Tarefa 18 — Minha conta e favoritos

**Depende de:** 17
**Requisitos:** RF-32, RF-33, RF-34, RF-35, RNF LGPD

## Objetivo
Pedidos, endereços, favoritos e dados pessoais.

## O que fazer
- [x] Pedidos, dados e endereços
- [x] Favoritar, com retorno após entrar
- [x] Exclusão da conta, mantendo só o que a lei exige dos pedidos

## Testes
**Unidade**
- [x] Regras de endereço e de exclusão

**Integração**
- [x] Exclusão remove os dados pessoais

**E2E**
- [x] Favoritar sem conta, entrar e ver o favorito salvo
- [x] Excluir a conta

## Pronto quando
- [x] Critério de aceite 7 comprovado
- [x] Checklist de conclusão do [README](README.md) cumprido

## Resultado
Minha conta mostra os pedidos do e-mail, inclusive os feitos sem conta, os dados e até 10 endereços, com um principal. Quem favorita sem conta entra e já volta com o produto guardado, mesmo abrindo o link em outro aparelho. Na compra, nome, celular e endereço da conta já vêm preenchidos; o CPF não fica na conta. Ao excluir a conta, saem na hora os dados, endereços, favoritos, carrinho, sessões e links. Dos pedidos pagos e terminados ficam nome, CPF, endereço e valores, que a lei pede. De compra nunca paga não fica nada. Pedido em andamento, ou com dinheiro a devolver, é limpo por uma rotina de hora em hora depois que termina. O texto da política de privacidade é da tarefa 25 e precisa contar isso.
