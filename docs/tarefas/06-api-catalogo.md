# Tarefa 06 — API do catálogo

**Depende de:** 05
**Requisitos:** RF-06, RF-07, RF-08

## Objetivo
Rotas públicas que alimentam a vitrine.

## O que fazer
- [x] Listagem com filtros (tipo, preço, marca, cor, tamanho), ordenação e páginas
- [x] Detalhe do produto
- [x] Busca por nome, código, marca e departamento, com sugestões
- [x] Registro das buscas e lista dos mais buscados, com termos que o painel pode ocultar
- [x] Objetos `Resumo...` nas respostas públicas

## Testes
**Unidade**
- [x] Combinação de filtros e ordenação
- [x] Limpeza e contagem de termos

**Integração**
- [x] Cada rota com MySQL: vazio, muitos resultados e parâmetros inválidos
- [x] Rascunho e arquivado nunca aparecem

**E2E**
- [x] Coberto na 09

## Pronto quando
- [x] Respostas não trazem dados internos
- [x] Checklist de conclusão do [README](README.md) cumprido

## Resultado
Rotas `/api/departamentos`, `/api/produtos`, `/api/produtos/{endereco}`, `/api/sugestoes` e `/api/buscas`, testadas com MySQL e conferidas por chamada à API.

- Vazio, 12 produtos do exemplo e 300 produtos (listagem em cerca de 30 ms). Parâmetros inválidos respondem 422 ou 404.
- Rascunho e arquivado não aparecem em nenhuma rota. Peso, medidas e situação não saem nas respostas.
- Só entra nos mais buscados o que acha algum produto, porque a lista é pública.
- Ocultar um termo já funciona no banco. O botão fica na tarefa 24.
- "Mais relevantes" mostra primeiro o que tem estoque. As vendas entram na conta depois da tarefa 13.
