# Brief de interface — Loja virtual eCraft

Versão 0.1 · 25/12/2026 · Status: rascunho para confirmação
Contexto de design (público, personalidade, princípios): [.impeccable.md](../.impeccable.md). Requisitos funcionais: [especificacao-funcional.md](especificacao-funcional.md).

## 1. Resumo
Interface da loja virtual eCraft (stencils, canetas de tecido, pincéis, termocolantes), usada principalmente por mulheres mais velhas, no celular e no computador. Mantém a estrutura clássica das lojas de artesanato (busca, departamentos, página de produto, carrinho), com construção mais limpa, moderna e muito mais legível que os concorrentes (Litoarte, OPA Criando Arte, Bazar Horizonte).

## 2. Ação principal
Achar o produto certo e comprar sem se perder: **escolher a opção (cor/tamanho), ver o preço e o frete, e chegar ao pagamento no Mercado Pago**.

## 3. Direção de design
- **Sensação:** acolhedora, confiável, moderna e limpa, com voz próxima ("você").
- **Tema:** claro. Branco levemente azulado como superfície, azul da logo como cor de ação.
- **Cor** (valores iniciais em OKLCH, a ajustar ao azul exato da logo e testar contraste):
  - Azul de ação: aprox. `oklch(0.45 0.18 262)`, com texto branco.
  - Superfícies e neutros tintados para o mesmo matiz (croma 0.005–0.015). Nada de preto ou branco puros.
  - Texto principal em azul-petróleo muito escuro (L ≈ 0.25). Texto secundário nunca em cinza claro: mínimo AA.
  - Apoio quente (âmbar/laranja suave): só para frete grátis, Saldão e avisos de oferta, sempre com texto escuro por cima.
  - Verde só para confirmação, vermelho só para erro.
- **Tipografia** (a confirmar disponibilidade no build):
  - Títulos: **Gabarito**, geométrica e arredondada, parente da forma do logotipo.
  - Texto: **Atkinson Hyperlegible Next**, desenhada para baixa visão, com letras bem diferenciadas.
  - Texto base 17px, escala com razão ≥ 1,25, linha de 65–75 caracteres. O botão "A+" sobe o texto para ~20px e ~23px.
- **Toque de stencil:** o recorte da flor da logo como divisória de seção, selo e ilustração de estados vazios. Poucos pontos, sem repetir em todo lugar.
- **Evitar:** carrossel automático, faixas empilhadas, menu preto, texto pequeno cinza, cantos e sombras genéricos em tudo, ícones sozinhos sem palavra.

## 4. Estratégia de layout
Mobile primeiro (tela de 360–430px), ampliando para computador com largura máxima confortável.

**Cabeçalho (todas as telas)**
- Linha 1: logo, busca grande com a palavra "Buscar", carrinho com a palavra "Carrinho" e número de itens, "Entrar".
- Linha 2 (computador): departamentos em texto grande (Stencils, Canetas de tecido, Pincéis, Termocolantes, **Saldão**, Ajuda). No celular: botão "Menu" (ícone + palavra) que abre uma gaveta com os mesmos itens em linhas grandes.
- Busca: ao tocar, mostra "Mais buscados" (RF-08) e sugere resultados ao digitar.
- Botão fixo "Precisa de ajuda?" no canto inferior (ver 6).

**Home** (de cima para baixo)
1. Banner de campanha único, editável no painel, sem rotação automática.
2. Faixa de vantagens: "Frete grátis acima de R$100", "3x sem juros", "Compra segura pelo Mercado Pago". Os valores vêm da configuração.
3. Departamentos em cartões grandes com foto e nome (2 por linha no celular, 4 no computador). O Saldão ganha cartão destacado em âmbar.
4. Novidades e Mais vendidos: duas vitrines, 4 itens cada no celular, com "Ver todos".
5. Atalho "Como comprar": 3 passos curtos que levam aos tutoriais.
6. Rodapé com contato, políticas, formas de pagamento e dados da empresa.

**Listagem**
- Título do departamento, quantidade de produtos, ordenação com palavra ("Ordenar por") e botão "Filtrar" (no celular abre painel inteiro com "Ver N produtos").
- Grade de 2 colunas no celular, 3–4 no computador. Cartão: foto quadrada, nome (até 2 linhas, sem corte), preço grande, parcelamento ("3x de R$X sem juros" quando valer), selo de Saldão ou "Sem estoque" quando aplicável. O botão do cartão leva ao produto, não adiciona direto, porque quase tudo tem variação.

**Produto**
- Galeria com foto grande e miniaturas. Nome, preço, parcelamento.
- Opções (cor/tamanho) como botões grandes com texto, a opção sem estoque riscada e rotulada "Indisponível".
- Quantidade com botões − e + grandes. Botão primário "Adicionar ao carrinho", de largura total no celular, fixo no rodapé enquanto a pessoa rola.
- Calculadora "Calcule o frete" (CEP) logo abaixo, com prazo de postagem e aviso de frete grátis.
- Descrição, medidas e peso em texto simples. Favoritar com a palavra "Favoritar".

**Carrinho**
- Itens com foto, nome, opção, quantidade editável e "Remover" em texto.
- Resumo: subtotal, frete por CEP e barra "Faltam R$X para frete grátis". Um botão primário "Continuar a compra".

**Compra (checkout), 3 passos numerados com "Passo X de 3"**
1. **Seus dados** (com opção de entrar com e-mail/Google, mas sem exigir conta).
2. **Entrega** (endereço por CEP com preenchimento automático e escolha do frete).
3. **Revisão** (itens, entrega, total e parcelamento) e botão "Ir para o pagamento", com aviso claro de que a pessoa será levada ao Mercado Pago e de que voltará à loja depois.
- Resumo do pedido sempre visível (no celular, recolhível no topo com o total).

