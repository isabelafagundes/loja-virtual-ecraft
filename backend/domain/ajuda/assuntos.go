package ajuda

// Assuntos na ordem da página. "1. " é um passo, "- " é uma lista, "? " é uma pergunta com a
// resposta na linha de baixo, "## " é um título, e uma linha vazia separa os parágrafos.
var Assuntos = []Assunto{
	{ID: "comprar", Titulo: "Como comprar", Aprovado: true, Padrao: `1. Ache o produto: Use a busca no alto da tela ou escolha um departamento.
2. Escolha a opção: Toque no tamanho ou na cor e depois em “Adicionar ao carrinho”.
3. Confira o frete: No carrinho, digite o CEP para ver o valor e o prazo.
4. Preencha seus dados: São 3 passos curtos. Não precisa criar conta.
5. Pague: {formas-de-pagamento}, na página segura do Mercado Pago.`},
	{ID: "pix", Titulo: "Como pagar com Pix", Aprovado: true, Padrao: `1. Escolha Pix: na hora de pagar.
2. Abra o aplicativo do seu banco: e toque em Pix.
3. Leia o código: com a câmera, ou copie e cole o código.
4. Confira o valor e confirme: você tem {prazo-do-pix}. Depois disso o pedido é cancelado e nada é cobrado.`},
	{ID: "acompanhar", Titulo: "Como acompanhar meu pedido", Aprovado: true, Padrao: `Mandamos um e-mail a cada mudança, com o link do pedido. Você também pode entrar na sua conta com o mesmo e-mail da compra.`},
	{ID: "entregas", Titulo: "Entregas e prazos", Aprovado: true, Padrao: `Postamos em até {dias-para-postar} depois do pagamento. O prazo que aparece na compra já conta esses dias.

Frete grátis a partir de {frete-gratis} em produtos, para {regioes-do-frete-gratis}, em uma das entregas. Ela aparece como “Grátis” quando você digita o CEP.`},
	{ID: "trocas", Titulo: "Trocas e devoluções", Aprovado: true, Padrao: `Você tem 7 dias, depois de receber, para desistir da compra e pedir o dinheiro de volta. É um direito seu, pelo Código de Defesa do Consumidor.

Fale com a gente e explicamos como mandar o produto de volta.`},
	{ID: "duvidas", Titulo: "Dúvidas frequentes", Aprovado: true, Padrao: `? Preciso criar conta?
Não. A conta só serve para guardar favoritos e ver seus pedidos.

? Pagar com Pix tem desconto?
O preço é o mesmo em todas as formas de pagamento.

? Posso parcelar?
Sim, em até {parcelas}x sem juros no cartão, em compras a partir de {minimo-para-parcelar}.

? O stencil pode ser lavado?
Pode. Lave logo depois de usar, antes de a tinta secar.

? As letras estão pequenas. O que eu faço?
Toque em “A+ Aumentar letra”, no alto da tela.`},
	{ID: "quem-somos", Titulo: "Quem somos", Padrao: `A eCraft é uma loja de família. Fazemos os stencils aqui e reunimos canetas de tecido, pincéis e termocolantes para o seu artesanato.`},
	{ID: "privacidade", Titulo: "Privacidade", Padrao: `Esta página conta quais dados guardamos e para quê.

## O que guardamos
- Nome, CPF, e-mail, telefone e endereço de quem compra, para entregar o pedido e emitir a nota fiscal.
- O e-mail de quem cria uma conta, para entrar sem senha, e os endereços e favoritos que você salvar.
- O que você escreve em “Falar com a gente”, com o seu nome e o seu contato, para responder.
- Os termos buscados na loja, sem dizer quem buscou.

## O que não guardamos
Os dados do seu cartão. O pagamento é feito na página do Mercado Pago.

## Com quem dividimos
Só com quem precisa para atender você: o Mercado Pago, para receber o pagamento, a transportadora, para entregar, e o serviço que envia os nossos e-mails.

## Como apagar os seus dados
Na sua conta, toque em “Excluir minha conta”. Apagamos o seu nome, os endereços, os favoritos, as suas mensagens e os dados dos pedidos já encerrados. De cada pedido ficam só o número, os produtos e os valores. Se você comprou sem conta, fale com a gente.

## Cookies
Usamos o que é preciso para a loja funcionar, como o seu carrinho. O resto só com a sua permissão, que você muda em “Cookies”, no fim da página.

## Quem responde pela loja
{razao-social}, CNPJ {cnpj}, {endereco}. Para falar sobre os seus dados: {email}.`},
	{ID: "termos", Titulo: "Termos de uso", Padrao: `Ao comprar na loja, vale o seguinte.

## Preços e estoque
Vale o preço que aparece quando você confirma o pedido. Se ele mudar enquanto o produto está no carrinho, avisamos antes de você pagar.

## Pagamento
Os produtos ficam guardados até o prazo para pagar: {prazo-do-pix} no Pix e {prazo-do-boleto} no boleto. Sem o pagamento, o pedido é cancelado e nada é cobrado.

## Entrega
O prazo aparece na compra e conta a partir da confirmação do pagamento.

## Desistência
Você pode desistir em até 7 dias depois de receber. Veja em “Trocas e devoluções”.

## Quem vende
{razao-social}, CNPJ {cnpj}, {endereco}.`},
}
