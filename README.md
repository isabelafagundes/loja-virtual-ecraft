# Loja virtual eCraft

Backend em Go, frontend em React e banco MySQL. Regras em [docs/arquitetura.md](docs/arquitetura.md) e andamento em [docs/tarefas](docs/tarefas/README.md).

## Preparar (uma vez)
Precisa de Go 1.26, Node 24, Google Chrome e MySQL 8.4 (`winget install --id Oracle.MySQL --exact --version 8.4.9`). Depois:

```powershell
npm install --prefix frontend
```
```powershell
npm install --prefix e2e
```

## Desenvolver
Banco, em uma porta própria (3307). Na primeira vez, cria tudo e preenche o `backend/.env`. Para desligar, `node banco.mjs parar`:

```powershell
node banco.mjs iniciar
```

Catálogo fictício do protótipo (dentro de `backend/`, uma vez):

```powershell
go run ./cmd/loja exemplo
```

Quem cuida da loja, para entrar em `/painel` (dentro de `backend/`). Depois da primeira pessoa, as outras são cadastradas no próprio painel:

```powershell
go run ./cmd/loja administrador ana@exemplo.com "Ana Exemplo"
```

Backend, em `http://127.0.0.1:8080` (dentro de `backend/`):

```powershell
go run ./cmd/loja
```

Frontend com atualização automática, em `http://127.0.0.1:5180` (na raiz):

```powershell
npm run dev --prefix frontend
```

## Verificar tudo
Formatação, análise, testes de unidade, de integração e e2e:

```powershell
node verificar.mjs
```