**Depois do pagamento**
- Página de pedido com situação em linguagem simples ("Aguardando pagamento", "Pagamento confirmado", "Enviado") e passo a passo visual. Pix mostra o prazo de 30 min em destaque.

## 5. Estados principais
| Tela / elemento | Estado | O que a cliente vê |
|---|---|---|
| Busca | Sem resultado | "Não achamos nada para 'xyz'." com sugestões de departamentos, "Mais buscados" e botão de ajuda. |
| Listagem | Vazia (filtro demais) | "Nenhum produto com esses filtros." com botão "Limpar filtros". |
| Produto | Opção sem estoque | Opção riscada, "Indisponível". Se tudo estiver sem estoque, botão desativado e aviso. |
| Produto | Carregando frete | Indicador no botão "Calcular", sem travar a página. |
| Produto | CEP inválido | Mensagem ao lado do campo: "Confira o CEP: ele tem 8 números." |
| Carrinho | Vazio | Ilustração em stencil, "Seu carrinho está vazio" e botão "Ver produtos". |
| Carrinho | Preço ou estoque mudou | Aviso no próprio item, em âmbar, com o valor novo. |
| Checkout | Erro em campo | Texto abaixo do campo, em vermelho com ícone e palavra, nunca só cor. |
| Pedido | Pagamento recusado ou expirado | Explica o que houve e oferece "Tentar de novo" e "Falar com a gente". |
| Favoritos | Sem conta | Ao tocar em "Favoritar", convite curto para entrar com link por e-mail ou Google. |
| Painel e rede | Erro de rede | Mensagem de que a conexão caiu e botão "Tentar de novo", sem perder o carrinho. |

## 6. Modelo de interação
- **Foco e toque:** alvos de pelo menos 48px, com 8px ou mais de espaço entre eles. Foco do teclado bem visível (contorno azul de 3px).
- **Botão "A+":** no cabeçalho, em 3 níveis, lembrado no navegador.
- **Botão "Precisa de ajuda?":** fixo em todas as telas. Abre um painel (não uma janela em cima do conteúdo, no celular ele ocupa a tela com botão "Voltar") com: "Como comprar" (tutoriais curtos), "Dúvidas frequentes" (frete, prazos, Pix, boleto, troca) e "Falar com a gente" (WhatsApp, e-mail).
- **Feedback:** ao adicionar ao carrinho, o botão muda para "Adicionado" e aparece um aviso com "Ver carrinho" e "Continuar comprando". Nada some sozinho em menos de 6 segundos.
- **Confirmações:** remover item do carrinho mostra "Item removido. Desfazer".
- **Movimento:** pouco e funcional (transições de 150–250ms com desaceleração suave, só opacidade e transformação). Respeita "reduzir movimento" do sistema.
- **Sem armadilhas:** sem pop-ups de desconto na entrada, sem contagem regressiva falsa, sem rolagem infinita (a listagem tem "Ver mais produtos").

## 7. Requisitos de conteúdo
- **Voz:** "você", frases curtas, verbos nos botões: Buscar, Adicionar ao carrinho, Continuar, Ir para o pagamento, Acompanhar pedido. Evitar "checkout", "SKU", "login" (usar "Entrar").
- **Intervalos reais:** 100 a 1.000 produtos, 1 a ~15 variações por produto, nomes de até ~80 caracteres, 1 a 8 fotos por produto.
- **A escrever:** textos de ajuda e tutoriais ("Como comprar", "Como pagar com Pix", "Como acompanhar meu pedido"), mensagens de erro e vazio, política de trocas (7 dias, CDC), e-mails de status.
- **Imagens:** fotos variadas, então o cartão usa moldura quadrada com `object-fit: contain` sobre fundo neutro quando o fundo da foto for escuro ou irregular.
- **Dinâmico:** valores de frete grátis e parcelamento (configuráveis), banners, termos mais buscados, estoque.

## 8. Referências recomendadas do impeccable
- `typography.md` (escala, carregamento de fontes, legibilidade).
- `color-and-contrast.md` (paleta em OKLCH, contraste AA/AAA).
- `interaction-design.md` (formulários do checkout, foco, estados).
- `responsive-design.md` (mobile primeiro, gaveta de filtros e menu).
- `ux-writing.md` (rótulos, erros, estados vazios).
- `spatial-design.md` (ritmo e espaçamento entre vitrines).

## 9. Questões em aberto
1. Fontes (Gabarito e Atkinson Hyperlegible Next) a confirmar na etapa de construção.
2. Azul exato e símbolo: dependem do logo definitivo (P3). Tudo em tokens.
3. Número de WhatsApp e texto dos tutoriais (depende de P8 e da família).
4. Foto de cada departamento para os cartões da home (vem do cadastro).
5. O tamanho base do texto está em 17px, um pouco acima do "padrão" de 16px, por causa do público. É decisão de design a validar com uma pessoa do público real.

## 10. Impactos na especificação funcional
- **Saldão:** produtos com marcação "Saldão" no painel (preço baixo fixo, sem "de/por"), aba própria no menu e cartão na home. Novo requisito de catálogo.
- **Ajuda:** painel de ajuda com tutoriais e dúvidas frequentes é conteúdo estático no MVP (hoje "blog e tutoriais" está na fase 2: só o blog fica fora).
- **Acessibilidade:** botão "A+" e meta de contraste AA (WCAG 2.2) viram requisitos não funcionais.
- **Home:** faixa de vantagens e atalho "Como comprar" são blocos configuráveis no painel.
