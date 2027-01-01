# Arquitetura — Loja virtual eCraft

Versão 0.2 · 26/12/2026
Requisitos: [especificacao-funcional.md](especificacao-funcional.md). Interface: [brief-interface.md](brief-interface.md) e `prototipo/`.

Segue dois padrões da casa (documentos do projeto Trainify): o **DDD+** no backend e a **Estrutura de Projeto React** no frontend. Este arquivo diz como eles se aplicam à eCraft. Onde houver diferença, vale o que está aqui.

## 1. Visão geral

| Parte | Escolha |
|---|---|
| Backend | Go, API com a biblioteca padrão (`net/http`), sem framework |
| Banco | MySQL 8.4 (InnoDB), com `go-sql-driver/mysql`, sem ORM |
| Scripts do banco | `goose` |
| Frontend | React + TypeScript + Vite, com `react-router` |
| Publicação | Um programa só: o Go entrega a API e o site no mesmo endereço |
| Hospedagem | **Provisória, a confirmar:** AWS Lightsail de 2 GB em São Paulo, com a loja, o MySQL e o `cloudflared` em Docker Compose, atrás do plano grátis da Cloudflare. Falta confirmar, com teste de carga, que 2 GB bastam. Custos em [reports](../reports/Hospedagem%20barata%20para%20a%20eCraft.md). |

Loja e painel ficam no mesmo frontend, e o código do painel só é baixado por quem entra nele.

**Google e prévia de links:** o Go coloca título, descrição, foto, preço e dados estruturados no HTML de cada produto e departamento. O restante da página é montado no navegador. Página que não existe responde 404. Uma página nova entra em `rota.ts` e em `pagina.component.go`.

**Fotos:** cada uma tem a original, uma cópia de 400 px para o celular (`fotos/pequenas/`) e uma em JPEG para a prévia de links (`fotos/previa/`).

## 2. Pastas

```
loja-virtual-ecraft/
├── docs/
├── prototipo/                  referência visual aprovada
├── backend/
│   ├── cmd/loja/main.go        monta as dependências e inicia o servidor
│   ├── domain/                 uma pasta por contexto: produto/, estoque/, pedido/ ...
│   ├── application/
│   │   ├── component/          pagina_produto.component.go
│   │   ├── usecase/            produto.usecase.go
│   │   ├── repo/               produto.repo.go (contrato)
│   │   └── service/            pagamento.service.go (contrato)
│   ├── infrastructure/
│   │   ├── repo/               produto_mysql.repo.go, produto_mock.repo.go
│   │   ├── service/            pagamento_mock.service.go
│   │   └── migracao/           scripts do goose
│   └── interfaces/http/        controllers, sessão e entrega do site
└── frontend/
    └── src/
        ├── main.tsx
        ├── domain/             modelos de exibição e tema/
        ├── application/state/  estado das telas
        ├── infrastructure/     repo/ e service/, com versões api e mock
        ├── interface/
        │   ├── configuration/  guards/, module/, routes/
        │   ├── page/           loja/, conta/, painel/
        │   ├── widget/         botao/, card/, grid/, formulario/ ...
        │   └── util/
        └── assets/
```

## 3. Camadas

**No backend (DDD+):**

- `domain` não importa nada das outras camadas.
- `application` importa só `domain`.
- `infrastructure` e `interfaces` importam `domain` e `application`.
- Em `domain` e `application` só existem os 6 tipos do DDD+. Nada de `util`, `helper`, `mapper` ou `factory`.

**No frontend (Estrutura de Projeto React):** `domain`, `application/state`, `infrastructure` e `interface`. Não há `usecase/` nem `component/`: como as regras ficam no Go, essas camadas só repassariam chamadas.

Caminho de um pedido de dados:

```
Frontend:  Page → Service → Repo api ──HTTP──► backend
             ↑                  ↓
             └───── State ──────┘

Backend:   Controller → Component → UseCase → Repo mysql
```

