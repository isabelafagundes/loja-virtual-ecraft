# Tarefa 26 — Revisão final

**Depende de:** 25
**Requisitos:** Critérios de aceite 1 a 8, RNF Acessibilidade, RNF Desempenho, RNF Segurança, RNF LGPD

## Objetivo
Garantir que o conjunto está pronto.

## O que fazer
- [x] Todos os critérios de aceite, um por um
- [x] Acessibilidade com teclado, zoom e A+ no máximo
- [x] Desempenho no celular com conexão lenta
- [x] Segurança: permissões, dados expostos e dependências
- [x] Especificação atualizada para a versão construída
- [x] Limite de pedidos por visitante, para ninguém prender o estoque com pedidos que não vai pagar

## Testes
**Unidade**
- [x] Lacunas encontradas

**Integração**
- [x] Carga de 1.000 produtos

**E2E**
- [x] Jornada completa, da busca à entrega, no celular e no computador

## Pronto quando
- [x] Tabela de critérios de aceite com evidência
- [x] Checklist de conclusão do [README](README.md) cumprido

## Resultado
### Critérios de aceite
Conferidos com pagamento, frete, e-mails e Google simulados. As tarefas 27 e 28 repetem com os serviços reais.

| # | Critério | Evidência |
|---|---|---|
| 1 | Da busca ao pedido pago | `jornada.spec.ts` (Pix, da busca à entrega), `pagamento.spec.ts` (cartão e boleto gerado), `TestBoletoTemTresDias` |
| 2 | Pix vencido devolve o estoque | `TestPixNaoPagoEm30Minutos`, `TestPagamentoNoInstanteDoVencimento` |
| 3 | Frete grátis e 3x a partir de R$ 100 | `carrinho.spec.ts`, `produto.spec.ts`, `TestCarrinhoNaAPI` |
| 4 | Importar a planilha | `importar.spec.ts`, `TestImportarMilLinhas`, `TestFotosEmLotePeloCodigo` |
| 5 | Etiqueta, rastreio e e-mail | `pedidos.spec.ts`, `TestDoPagoAoEntregue` |
| 6 | Reembolso pelo painel | `pedidos.spec.ts`, `TestReembolsoParcialETotal` |
| 7 | Entrar, favoritar e ver o histórico | `entrar.spec.ts`, `conta.spec.ts`, `TestMinhaConta` |
| 8 | Última peça para uma pessoa só | `TestPedidoMySQL`, `TestAjusteDuranteCompras` |

### Acessibilidade
- As páginas conferidas passam no axe (WCAG 2.2 AA) nos três tamanhos de letra, com botões de 48 px ou mais.
- Dá para comprar só com o teclado, com o foco sempre visível.
- Com zoom de 400% e a maior letra, 7 páginas da loja não rolam para o lado.
- Não foi testado com um leitor de telas de verdade.

### Celular com conexão lenta
4G lento (1,6 Mb/s) e processador 4 vezes mais lento, sem nada guardado no navegador:

| Página | Maior conteúdo, antes | Depois | Peso, antes | Depois |
|---|---|---|---|---|
| Início | 9,1 s | 5 s (os textos em cerca de 2 s) | 1.539 KB | 842 KB |
| Lista | 3,8 s | 1,8 s | 886 KB | 445 KB |
| Produto | 5,3 s | 3,2 s | 829 KB | 388 KB |

Também foi corrigido o pulo da tela enquanto as páginas carregam.

### Segurança
- Toda rota do painel recusa quem não administra (`TestTodaRotaDoPainelRecusaQuemNaoAdministra`).
- npm sem falhas conhecidas. No Go, as bibliotecas usadas também não têm. O Go 1.26.0 tinha 53 falhas publicadas e foi trocado pelo 1.26.12, sem nenhuma na consulta à OSV em 01/01/2027.
- 10 pedidos por hora por visitante (`TestLimiteDePedidos`).

### Carga
1.000 produtos: a lista responde em menos de 2 s e as outras consultas em menos de 1 s (`TestVitrineComMuitosProdutos`).

### Verificação
Com o Go 1.26.12, tudo do Go e do React passou. Nos e2e, 136 passaram, nenhum falhou e 4 foram pulados de propósito, porque só valem no celular ou só no computador.

As rodadas anteriores tiveram falhas de teste, não da loja, já corrigidas: um clique antes de o rastreio aparecer, todas as compras no mesmo produto até acabar o estoque, e a cliente e a Ana no mesmo navegador.

### Especificação
`especificacao-funcional.md` é da família e não foi alterada. As diferenças estão nas seções 13 e 14 de [arquitetura.md](../arquitetura.md).
