# Tarefa 05 — Banco MySQL

**Depende de:** 04 e MySQL 8.4 instalado
**Requisitos:** RNF Estoque

## Objetivo
Catálogo gravado no MySQL.

## O que fazer
- [x] Scripts `goose` das tabelas do catálogo, estoque e configuração
- [x] Repos MySQL dos agregados da 04
- [x] Comando para carregar o catálogo de exemplo
- [x] Banco de testes separado, limpo a cada execução

## Testes
**Unidade**
- [x] Conversão entre linhas e domínio

**Integração**
- [x] Mesmo conjunto de contrato da 04, agora no MySQL
- [x] Scripts sobem e descem
- [x] Duas reservas simultâneas da última peça: só uma vence
- [x] Busca sem acentos

**E2E**
- [x] Os e2e existentes passam com MySQL

## Pronto quando
- [x] Trocar mock por MySQL não muda nenhum teste de regra
- [x] Checklist de conclusão do [README](README.md) cumprido

## Resultado
MySQL 8.4.9 em pasta e porta próprias (`banco.mjs`), sem serviço do Windows e só para este computador. O usuário de teste não acessa o banco de desenvolvimento.

- Contratos do mock e do MySQL iguais e passando. Scripts sobem, descem e sobem de novo.
- 12 compras simultâneas de 3 peças: só 3 passam. Sem a trava, o teste reprova (conferido de propósito).
- Dados mantidos depois de desligar e ligar o banco. Sem banco, `/api/saude` responde 503.
- E2E passam com MySQL. Reduzidos de 4 para 2 navegadores, porque estouravam o tempo com o computador na bateria.