## 4. Quem decide o quê

O **Go é o dono das regras**: preço, frete, frete grátis, parcelamento, estoque e situação do pedido. O **React exibe**. O domínio dele tem só modelos, tema e validações de formulário (CPF, CEP, e-mail), que o Go confere de novo. Nenhum cálculo que envolva dinheiro é repetido no React: subtotal, valor da parcela e quanto falta para o frete grátis já chegam calculados. Ao fechar a compra, o navegador diz o total que a cliente viu só para o Go recusar se ele mudou: o valor cobrado é sempre o do Go.

| No React (lógica de tela) | No Go (lógica de negócio) |
|---|---|
| Abrir menu, trocar foto, girar o banner | Preço, frete e parcelamento |
| Escolher opção e quantidade | Conferir e reservar estoque |
| Guardar o carrinho da visitante e o "A+" | Criar o pedido e mudar a situação |
| Avisar sobre CPF ou CEP errado | Conferir tudo de novo antes de gravar |
| Mostrar carregamento e erros | Login, permissões e importação do CSV |

### Por que não MVC

Foi considerado o MVC completo, com o Go montando o HTML e sem React. Seria mais simples e melhor para o Google, mas o painel daria mais trabalho (tabela de variações, ordem das fotos, prévia do CSV) e o padrão React da casa não seria usado. Com o React, a parte visual do MVC já está resolvida. No Go, o DDD+ dá lugar certo às regras delicadas, como reserva de estoque, prazo do Pix e reembolso, que no MVC costumam se espalhar entre controllers e models.

## 5. Agregados

| Agregado | Contém | Observação |
|---|---|---|
| Produto | Variações, Fotos | Um só tipo de opção por produto. Referencia departamentos por chave. |
| Departamento | Subdepartamentos | |
| Estoque | Reservas, Movimentações | Um por variação. Separado de Produto para que editar o cadastro não sobrescreva uma venda. |
| Carrinho | Itens (variação e quantidade) | Não guarda preço. O valor vem sempre do catálogo. |
| Pedido | Itens, Entrega, Pagamento, Histórico, Reembolsos | Os itens guardam nome e preço do momento da compra. |
| Cliente | Endereços, Favoritos | |
| Administrador | | |
| Banner | | |
| Configuracao | | Frete grátis, parcelamento, prazos. |
| TermoBuscado | | Base dos "Mais buscados". |

## 6. DDD+ em Go

| DDD+ | Em Go |
|---|---|
| Marcação por herança | Composição: `Produto` embute `Agregado` |
| `criar` e `carregar` | `CriarProduto` valida, `CarregarProduto` não valida |
| `carregarDeMapa` e `paraMapa` | Cada agregado tem uma estrutura `Dados`, com os nomes do JSON: `CarregarProduto(dados)` e `produto.Dados()`, que devolve uma cópia |
| Exceptions tipadas, sem sufixo | Erros tipados: `ProdutoNaoEncontrado`, `EstoqueInsuficiente` |
| `Repo.instancia` | Injeção pelo construtor, montada no `main.go` |
| State | Não existe no backend. Cada acesso é independente, e estado global misturaria dados de clientes. |

A API devolve objetos de domínio ou `Resumo...`. Em rotas públicas, sempre o `Resumo...`, para que dados internos não saiam por engano.

## 7. Estado no React

- States em `application/state/`, sem biblioteca. Avisam a tela pelo recurso nativo `useSyncExternalStore`.
- A página chama o Service, que usa o Repo e guarda o resultado no State. A página lê o State e nunca chama o Repo nem a API diretamente.
- O que se reaproveita na tela se chama `widget`. No projeto, `component` é só a orquestração do backend.
- `configuration/module/app.module.ts` é o único lugar que escolhe entre `api` e `mock`. As páginas recebem os Services por ele.
- O carrinho da visitante fica no navegador. Ao entrar na conta, ele se junta ao da cliente.

## 8. Tema

