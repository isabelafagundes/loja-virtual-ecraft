# Tarefa 11 — Carrinho

**Depende de:** 10
**Requisitos:** RF-11, RF-12, RF-13, RF-14

## Objetivo
Juntar produtos sem surpresa de preço.

## O que fazer
- [x] Agregado `Carrinho`, guardado no navegador e calculado no Go
- [x] Quantidade limitada ao estoque, remover e desfazer
- [x] Quanto falta para o frete grátis e parcelamento só sobre os produtos
- [x] Aviso de preço ou estoque alterado

## Testes
**Unidade**
- [x] Limites de quantidade, junção de carrinhos e totais

**Integração**
- [x] Cálculo com produto alterado, esgotado e arquivado

**E2E**
- [x] Adicionar, alterar, remover, desfazer e recarregar
- [x] Aviso quando o preço muda

## Pronto quando
- [x] O navegador nunca envia preço
- [x] Checklist de conclusão do [README](README.md) cumprido

## Resultado
Carrinho calculado pelo Go (POST /api/carrinho), página com itens, avisos de mudança, entrega e resumo; continua entre visitas. verificar.mjs completo passou: Go, React (unidade e integração) e E2E em celular e computador.
