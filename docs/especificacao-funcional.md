# Especificação funcional — Loja virtual eCraft

Versão 0.2 · 25/12/2026 · Status: rascunho para validação com a família
A definição da interface está em [brief-interface.md](brief-interface.md).

## 1. Visão geral

Loja virtual própria para a eCraft, negócio familiar de artigos para artesanato: stencils fabricados pela família, canetas de tecido, pincéis para pintura, termocolantes e itens relacionados. O domínio é **lojaecraft.com**. A loja anterior, feita numa plataforma pronta que foi desativada, não será migrada, a não ser pelo catálogo de produtos.

Referência de experiência: [Bazar Horizonte](https://www.bazarhorizonte.com.br/). Dela vêm o menu de departamentos, a busca com termos mais buscados, o frete grátis e as faixas de campanha na home.

### Premissas fechadas
| Tema | Decisão |
|---|---|
| Canal | Só online. Não há loja física, e o estoque é próprio do site. |
| Público | Varejo. Não há atacado nem tabela de revendedor. |
| Produtos | Só pronta entrega, sem encomenda nem personalização. |
| Pagamento | Mercado Pago **Checkout Pro** (o cliente é redirecionado para pagar). |
| Frete | Melhor Envio, com frete grátis configurável. |
| Nota fiscal | Emitida fora do site, por enquanto. |
| Construção | Feita com o Claude, em hospedagem gerenciada. |

## 2. Perfis de usuário

- **Visitante**: navega, busca, monta o carrinho e compra sem criar conta.
- **Cliente com conta**: tem tudo do visitante, mais favoritos e histórico de pedidos.
- **Administrador**: de 2 a 3 pessoas da família, todas com acesso total ao painel.

## 3. Escopo

### 3.1 MVP (lançamento)
1. Vitrine: home, departamentos, listagem com filtros, busca e página de produto com variações.
2. Carrinho e checkout como visitante ou cliente, com frete e pagamento pelo Mercado Pago.
3. Conta de cliente com login por link mágico e Google, e favoritos.
4. Acompanhamento do pedido e e-mails de status.
5. Painel administrativo: produtos, variações, estoque, pedidos, reembolsos e banners.
6. **Importação de produtos por CSV**, com prévia.
7. Páginas institucionais, de políticas e de ajuda.

### 3.2 Fase 2 (fora do MVP)
Cupons de desconto, relatórios de vendas, blog, avaliações e fotos de clientes, aviso de carrinho abandonado, emissão automática de nota fiscal, WhatsApp automático, solicitação de troca pelo site, atacado, e o script que converte os PDFs dos produtos em planilha.

## 4. Requisitos funcionais

### 4.1 Catálogo e vitrine
- **RF-01** O catálogo organiza os produtos em departamentos (menu principal), por exemplo Stencils, Canetas de tecido, Pincéis e Termocolantes. Um departamento pode ter subdepartamentos (por exemplo, em Stencils: Crochê, Barrado, Centro e Baby), e um produto pode estar em mais de um. A lista final será definida no cadastro.
- **RF-02** Um produto tem nome, descrição, marca, departamento, fotos (várias, com uma principal) e pelo menos uma variação.
- **RF-03** Toda variação tem SKU próprio, opção (por exemplo cor ou tamanho), preço, estoque, peso e medidas. Um produto sem variação real tem uma variação única.
- **RF-04** A página de produto mostra as fotos, as opções, o preço, a disponibilidade da opção escolhida, o prazo de postagem e o parcelamento, e permite calcular o frete pelo CEP.
- **RF-05** Uma opção sem estoque aparece como indisponível e não pode ser comprada.
- **RF-06** A listagem permite ordenar (relevância, preço, novidades) e filtrar por departamento, faixa de preço, marca e opção (cor, tamanho).
- **RF-07** A busca procura por nome, código, marca e departamento, e sugere resultados enquanto o cliente digita.
- **RF-08** A busca mostra uma lista dos **termos mais buscados**, calculada pelas buscas reais dos clientes.
- **RF-09** A home tem banners de campanha (por exemplo promoções e novidades), geridos no painel, e vitrines de produtos em destaque.
- **RF-10** O preço é o mesmo em todas as formas de pagamento, sem desconto por Pix.
- **RF-61** **Saldão:** o painel permite marcar produtos como "Saldão" (sobras de estoque vendidas sempre no mesmo preço baixo, sem preço "de/por"). Eles aparecem na aba "Saldão" do menu, ganham um selo na listagem e um cartão de destaque na home. Cupons e preço promocional com data continuam na fase 2.

### 4.2 Carrinho
- **RF-11** O carrinho aceita adicionar, alterar a quantidade e remover itens, limitado ao estoque da variação.
- **RF-12** O carrinho persiste no navegador do visitante e, se houver login, na conta do cliente.
- **RF-13** O carrinho mostra o subtotal, o frete por CEP e quanto falta para o frete grátis.
- **RF-14** Se o preço ou o estoque mudar entre a adição ao carrinho e o pagamento, o sistema avisa o cliente e usa o valor vigente.

### 4.3 Checkout
- **RF-15** O checkout vale para visitante e cliente logado. O visitante informa nome, e-mail, CPF, telefone e endereço de entrega. A conta é oferecida de forma opcional, depois da compra.
- **RF-16** O endereço é preenchido pelo CEP, com consulta automática do logradouro.
- **RF-17** O cliente escolhe o serviço de entrega entre as opções devolvidas pelo Melhor Envio, com preço e prazo. O prazo exibido é o prazo da transportadora somado ao prazo de postagem.
- **RF-18** Ao confirmar, o sistema cria o pedido com status "Aguardando pagamento", reserva o estoque e redireciona o cliente ao Checkout Pro do Mercado Pago.
- **RF-19** Ao voltar do Mercado Pago, o cliente vê a página de resultado (pago, pendente ou recusado), com o link para acompanhar o pedido.
- **RF-20** O status do pedido só muda por notificação confirmada do Mercado Pago (webhook), nunca pelo retorno do navegador.

### 4.4 Pagamento
- **RF-21** Formas ligadas por padrão: cartão de crédito, Pix, boleto e saldo Mercado Pago. Cada uma pode ser desligada na configuração do Checkout Pro.
- **RF-22** O cartão parcela em até 3x **sem juros**, só em compras de valor igual ou superior a **R$100**. Abaixo disso, é à vista. O valor mínimo e o número de parcelas são configuráveis no painel.
- **RF-23** A loja absorve a taxa do parcelamento sem juros.
- **RF-24** Reserva de estoque até o pagamento: **30 minutos** no Pix e **3 dias** no boleto. Passado o prazo sem pagamento, o pedido é cancelado automaticamente e o estoque volta. Os prazos ficam configuráveis.
- **RF-25** Pagamento recusado: o cliente pode tentar de novo com outra forma, sem refazer o carrinho, enquanto o pedido estiver dentro da reserva.

### 4.5 Frete
- **RF-26** O sistema calcula o frete pelo CEP de destino, pelo peso e pelas medidas dos itens, via Melhor Envio.
- **RF-27** **Frete grátis** para pedidos a partir de **R$100**, para todo o Brasil, no serviço mais barato. O cliente que quiser outro serviço, como o SEDEX, paga por ele. Se paga só a diferença para o serviço grátis ou o valor inteiro está em aberto (P7).
- **RF-28** O valor mínimo, as regiões e o serviço elegível ao frete grátis são configuráveis no painel.
- **RF-29** O painel permite gerar a etiqueta pelo Melhor Envio e registrar o código de rastreio do pedido.
- **RF-30** Produto sem peso ou medidas não pode ser publicado.

### 4.6 Conta do cliente e favoritos
- **RF-31** O login é por **link mágico por e-mail** ou por **Google**. Não há senha.
- **RF-32** Quem comprou como visitante e depois entra com o mesmo e-mail encontra o histórico dos pedidos.
- **RF-33** Só o cliente logado pode favoritar produtos. Quem não está logado e tenta favoritar é levado ao login e volta ao produto.
- **RF-34** A conta mostra os dados pessoais, os endereços, os pedidos e a lista de favoritos.
- **RF-35** O cliente pode pedir a exclusão da conta e dos dados, conforme a LGPD.

### 4.7 Acompanhamento e comunicação
- **RF-36** Todo pedido tem uma **página de acompanhamento** acessível por link seguro e não adivinhável, sem login.
- **RF-37** Status do pedido: Aguardando pagamento, Pago, Em separação, Enviado, Entregue, Cancelado e Reembolsado.
- **RF-38** O cliente recebe e-mail a cada mudança relevante: pedido recebido, pagamento confirmado, pedido enviado (com o rastreio), entregue, cancelado e reembolsado.
- **RF-39** O pedido pendente de pagamento (Pix ou boleto) manda um e-mail com a orientação para pagar e o prazo.

### 4.8 Pós-venda
- **RF-40** O cliente pede troca, devolução ou cancelamento pelo contato (formulário e WhatsApp), e a família decide.
- **RF-41** O painel permite o **reembolso total ou parcial** pelo Mercado Pago a partir do pedido, com registro de motivo e responsável.
- **RF-42** O direito de arrependimento de 7 dias do CDC consta na política e orienta o prazo para a devolução.

### 4.9 Painel administrativo
- **RF-43** O acesso ao painel é por login individual (e-mail ou Google). Só as pessoas cadastradas como administradoras entram. Todas têm o mesmo poder.
- **RF-44** Produtos: criar, editar, duplicar, ativar e desativar, e arquivar. Editar as variações numa tabela. Subir várias fotos de uma vez e reordená-las.
- **RF-45** Estoque: ajuste manual por variação, com histórico (quem alterou, quando e por quê), e alerta de estoque baixo.
- **RF-46** Pedidos: listar e filtrar por status, ver o detalhe, alterar o status (separado, enviado), gerar etiqueta, informar o rastreio, anexar o número ou o PDF da nota fiscal e reembolsar.
- **RF-47** Banners e vitrines da home: criar, ordenar, programar a data de início e fim, e ativar. A faixa de vantagens (frete grátis, parcelamento, compra segura) usa os valores das configurações, e o atalho "Como comprar" pode ser ligado e desligado.
- **RF-48** Configurações: frete grátis (valor, regiões, serviço), parcelamento (valor mínimo e número de parcelas), prazo de reserva, prazo de postagem, formas de pagamento e textos das páginas de política.
- **RF-49** O painel mostra o status das integrações (Mercado Pago e Melhor Envio) e registra as notificações recebidas, para facilitar a investigação de problemas.

### 4.10 Importação de produtos por CSV
- **RF-50** O painel tem a tela "Importar produtos", com um modelo de planilha para baixar.
- **RF-51** **Formato:** uma linha por variação, agrupadas por um **código do produto**. Colunas mínimas: código do produto, nome, descrição, departamento, marca, SKU, opção (nome e valor), preço, estoque, peso e medidas. Colunas opcionais: subdepartamentos e saldão (sim ou não).
- **RF-52** Antes de gravar, o sistema mostra uma **prévia** linha a linha, com o que será criado, atualizado ou rejeitado, e o motivo de cada erro.
- **RF-53** Só grava depois da confirmação da pessoa. Linhas inválidas não impedem a gravação das válidas, e voltam num arquivo para correção.
- **RF-54** Se o código do produto ou o SKU já existe, o produto é **atualizado**. O estoque informado substitui o atual, e isso fica registrado no histórico.
- **RF-55** O CSV **não traz imagens**. As fotos são enviadas no painel, em lote, e ligadas ao produto pelo código no nome do arquivo (por exemplo `ST-001.jpg` ou `ST-001_2.jpg`).
- **RF-56** Produto importado sem foto fica como rascunho e só é publicado quando tiver ao menos uma foto.
- **RF-57** Departamentos citados no CSV que ainda não existem são sinalizados na prévia, e o sistema não cria departamentos sem confirmação.

### 4.11 Páginas e conteúdo
- **RF-58** Institucional: quem somos, contato com WhatsApp e e-mail, e horário de atendimento.
- **RF-59** Políticas e ajuda: trocas e devoluções, privacidade (LGPD), termos de uso, entrega e prazos, e perguntas frequentes.
- **RF-60** Aviso de cookies com a opção de recusar o que não é essencial.
- **RF-62** **Ajuda:** um botão fixo "Precisa de ajuda?" aparece em todas as telas e abre um painel com tutoriais curtos ("Como comprar", "Como pagar com Pix", "Como acompanhar meu pedido"), as dúvidas frequentes e o contato (WhatsApp e e-mail). Os textos são páginas estáticas editadas pela família, e o blog continua na fase 2.
- **RF-63** **Tamanho do texto:** um botão "A+" no cabeçalho aumenta o texto em até 3 níveis, e a escolha fica lembrada no navegador.

## 5. Regras de negócio

| Regra | Valor padrão | Onde muda |
|---|---|---|
| Frete grátis a partir de | R$100, Brasil todo, serviço mais barato | Painel |
| Parcelamento sem juros | até 3x, compras ≥ R$100 | Painel |
| Reserva de estoque no Pix | 30 minutos | Painel |
| Reserva de estoque no boleto | 3 dias | Painel |
| Prazo de postagem | até 2 dias úteis | Painel |
| Desconto por forma de pagamento | nenhum | — |
| Direito de arrependimento | 7 dias (CDC) | Política |

## 6. Requisitos não funcionais

- **Desempenho e dispositivos:** uso confortável no celular, que deve ser o principal acesso. Páginas de produto leves, com imagens otimizadas.
- **Segurança:** o site não guarda dados de cartão, que ficam no Mercado Pago. Credenciais em variáveis de ambiente. O painel exige login. O link de acompanhamento é aleatório e longo.
- **LGPD:** coletar só o necessário, ter política de privacidade e permitir exclusão de dados.
- **SEO:** URLs limpas, títulos e descrições por produto e departamento, mapa do site e dados estruturados de produto.
- **Confiabilidade:** o webhook do Mercado Pago deve ser idempotente (a mesma notificação duas vezes não duplica o efeito) e o sistema deve reconciliar pedidos pendentes caso uma notificação se perca.
- **Estoque:** a reserva e a baixa de estoque devem ser atômicas, para que o último item não seja vendido duas vezes.
- **Acessibilidade:** o público principal é de pessoas mais velhas. Contraste mínimo WCAG 2.2 AA, texto base de 17px, alvos de toque de pelo menos 48px, navegação por teclado com foco visível, texto alternativo nas imagens, ícones sempre acompanhados de palavra e respeito à preferência de reduzir movimento.

## 7. Integrações

| Serviço | Uso |
|---|---|
| Mercado Pago, Checkout Pro | Criação da preferência de pagamento, webhook de status e reembolsos. |
| Melhor Envio | Cotação de frete, geração de etiqueta e rastreio. |
| Google (login) | Entrada de clientes e administradores. |
| E-mail transacional | Link mágico e e-mails de pedido. |
| ViaCEP ou equivalente | Preenchimento do endereço pelo CEP. |

## 8. Pendências

| # | Pendência | Responsável | Impacto |
|---|---|---|---|
| P1 | Validar com os pais as formas de pagamento ligadas por padrão (cartão, Pix, boleto, saldo MP) e o custo do parcelamento sem juros. | Responsável do projeto | Configuração do Checkout Pro. |
| P2 | Obter acesso à conta do Mercado Pago dos pais e criar a aplicação, com as credenciais de teste e de produção. | Responsável do projeto e pais | Bloqueia o teste do checkout. |
| P3 | Logo novo. O site nasce com o logo atual e troca depois. | Família | Visual. |
| P4 | Criar a conta no Melhor Envio e conectar o remetente. | Responsável do projeto | Bloqueia o frete. |
| P5 | Lista de departamentos e dados de peso e medidas de cada produto. | Família | Cadastro e frete. |
| P6 | Dados dos produtos estão em PDFs (fotos e código). Cadastro manual ou planilha feita à mão até o script existir. | Família | Prazo do cadastro. |
| P7 | Frete grátis em serviço superior: confirmar se o cliente paga só a diferença para o SEDEX ou o valor inteiro. | Responsável do projeto | RF-27. |
| P8 | Dados da empresa para rodapé e políticas (razão social, CNPJ, endereço, contato). | Família | Páginas legais. |

## 9. Critérios de aceite do MVP

1. Um visitante encontra um produto pela busca, escolhe a variação, calcula o frete, paga no Pix, no cartão e no boleto em ambiente de teste, e vê o pedido como "Pago".
2. Um Pix não pago em 30 minutos cancela o pedido e devolve o estoque.
3. Um pedido acima de R$100 mostra frete grátis no serviço mais barato e parcela em até 3x sem juros. Um pedido abaixo disso não faz nenhuma das duas coisas.
4. O administrador importa um CSV com variações, vê a prévia com erros, confirma, liga as fotos pelo código e publica os produtos.
5. O administrador gera a etiqueta, informa o rastreio e o cliente recebe o e-mail de envio.
6. O administrador reembolsa um pedido pelo painel, e o status e o e-mail mudam.
7. O cliente entra por link mágico e por Google, favorita um produto e vê o histórico dos pedidos, inclusive de compras feitas como visitante.
8. Duas pessoas comprando o último item ao mesmo tempo: só uma conclui a compra.
