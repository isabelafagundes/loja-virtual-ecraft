# Tarefa 17 — Entrar na conta

**Depende de:** 16
**Requisitos:** RF-15, RF-31, RF-32, RF-33

## Objetivo
Entrar sem senha.

## O que fazer
- [x] Link mágico de uso único e com validade
- [x] Google simulado
- [x] Sessão em cookie protegido e guards de rota
- [x] Limite de tentativas
- [x] Junção do carrinho e pedidos do mesmo e-mail

## Testes
**Unidade**
- [x] Validade e uso único do link

**Integração**
- [x] Link vencido, reutilizado e adulterado
- [x] Uma cliente não acessa dados de outra

**E2E**
- [x] Entrar por link e por Google e voltar à página de origem

## Pronto quando
- [x] Resposta igual para e-mail existente ou não
- [x] Checklist de conclusão do [README](README.md) cumprido

## Resultado
Entrada por link no e-mail (uma vez só, 1 hora) e pelo Google simulado, sem senha. O link só é gasto quando ela aperta o botão, porque alguns programas de e-mail abrem links sozinhos. No banco ficam só os SHA-256 dos códigos. Sessão de 60 dias em cookie que a página não lê, e envios vindos de outros sites são recusados. Limites: 5 links por e-mail por hora e 30 tentativas por visitante a cada 15 minutos, contados na memória. A resposta é a mesma para e-mail com e sem conta. Ao entrar, o carrinho do navegador se junta ao da conta e acompanha a cliente em outros aparelhos; ao sair, some do navegador. Ela volta à página de origem mesmo abrindo o link em outra aba ou aparelho. O histórico de pedidos por e-mail aparece na tela da tarefa 18. Na demonstração, o link aparece na própria tela, e em produção isso é impossível. Para a tarefa 29: se houver um intermediário na frente da loja, o limite por visitante precisa ler o endereço que ele informa.
