# Tarefa 25 — Ajuda, políticas e contato

**Depende de:** 24
**Requisitos:** RF-40, RF-42, RF-58, RF-59, RF-60, RF-62

## Objetivo
Informação clara e canal com a família.

## O que fazer
- [x] Ajuda, tutoriais e dúvidas
- [x] Quem somos, trocas, privacidade, termos e entrega
- [x] Formulário de contato com proteção contra spam
- [x] Avisos onde faltarem os dados da família (P8)

## Testes
**Unidade**
- [x] Validação do contato

**Integração**
- [x] Limite de envios

**E2E**
- [x] Abrir a ajuda pelo botão e enviar contato

## Pronto quando
- [x] Nenhum texto inventado apresentado como oficial
- [x] Checklist de conclusão do [README](README.md) cumprido

## Resultado
Concluída em 31/12/2026. A ajuda fica em `/ajuda`, numa página só, com um endereço para cada assunto.

- Quem somos, privacidade e termos aparecem com o aviso de que são rascunhos até a família salvar no painel. WhatsApp, e-mail, horário e CNPJ aparecem como "(a definir)".
- O formulário aceita 5 mensagens por hora de cada endereço de internet e 300 por dia no total. Um campo escondido pega os programas de spam.
- As mensagens ficam em `/painel/mensagens`, e o início do painel conta as que esperam resposta. A família recebe um e-mail de aviso quando houver e-mail de contato salvo.
- Excluir a conta apaga também as mensagens daquele e-mail.
- Testes: na rodada completa, 122 e2e passaram e 1 falhou por medir a cor de um botão no meio da transição. O teste foi corrigido e repetido, e os 8 de ajustes, que não chegaram a rodar, passaram à parte.
- O MySQL local caiu sozinho uma vez durante os testes. O motivo não apareceu nos registros, e ele voltou sem perda.