Fica em `domain/tema/` (`tema.ts`, `cor.ts`, `cores.ts`, `imagens-tema.ts`) e gera as variáveis CSS. As cores, fontes e medidas vêm do protótipo aprovado, e o "A+" é a escala de fonte do tema, em 3 níveis. O CSS usa apenas essas variáveis.

## 9. Banco de dados

- **Dinheiro em centavos**, como número inteiro. Nunca `FLOAT`.
- **Datas em UTC.** A conversão para o horário de Brasília é feita na exibição.
- **Texto em `utf8mb4` com a ordenação `utf8mb4_0900_ai_ci`:** a busca ignora acentos e maiúsculas ("croche" acha "Crochê"). Essa ordenação é do MySQL 8 e não existe em todo MariaDB, então o banco deve ser MySQL.
- **Scripts pequenos:** no MySQL, uma mudança de estrutura não é desfeita se o script falhar no meio. Cada script faz uma mudança só.
- **Fechamento do pedido:** Pedido e Estoque gravam juntos ou nenhum grava. Como um UseCase só cuida de um agregado, isso fica no contrato `FechamentoPedidoService`, implementado numa única transação, em `infrastructure/repo`, junto das consultas que ele usa. Os e-mails entram na fila nessa mesma transação e saem depois, por uma rotina: e-mail fora do ar não atrapalha a venda, e nenhuma mudança fica sem aviso. A linha do estoque fica travada (`SELECT ... FOR UPDATE`) enquanto o domínio confere o saldo, e as variações são reservadas sempre na mesma ordem, para dois pedidos não travarem um ao outro.
- **Conta:** links de entrada e sessões guardam só o SHA-256 do código secreto. O carrinho de quem entrou fica em `cliente_carrinho`, e o navegador lembra o último que enviou, para uma mudança não se perder se a página fechar.
- **Painel:** usa a mesma conta e a mesma sessão da loja. Entra quem tem o e-mail na tabela `administrador`, conferida a cada chamada, e a entrada vale 7 dias. Toda rota nasce por `painel.atender`, que já faz essa conferência.
- **Fotos do painel:** ficam numa pasta fora do site (`ECRAFT_PASTA_FOTOS`), com nome tirado do conteúdo. O servidor sempre refaz a imagem em JPEG e grava a grande, a pequena e a de prévia. A pasta precisa entrar na cópia de segurança. Trocar por um armazenamento na nuvem é trocar o `ArmazenamentoFotoService` e o `SiteComFotos`.
- **Edição ao mesmo tempo:** o produto tem uma versão. Quem salva em cima de uma versão antiga recebe um aviso, e nada é sobrescrito.
- **Textos da loja:** os textos padrão ficam em `domain/ajuda`, e só o que a família muda vai para o banco. Não existe HTML: `domain/texto.ts` separa parágrafos, listas, passos e perguntas, e o React mostra tudo como texto.
- **Mensagens de contato:** ficam na tabela `mensagem` e aparecem no painel. Um campo escondido e um limite por endereço de internet seguram o spam. A loja avisa a família por e-mail, sem levar o que a pessoa escreveu.
- **Limites por visitante:** entrar na conta, mandar mensagem e fechar pedido têm um limite por endereço de internet, guardado na memória. São 10 pedidos por hora e 30 por dia, para ninguém prender o estoque com pedidos que não vai pagar.
- **Peso das páginas:** o servidor compacta o código do site e guarda o resultado na memória. As fotos dos banners escondidos só são baixadas depois da primeira.
- **Notas fiscais:** o PDF fica numa pasta privada (`ECRAFT_PASTA_NOTAS`), nunca servida pelo site, e só o painel baixa. A pasta precisa entrar na cópia de segurança.
- **Reembolso em duas etapas:** o pedido grava a intenção com uma chave antes de chamar o provedor e confirma depois. Sem resposta, fica em andamento e a tarefa periódica repete com a mesma chave, então o dinheiro nunca sai duas vezes. A soma das devoluções nunca passa do que foi pago.
- **Pagamento repetido:** cada notificação recebida tem chave única no banco, então a segunda cópia não tem efeito.

