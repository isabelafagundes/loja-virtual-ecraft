# Tarefa 24 — Painel: banners e configurações

**Depende de:** 23
**Requisitos:** RF-08, RF-09, RF-21, RF-28, RF-47, RF-48, RF-49, RF-59

## Objetivo
A família muda a loja sem mexer no código.

## O que fazer
- [x] Banners, ordem, datas e vitrines
- [x] Frete grátis, parcelamento, prazos e formas de pagamento
- [x] Textos das páginas
- [x] Termos buscados que não devem aparecer
- [x] Situação das integrações e notificações recebidas

## Testes
**Unidade**
- [x] Limites de cada configuração

**Integração**
- [x] Mudança vale na loja e não altera pedidos antigos

**E2E**
- [x] Mudar o frete grátis e ver no carrinho

## Pronto quando
- [x] Texto editado não executa código
- [x] Checklist de conclusão do [README](README.md) cumprido

## Resultado
Concluída em 31/12/2026. Os ajustes ficam em `/painel/ajustes`: página inicial, frete e pagamento, contato, textos, buscas e serviços.

- As regras novas valem só para as próximas compras. O prazo para postar agora fica gravado em cada pedido.
- O frete grátis pode ir para uma entrega escolhida. Se ela não atender o CEP, vai para a mais barata.
- Os textos aceitam só parágrafos, listas, passos e perguntas. Tudo é mostrado como texto, então código colado não roda. Nomes entre chaves, como `{frete-gratis}`, viram o valor de hoje.
- Os avisos do Mercado Pago ficam guardados por 90 dias, com o resultado de cada um.
- Os testes que mudam a loja inteira (`ajustes.spec.ts`) rodam depois dos outros, um de cada vez.
- Privacidade, termos e quem somos são rascunhos, e o painel avisa que a família precisa revisar.
