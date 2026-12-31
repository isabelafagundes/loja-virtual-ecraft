# Tarefa 01 — Base do backend

**Depende de:** —
**Requisitos:** RNF Segurança

## Objetivo
Servidor em Go que inicia, responde e recusa configuração insegura.

## O que fazer
- [x] Módulo Go em `backend/` com as pastas da arquitetura
- [x] Configuração por variáveis de ambiente, com `.env.example`
- [x] Marcadores do DDD+ (`Agregado`, `Entidade`, `ObjetoDeValor`) e `ErroDominio`
- [x] Servidor HTTP com `/api/saude`, erros em JSON, cabeçalhos de segurança, registro de acessos e encerramento limpo
- [x] Recusa de iniciar em produção com serviços simulados

## Testes
**Unidade**
- [x] Configuração válida, inválida e simulada em produção
- [x] Conversão de `ErroDominio` em resposta HTTP

**Integração**
- [x] `/api/saude`, rota inexistente, método errado e falha interna sem vazar detalhes

**E2E**
- [x] Não se aplica (começa na 03)

## Pronto quando
- [x] O servidor inicia e responde no computador
- [x] Checklist de conclusão do [README](README.md) cumprido

## Resultado
Concluída em 26/12/2026.

- `gofmt` e `go vet` sem apontamentos. Testes de unidade e de integração passando.
- Conferido no programa compilado: `/api/saude` responde 200, rota inexistente 404, método errado 405, e produção com simuladores encerra com erro.
- O registro de acessos grava a rota, não o endereço completo, para não expor o link do pedido nem dados pessoais.
- Não conferido: o encerramento limpo com Ctrl+C, que não tem teste automático no Windows.
