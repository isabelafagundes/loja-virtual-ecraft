# Tarefa 03 — E2E e verificação única

**Depende de:** 02
**Requisitos:** RNF Confiabilidade

## Objetivo
Um comando só que diz se o projeto está saudável.

## O que fazer
- [x] O Go entrega o site compilado, com as rotas do React funcionando ao recarregar
- [x] Playwright em `e2e/`, em tamanho de celular e de computador
- [x] Comando `verificar` que roda formatação, análise, unidade, integração e e2e
- [x] README com os comandos do dia a dia

## Testes
**Unidade**
- [x] Entrega do site: arquivo, rota do React e caminho fora da pasta

**Integração**
- [x] Go servindo o site e a API no mesmo endereço

**E2E**
- [x] A loja abre, o A+ aumenta e continua após recarregar, rota inexistente mostra aviso
- [x] Verificação automática de acessibilidade (axe)

## Pronto quando
- [x] `verificar` passa do início ao fim e falha quando um teste falha
- [x] Checklist de conclusão do [README](README.md) cumprido

## Resultado
Concluída em 26/12/2026.

- `node verificar.mjs` passa em cerca de 40 segundos: Go, React e 10 testes e2e, em celular e computador.
- O verificador parou em duas falhas reais durante a tarefa: um conflito de rotas que derrubaria o servidor e o navegador ausente nos e2e.
- Os e2e usam o Chrome instalado no computador e reprovam qualquer erro de console.
- Acessibilidade conferida com o axe nos três tamanhos de letra.