## 10. Serviços externos

| Contrato | Agora | Depois |
|---|---|---|
| `PagamentoService` | mock | Mercado Pago |
| `FreteService` | mock | Melhor Envio |
| `EmailService` | mock | a definir |
| `LoginGoogleService` | mock | Google |
| `ArmazenamentoFotoService` | pasta local | pasta local do servidor, com cópia fora dele |
| `CepService` | ViaCEP | ViaCEP |

Ligar um serviço real é criar uma implementação nova em `infrastructure/service/`, sem mexer em telas nem regras. Os mocks nunca podem ser ligados em produção: o programa se recusa a iniciar.

## 11. Nomes de arquivo

| Onde | Padrão | Exemplo |
|---|---|---|
| Go | `nome_tecnologia.tipo.go` | `produto_mysql.repo.go` |
| TypeScript | kebab-case | `produto-api.repo.ts` |
| Páginas e widgets | PascalCase | `ProdutoPage.tsx`, `CardProduto.tsx` |

Código em português, sem abreviações em nomes de variáveis.

## 12. Testes

- **Contrato dos repos:** mock e MySQL passam pelos mesmos testes, em `infrastructure/repo/contrato`. O pedido e a conta só têm a versão MySQL: o que importa neles é a transação, e um mock não a provaria.
- **Camadas:** um teste no Go e a análise do React reprovam importações proibidas.
- **Domínio e UseCases do Go:** testes automáticos com os mocks. Foco em preço, frete grátis, parcelamento, reserva de estoque e situação do pedido.
- **Repos MySQL:** testes num banco separado, incluindo duas compras simultâneas da última peça.
- **Telas:** conferência no navegador, no celular e no computador, comparando com o protótipo.

## 13. Decisões funcionais de 26/12/2026

Tomadas na revisão do protótipo. Prevalecem sobre a especificação 0.2 onde houver diferença.

| Tema | Decisão |
|---|---|
| Reserva | Pix 30 minutos e boleto 3 dias. A loja conta o prazo e cancela o pagamento pendente. |
| SEDEX com frete grátis | A cliente paga o valor inteiro (resolve a P7). |
| Parcelamento | O mínimo de R$ 100 conta só os produtos, sem o frete. |
| Filtros | Tipo, preço, marca, cor e tamanho. |
| Banner da home | Troca automática, com botão "Pausar". |
| Novidades e Mais vendidos | Automáticos (publicados há até 30 dias, e vendas reais), com produtos fixados pelo painel. |
| Tintas | A loja não vende. Sai dos textos dos banners. |
| Painel | Construído direto, sem protótipo, com o visual da loja. |
| Saldo Mercado Pago | Não pode ser desligado no Checkout Pro (exceção ao RF-21). |

## 14. Versão construída em 31/12/2026

O que mudou em relação à especificação 0.2, além da seção 13:

| Tema | Como ficou |
|---|---|
| Serviços externos | Pagamento, frete, etiqueta, e-mails e Google são simulados até as tarefas 27 e 28. Só o ViaCEP é real. |
| Frete grátis | A família escolhe a entrega. Se ela não atender o CEP, vale a mais barata. |
| Reembolso | Total ou parcial, sempre de um pagamento. As peças só voltam ao estoque na devolução total, e se a família marcar. |
| Nota fiscal | Emitida fora da loja. O painel guarda o número e o PDF, que só a família vê. |
| Textos da loja | Editados no painel. Quem somos, privacidade e termos são rascunhos até a família salvar. |
| Contato | As mensagens chegam ao painel. A resposta sai pelo e-mail ou WhatsApp da família. |
| Acompanhamento | A página do pedido se atualiza sozinha só enquanto espera o pagamento. Depois, quem avisa é o e-mail. |
