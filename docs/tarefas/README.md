# Tarefas de implementação

Executadas em ordem, uma por vez. Regras do código em [arquitetura.md](../arquitetura.md).

## Regra para avançar
A próxima tarefa só começa quando a atual cumprir **todos** os itens:

1. **Verificar:** formatação, análise estática, tipos e compilação sem erros.
2. **Testar:** unidade, integração e e2e passando, inclusive os das tarefas anteriores.
3. **Conferir:** funcionamento visto de verdade, no navegador ou por chamada à API.
4. **Revisar:** código relido contra a arquitetura, os requisitos e a segurança, e problemas corrigidos.
5. **Registrar:** seção Resultado preenchida com o que foi testado, e situação atualizada abaixo.

Teste que falha não é apagado nem ignorado para avançar. Se algo depender da família ou de uma conta, a tarefa fica **Bloqueada**, com o motivo.

## Tipos de teste
| Tipo | Ferramenta | O que cobre |
|---|---|---|
| Unidade | `go test`, Vitest | Regras e estados, sem rede nem banco |
| Integração | `go test` com HTTP e MySQL real; Vitest com páginas | Partes funcionando juntas |
| E2E | Playwright | A loja usada de verdade, no celular e no computador |

## Situação
| # | Tarefa | Situação |
|---|---|---|
| 01 | [Base do backend](01-base-backend.md) | **Concluída** |
| 02 | [Base do frontend e tema](02-base-frontend.md) | **Concluída** |
| 03 | [E2E e verificação única](03-testes-e-verificacao.md) | **Concluída** |
| 04 | [Domínio do catálogo](04-dominio-catalogo.md) | **Concluída** |
| 05 | [Banco MySQL](05-mysql.md) | **Concluída** |
| 06 | [API do catálogo](06-api-catalogo.md) | **Concluída** |
| 07 | [Topo, rodapé e ajuda](07-layout.md) | **Concluída** |
| 08 | [Home](08-home.md) | **Concluída** |
| 09 | [Listagem, filtros e busca](09-listagem-busca.md) | **Concluída** |
| 10 | [Página de produto e frete](10-produto.md) | **Concluída** |
| 11 | [Carrinho](11-carrinho.md) | **Concluída** |
| 12 | [Google e prévia de links](12-seo.md) | **Concluída** |
| 13 | [Pedido e reserva de estoque](13-pedido-reserva.md) | **Concluída** |
| 14 | [Compra em 3 passos](14-checkout.md) | **Concluída** |
| 15 | [Pagamento simulado e prazos](15-pagamento-simulado.md) | **Concluída** |
| 16 | [Acompanhamento e e-mails](16-acompanhamento-emails.md) | **Concluída** |
| 17 | [Entrar na conta](17-login.md) | **Concluída** |
| 18 | [Minha conta e favoritos](18-minha-conta.md) | **Concluída** |
| 19 | [Painel: acesso](19-painel-base.md) | **Concluída** |
| 20 | [Painel: produtos e fotos](20-painel-produtos.md) | **Concluída** |
| 21 | [Painel: estoque](21-painel-estoque.md) | **Concluída** |
| 22 | [Painel: importação CSV](22-importacao-csv.md) | **Concluída** |
| 23 | [Painel: pedidos e reembolso](23-painel-pedidos.md) | **Concluída** |
| 24 | [Painel: banners e configurações](24-painel-conteudo.md) | **Concluída** |
| 25 | [Ajuda, políticas e contato](25-paginas-ajuda.md) | **Concluída** |
| 26 | [Revisão final](26-revisao-final.md) | **Concluída** |
| 27 | [Mercado Pago (adiada)](27-mercado-pago.md) | Adiada |
| 28 | [Melhor Envio, e-mail e Google (adiada)](28-servicos-reais.md) | Adiada |
| 29 | [Hospedagem (adiada)](29-hospedagem.md) | Adiada |
