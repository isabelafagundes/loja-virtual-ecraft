# Custo de hospedagem na AWS (posição em 31/12/2026)

**Base de cálculo usada em todas as tabelas.** 730 h/mês, on-demand, USD sem impostos. Conversão pela PTAX venda de 31/12/2026, R$ 5,6768 ([Banco Central](https://olinda.bcb.gov.br/olinda/servico/PTAX/versao/v1/odata/CotacaoDolarPeriodo(dataInicial=@a,dataFinalCotacao=@b)?@a='12-21-2026'&@b='12-31-2026'&$format=json)). Preços extraídos das listas públicas da AWS (Price List API), publicadas entre 07 e 29/12/2026. Totais são cálculo próprio sobre esses preços. Nada foi testado em conta real.

Links curtos usados abaixo:
- Lightsail: [SP](https://pricing.us-east-1.amazonaws.com/offers/v1.0/aws/AmazonLightsail/current/sa-east-1/index.csv) e [Virgínia](https://pricing.us-east-1.amazonaws.com/offers/v1.0/aws/AmazonLightsail/current/us-east-1/index.csv) (07/12/2026)
- EC2/EBS/NAT: [SP](https://pricing.us-east-1.amazonaws.com/offers/v1.0/aws/AmazonEC2/current/sa-east-1/index.csv) e [Virgínia](https://pricing.us-east-1.amazonaws.com/offers/v1.0/aws/AmazonEC2/current/us-east-1/index.csv) (29/12/2026)

## Resumo: quanto custa cada desenho por mês?

### Takeaway
O Lightsail de 2 GB em São Paulo (cerca de US$ 13,50, ou R$ 86 a 89 com impostos estimados) é o desenho mais barato de forma duradoura e previsível em sa-east-1. O EC2 t4g.small fica mais barato só enquanto durar o teste gratuito (até 31/12/2027). O desenho "de empresa" custa cerca de 6 vezes o Lightsail de 2 GB.

### Cited Findings

| Desenho | sa-east-1 (USD) | us-east-1 (USD) | SP em R$ sem imposto | SP em R$ com imposto (estimativa) |
|---|---|---|---|---|
| (a) Lightsail 2 GB + 30 GB de snapshot | 13,50 | 13,50 | 77 | 86 a 89 |
| (a) Lightsail 4 GB + 30 GB de snapshot | 25,50 | 25,50 | 145 | 162 a 169 |
| (b) EC2 t4g.small durante o teste grátis | 9,57 | 7,05 | 54 | 61 a 63 |
| (b) EC2 t4g.small sem o teste grátis | 29,13 | 19,31 | 165 | 185 a 193 |
| (c) Fargate + ALB + RDS micro + S3, mínimo | 78,47 | 49,36 | 445 | 500 a 519 |
| (c) idem, 2 tarefas e RDS small | 120,07 | 71,90 | 682 | 764 a 795 |
| (c) mínimo, com 1 NAT Gateway | 146,36 | 82,21 | 831 | 932 a 969 |

Fontes dos preços unitários: listas acima e as citadas em cada seção. As premissas de cada linha estão nas seções seguintes.

### Inferences
- Faixa de imposto: 12,15% somado por fora até 14,25% calculado "por dentro" (fator 1,166). Ver a seção de cobrança: a AWS não publica a fórmula de cálculo na página consultada.
- No Lightsail, SP e Virgínia custam o mesmo; em SP muda a franquia de tráfego (metade) e o excedente. Logo não há motivo de preço para hospedar nos EUA nesse desenho.
- As tabelas não incluem tráfego acima da franquia, domínio, monitoramento extra nem horas de trabalho.

### Gaps
- Não medi latência Brasil–Virgínia nem carga real. O dimensionamento (2 GB contra 4 GB) precisa de teste com o app e o MySQL.

## (a) Lightsail: existe em São Paulo? Planos, tráfego, snapshots, MySQL gerenciado e CPU

### Takeaway
Sim, está em São Paulo desde 12/06/2026, com os mesmos preços dos EUA, porém com metade da franquia de tráfego e excedente de US$ 0,15/GB. Material anterior a junho de 2026 que diga "não existe Lightsail no Brasil" está desatualizado.

### Cited Findings
- A AWS anunciou o Lightsail em Hong Kong, São Paulo e Espanha — [AWS What's New, jun/2026](https://aws.amazon.com/about-aws/whats-new/2026/06/amazon-lightsail-aws-regions/); data de 12/06/2026 em [aws-news.com](https://aws-news.com/article/2026-06-12-amazon-lightsail-is-now-available-in-three-additional-aws-regions)
- sa-east-1 consta na documentação, sem a marca de região que precisa ser habilitada — [Docs Lightsail](https://docs.aws.amazon.com/lightsail/latest/userguide/understanding-regions-and-availability-zones-in-amazon-lightsail.html)
- Planos Linux com IPv4 (2 vCPU): US$ 7 (1 GB RAM, 40 GB SSD), US$ 12 (2 GB, 60 GB), US$ 24 (4 GB, 80 GB). Só IPv6: US$ 5, 10 e 20 — [Preços Lightsail](https://aws.amazon.com/lightsail/pricing/)
- A lista de SP confirma: 2 GB a US$ 0,01612/h e 4 GB a US$ 0,03225/h, iguais aos da Virgínia — [lista SP](https://pricing.us-east-1.amazonaws.com/offers/v1.0/aws/AmazonLightsail/current/sa-east-1/index.csv)
- Franquia padrão de 3 TB (2 GB) e 4 TB (4 GB). São Paulo está entre as seis regiões com metade disso — [Preços Lightsail](https://aws.amazon.com/lightsail/pricing/)
- Entrada e saída consomem a franquia, mas só a saída excedente é cobrada — [Preços Lightsail](https://aws.amazon.com/lightsail/pricing/)
- Excedente de saída: US$ 0,15/GB em SP e US$ 0,09/GB na Virgínia — [lista SP](https://pricing.us-east-1.amazonaws.com/offers/v1.0/aws/AmazonLightsail/current/sa-east-1/index.csv), [lista Virgínia](https://pricing.us-east-1.amazonaws.com/offers/v1.0/aws/AmazonLightsail/current/us-east-1/index.csv)
- Snapshot: US$ 0,05/GB-mês. Disco adicional: US$ 0,10/GB-mês, em ambas as regiões — [lista SP](https://pricing.us-east-1.amazonaws.com/offers/v1.0/aws/AmazonLightsail/current/sa-east-1/index.csv)
- Banco gerenciado: US$ 15 (1 GB RAM, 40 GB, sem criptografia de dados) ou US$ 30 (2 GB, 80 GB); alta disponibilidade custa o dobro — [Preços Lightsail](https://aws.amazon.com/lightsail/pricing/)
- MySQL 8.4 no banco gerenciado: saída da CLI de 15/01/2026 lista `mysql_8_4` (8.4.7), com 8.0 como padrão — [Classmethod](https://dev.classmethod.jp/articles/lightsail-upgrade-mysql-database-major-version/). É fonte secundária, e um [guia oficial](https://docs.aws.amazon.com/lightsail/latest/userguide/amazon-lightsail-choosing-a-database.html) ainda cita só 5.7 e 8.0 (visto apenas no resumo da busca)
- CPU sustentada: 20% por vCPU nos planos de 2 e 4 GB; 10% no de 1 GB; 5% no de 512 MB. Uso abaixo disso acumula capacidade de rajada; uso acima a consome — [Docs Lightsail](https://docs.aws.amazon.com/lightsail/latest/userguide/baseline-cpu-performance.html)
- Armazenamento de objetos do Lightsail: US$ 1/mês (5 GB e 25 GB de tráfego) ou US$ 3 (100 GB e 250 GB) — [Preços Lightsail](https://aws.amazon.com/lightsail/pricing/)

| Item | 2 GB | 4 GB |
|---|---|---|
| Instância com IPv4 e SSD | 12,00 | 24,00 |
| Snapshots, 30 GB (premissa) | 1,50 | 1,50 |
| **Total USD/mês (SP ou Virgínia)** | **13,50** | **25,50** |
| Franquia em SP / Virgínia | 1,5 / 3 TB | 2 / 4 TB |

### Inferences
- 1,5 TB por mês equivale a cerca de 500 mil visitas de 3 MB. Tráfego legítimo de feira dificilmente estoura isso. Cada 100 GB excedentes em SP custam US$ 15.
- 20% de 2 vCPU equivale a 0,4 vCPU contínua. O polling de 5 s é leve e deve caber; o pico de feira usa a rajada acumulada. O 4 GB dá mais memória, não mais CPU sustentada que o 2 GB.
- MySQL rodando na própria instância permite escolher a imagem oficial 8.4 e portanto `utf8mb4_0900_ai_ci`, sem depender do banco gerenciado.
- Com app separado em banco gerenciado de US$ 15, o total iria a cerca de US$ 28,50.
- O snapshot da instância fica na mesma conta e região; convém também um dump do banco fora da AWS.

### Gaps
- Não confirmei em conta real que `mysql_8_4` está disponível no banco gerenciado de sa-east-1. Conferir com `aws lightsail get-relational-database-blueprints --region sa-east-1`.
- A documentação consultada não descreve em detalhe o comportamento quando a rajada se esgota.

## (b) EC2 t4g.small com app e MySQL

### Takeaway
Sem o teste grátis custa US$ 29,13 em SP, mais que o dobro do Lightsail com a mesma RAM. Com o teste, US$ 9,57 até o fim de 2027, com mais trabalho de configuração.

### Cited Findings

| Item | SP: preço | SP: mês | Virgínia: preço | Virgínia: mês |
|---|---|---|---|---|
| t4g.small (2 vCPU, 2 GB) | 0,0268/h | 19,56 | 0,0168/h | 12,26 |
| EBS gp3, 30 GB | 0,152/GB | 4,56 | 0,08/GB | 2,40 |
| Snapshots, 20 GB | 0,068/GB | 1,36 | 0,05/GB | 1,00 |
| IPv4 público | 0,005/h | 3,65 | 0,005/h | 3,65 |
| **Total** | | **29,13** | | **19,31** |
| **Total no teste grátis** | | **9,57** | | **7,05** |

- Preços de t4g, gp3 e snapshot — [lista EC2 SP](https://pricing.us-east-1.amazonaws.com/offers/v1.0/aws/AmazonEC2/current/sa-east-1/index.csv), [lista EC2 Virgínia](https://pricing.us-east-1.amazonaws.com/offers/v1.0/aws/AmazonEC2/current/us-east-1/index.csv)
- IPv4 público a US$ 0,005/h nas duas regiões — [lista VPC SP](https://pricing.us-east-1.amazonaws.com/offers/v1.0/aws/AmazonVPC/current/sa-east-1/index.csv), [lista VPC Virgínia](https://pricing.us-east-1.amazonaws.com/offers/v1.0/aws/AmazonVPC/current/us-east-1/index.csv)
- t4g.medium (4 GB): US$ 0,0536/h em SP e US$ 0,0336/h na Virgínia — mesmas listas EC2. Total equivalente: US$ 48,70 e US$ 31,58
- Teste grátis: 750 h/mês de t4g.small até 31/12/2027 — [página T4](https://aws.amazon.com/ec2/instance-types/t4/)
- Vale para clientes novos e existentes, com inscrição automática, e inclui São Paulo e Virgínia. Em cobrança consolidada há um só teste por organização. Desde 01/01/2028, cobra on-demand — [FAQ EC2](https://aws.amazon.com/ec2/faqs/)
- Créditos de CPU excedentes são pagos mesmo no teste — [FAQ EC2](https://aws.amazon.com/ec2/faqs/); preço de US$ 0,04 por vCPU-hora — [lista EC2 SP](https://pricing.us-east-1.amazonaws.com/offers/v1.0/aws/AmazonEC2/current/sa-east-1/index.csv)
- Linha de base do t4g.small: 20% por vCPU, com 24 créditos/hora — [página T4](https://aws.amazon.com/ec2/instance-types/t4/)
- 100 GB/mês de saída para a internet são gratuitos, somando todos os serviços e regiões — [Preços EC2](https://aws.amazon.com/ec2/pricing/on-demand/)
- Depois disso, até 10 TB: US$ 0,15/GB em SP e US$ 0,09/GB na Virgínia — [lista SP](https://pricing.us-east-1.amazonaws.com/offers/v1.0/aws/AWSDataTransfer/current/sa-east-1/index.csv), [lista Virgínia](https://pricing.us-east-1.amazonaws.com/offers/v1.0/aws/AWSDataTransfer/current/us-east-1/index.csv)

| Saída para a internet no mês | SP | Virgínia |
|---|---|---|
| até 100 GB | 0 | 0 |
| 200 GB | 15,00 | 9,00 |
| 500 GB | 60,00 | 36,00 |

### Inferences
- O tráfego é a diferença mais importante frente ao Lightsail em SP: 1,5 TB incluídos contra 100 GB.
- Em modo "unlimited", CPU a 100% o mês inteiro somaria até cerca de US$ 46,72 (2 vCPU × 80% × 730 h × 0,04). Configurar os créditos em "standard" evita essa cobrança e troca por lentidão.
- O teste não cobre EBS, snapshot e IPv4: o FAQ fala em "infraestrutura t4g.small" e não os menciona. A linha "teste grátis" assume que são cobrados.
- t4g é ARM: o binário Go precisa ser compilado para arm64.

### Gaps
- O teste grátis foi prorrogado no passado, mas não há garantia de prorrogação depois de 2027.

## (c) "Estilo empresa": ECS Fargate + ALB + RDS MySQL + S3

### Takeaway
Mínimo de US$ 78,47/mês em SP e US$ 49,36 na Virgínia, antes de qualquer visita. ALB e RDS sozinhos já somam cerca de US$ 50 em SP. Um NAT Gateway quase dobra a conta.

### Cited Findings

| Item (configuração mínima) | SP: preço | SP: mês | Virgínia: preço | Virgínia: mês |
|---|---|---|---|---|
| Fargate ARM, 1 tarefa de 0,25 vCPU e 0,5 GB | 0,0557/vCPU-h e 0,00612/GB-h | 12,40 | 0,03238 e 0,00356 | 7,21 |
| ALB, hora fixa | 0,034/h | 24,82 | 0,0225/h | 16,43 |
| ALB, 0,1 LCU médio (premissa) | 0,011/LCU-h | 0,80 | 0,008 | 0,58 |
| RDS MySQL db.t4g.micro Single-AZ | 0,034/h | 24,82 | 0,016/h | 11,68 |
| RDS gp3, 20 GB | 0,219/GB | 4,38 | 0,115/GB | 2,30 |
| S3, 5 GB | 0,0405/GB | 0,20 | 0,023/GB | 0,12 |
| ECR, 1 GB | 0,10/GB | 0,10 | 0,10/GB | 0,10 |
| 3 IPv4 públicos (2 do ALB e 1 da tarefa) | 0,005/h | 10,95 | 0,005/h | 10,95 |
| **Total** | | **78,47** | | **49,36** |

- Fontes: [ECS SP](https://pricing.us-east-1.amazonaws.com/offers/v1.0/aws/AmazonECS/current/sa-east-1/index.csv), [ECS Virgínia](https://pricing.us-east-1.amazonaws.com/offers/v1.0/aws/AmazonECS/current/us-east-1/index.csv), [ELB SP](https://pricing.us-east-1.amazonaws.com/offers/v1.0/aws/AWSELB/current/sa-east-1/index.csv), [ELB Virgínia](https://pricing.us-east-1.amazonaws.com/offers/v1.0/aws/AWSELB/current/us-east-1/index.csv), [RDS SP](https://pricing.us-east-1.amazonaws.com/offers/v1.0/aws/AmazonRDS/current/sa-east-1/index.csv), [RDS Virgínia](https://pricing.us-east-1.amazonaws.com/offers/v1.0/aws/AmazonRDS/current/us-east-1/index.csv), [ECR SP](https://pricing.us-east-1.amazonaws.com/offers/v1.0/aws/AmazonECR/current/sa-east-1/index.csv)
- Fargate x86 custa mais: 0,0696/vCPU-h e 0,0076/GB-h em SP; 0,04048 e 0,004445 na Virgínia — listas ECS acima
- RDS db.t4g.small: US$ 0,069/h em SP (50,37/mês) e US$ 0,032/h na Virgínia (23,36/mês) — listas RDS acima
- Créditos de CPU do RDS t4g: US$ 0,075 por vCPU-hora — listas RDS acima
- NAT Gateway: US$ 0,093/h e US$ 0,093/GB em SP (67,89/mês fixos); US$ 0,045 e US$ 0,045 na Virgínia (32,85/mês) — listas EC2
- MySQL 8.4 é suportado em db.t4g.micro e db.t4g.small — [Classes RDS](https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/Concepts.DBInstanceClass.Support.html)
- A versão menor mais recente no RDS é a 8.4.13 (17/11/2026) — [Versões RDS MySQL](https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/MySQL.Concepts.VersionMgmt.html)
- Rodar MySQL 8.0 no RDS gera Extended Support: US$ 0,21 por vCPU-hora em SP — [lista RDS SP](https://pricing.us-east-1.amazonaws.com/offers/v1.0/aws/AmazonRDS/current/sa-east-1/index.csv). Usar 8.4 evita isso

### Inferences
- Com 2 vCPU no db.t4g.micro, o Extended Support do 8.0 custaria cerca de US$ 307/mês em SP. É uma armadilha séria para quem escolher a versão errada.
- Dispensa NAT quem põe a tarefa em sub-rede pública com IP público e grupo de segurança restrito. A tabela assume isso, e assume ALB em duas zonas (2 IPs).
- Trocar o ALB por um Cloudflare Tunnel rodando junto da tarefa cortaria cerca de US$ 33 em SP (ALB, LCU e 2 IPs), deixando perto de US$ 45,55. Ainda é mais de 3 vezes o Lightsail de 2 GB.
- As rotinas que consultam o banco a cada 5 s podem duplicar trabalho com 2 tarefas, a menos que o código tenha trava. Verificar antes de escalar.

### Gaps
- Não incluí logs do CloudWatch, Secrets Manager nem backup além da franquia do RDS.

## Nível gratuito para contas novas

### Takeaway
Desde o modelo atual, conta nova recebe até US$ 200 em créditos, não mais 12 meses de EC2 e RDS grátis. O plano gratuito fecha a conta em até 6 meses; loja de verdade precisa do plano pago.

### Cited Findings
- US$ 100 na abertura e até US$ 100 a mais por atividades, nos dois planos — [Docs AWS](https://docs.aws.amazon.com/awsaccountbilling/latest/aboutv2/free-tier-plans.html)
- Plano gratuito: não cobra, termina em 6 meses ou quando os créditos acabam. A conta é fechada e o conteúdo é retido por 90 dias antes da exclusão — [Docs AWS](https://docs.aws.amazon.com/awsaccountbilling/latest/aboutv2/free-tier-plans.html)
- Plano pago: a conta não fecha quando os créditos acabam; passa a cobrar o excedente — [Docs AWS](https://docs.aws.amazon.com/awsaccountbilling/latest/aboutv2/free-tier-plans.html)
- Os créditos expiram 12 meses após a abertura da conta — [Termos](https://aws.amazon.com/free/terms/)

### Inferences
- Só os US$ 100 garantidos cobrem cerca de 7 meses do Lightsail de 2 GB (US$ 13,50). Os US$ 200 cobririam os 12 meses (US$ 162), se todas as atividades forem concluídas.
- No desenho (c) em SP, US$ 200 duram cerca de 2,5 meses.
- Quem já teve conta AWS pode não ser elegível como cliente novo.

### Gaps
- Não achei declaração explícita de que os créditos valem para o Lightsail. O serviço consta do [Free Tier na nova experiência](https://docs.aws.amazon.com/accounts/latest/reference/supported-services-sign-up-new.html), o que sugere que sim.

## Cobrança para clientes no Brasil

### Takeaway
A fatura vem da AWS Serviços Brasil em reais, com preço em dólar convertido na data da fatura e impostos incluídos (cerca de 12% a 17% sobre o preço de tabela). Aceita CPF. Pagamento é por cartão; Pix só quando o cartão falha.

### Cited Findings
- Contas com CPF ou CNPJ válido são atendidas pela AWS SBL. Preços continuam em USD e a fatura sai em BRL, pelo câmbio do dia da emissão — [FAQ AWS SBL](https://aws.amazon.com/legal/aws-sbl/)
- Tributos: PIS e COFINS de 9,25% somados, mais ISS de 2,9% ou 5% conforme o serviço. A NFS-e já inclui os tributos — [FAQ AWS SBL](https://aws.amazon.com/legal/aws-sbl/) (**página com data de 12/01/2021**)
- Cartões Visa, Mastercard, Amex e Elo, ou TED. Boleto não era oferecido — [FAQ AWS SBL](https://aws.amazon.com/legal/aws-sbl/)
- Pix exige fatura em BRL e cartão cadastrado como padrão, e só aparece se a cobrança no cartão falhar — [Docs AWS](https://docs.aws.amazon.com/awsaccountbilling/latest/aboutv2/manage-payment-brazil.html)
- Em 2026, IBS e CBS (1%) aparecem na nota só como informação, sem cobrança. Para 2027 a AWS não havia confirmado o efeito — [Jornal Contábil](https://jornalcontabil.com.br/noticia/reforma-tributaria-amazon-aws-anuncia-mudancas-no-faturamento-a-partir-de-2026/amp/) (fonte secundária)
- **A partir de 01/01/2027** a CBS substitui PIS/COFINS e o ISS continua na transição — [Stripe Brasil](https://support.stripe.com/questions/taxes-on-stripe-fees-for-brazil-based-businesses?locale=pt-BR) (fonte de outro setor)

### Inferences
- Se os tributos são somados: +12,15% ou +14,25%. Se calculados "por dentro": +13,8% ou +16,6%.
- Por ser cobrança local em reais, não deveria haver IOF de compra internacional.
- O orçamento deve ter folga para câmbio: cada 10% de alta do dólar aumenta a conta em 10%.

### Gaps
- Não encontrei comunicado oficial da AWS com a carga tributária de 2027. As estimativas com imposto valem para 2026 e podem mudar já em janeiro.
- A fórmula de cálculo dos impostos e a oferta atual de boleto não foram confirmadas em página oficial recente.

## Risco de surpresa na fatura: existe teto rígido?

### Takeaway
Passou a existir em setembro de 2026, mas só para contas do novo cadastro, e contas do Brasil nesse modelo ficam em Ohio (us-east-2), não em São Paulo. Para hospedar em SP, restam alertas e ações automáticas do Budgets, que não são um teto garantido.

### Cited Findings
- O "spend limit" define o máximo mensal por projeto. Ao atingir o limite, a AWS pausa o projeto e para os recursos — [Docs AWS](https://docs.aws.amazon.com/accounts/latest/reference/create-spend-limit.html)
- Mínimo: o maior valor entre US$ 20 e uma estimativa da AWS. Exige plano pago, exclui créditos e vale antes de impostos — [Docs AWS](https://docs.aws.amazon.com/accounts/latest/reference/create-spend-limit.html)
- Projeto pausado por 90 dias sem ação tem os dados **excluídos definitivamente** — [Docs AWS](https://docs.aws.amazon.com/accounts/latest/reference/create-spend-limit.html)
- Lançado em setembro de 2026 — [AWS Builder Center](https://builder.aws.com/content/3KhRoY1377bjJA9xiynASsbuSeq/aws-launched-hard-spend-limits-heres-how-they-work); a liberação era gradual e para clientes novos — [Help Net Security, 17/09/2026](https://helpnetsecurity.com/2026/09/17/aws-spend-limit-agent-set-permissions)
- O cadastro tradicional ("advanced") não tem spend limit; o novo não permite escolher a região — [Comparação AWS](https://docs.aws.amazon.com/accounts/latest/reference/sign-up-for-aws.html)
- Endereço no Brasil é alocado em us-east-2 (Ohio) — [Regiões de projetos](https://docs.aws.amazon.com/accounts/latest/reference/project-regions.html)
- Ativar recursos avançados libera outras regiões, mas remove o spend limit e é irreversível — [Docs AWS](https://docs.aws.amazon.com/accounts/latest/reference/activate-advanced-features.html)
- Ações do Budgets: aplicar política IAM ou SCP, ou agir sobre instâncias EC2 e RDS específicas — [Docs Budgets](https://docs.aws.amazon.com/cost-management/latest/userguide/budgets-controls.html)
- Os dados do Budgets são atualizados ao menos uma vez por dia — [Boas práticas](https://docs.aws.amazon.com/cost-management/latest/userguide/budgets-best-practices.html)

### Inferences
- O alerta pode chegar com até cerca de um dia de atraso, então um pico de tráfego pode acontecer antes do aviso.
- Pior caso prático no Lightsail em SP: saída além da franquia. 1 TB excedente custa cerca de US$ 150.
- A documentação cita EC2 e RDS como alvos das ações do Budgets, e não o Lightsail. Para ele, só alerta por e-mail ou automação própria.
- Uma CDN na frente (Cloudflare ou CloudFront) e fotos fora da instância reduzem o risco de tráfego.
- Para uma loja, pausa automática no dia da feira também é prejuízo. O teto protege a carteira, não as vendas.
- Ordem de risco de surpresa, do menor para o maior: Lightsail, EC2, desenho (c).

### Gaps
- Não consegui confirmar se tráfego e armazenamento deixam de ser cobrados durante a pausa.
- Não consultei os preços de us-east-2.

## E-mail (SES) e fotos (S3) nessa escala

### Takeaway
Custo irrelevante: menos de US$ 1/mês somando os dois, desde que o tráfego das fotos fique na franquia ou atrás de uma CDN.

### Cited Findings
- SES à la carte: US$ 0,10 por mil e-mails. Plano Essentials: US$ 0,16 por mil. Anexos: US$ 0,12/GB — [Preços SES](https://aws.amazon.com/ses/pricing/)
- Contas novas começam no Essentials desde 21/07/2026. A página não cita mais mensagens grátis, só os créditos — [Preços SES](https://aws.amazon.com/ses/pricing/)
- Os mesmos valores aparecem para SP — [lista SES SP](https://pricing.us-east-1.amazonaws.com/offers/v1.0/aws/AmazonSES/current/sa-east-1/index.csv)
- S3 Standard: US$ 0,0405/GB em SP e US$ 0,023/GB na Virgínia. GET: US$ 0,0056 e US$ 0,004 por 10 mil. PUT: US$ 0,007 e US$ 0,005 por mil — [S3 SP](https://pricing.us-east-1.amazonaws.com/offers/v1.0/aws/AmazonS3/current/sa-east-1/index.csv), [S3 Virgínia](https://pricing.us-east-1.amazonaws.com/offers/v1.0/aws/AmazonS3/current/us-east-1/index.csv)
- CloudFront tem plano gratuito fixo: 1 milhão de requisições, 100 GB e 5 GB de S3, sem cobrança de excedente — [Preços CloudFront](https://aws.amazon.com/cloudfront/pricing/)
- Tráfego de SP para o CloudFront custa US$ 0,00/GB — [lista SP](https://pricing.us-east-1.amazonaws.com/offers/v1.0/aws/AWSDataTransfer/current/sa-east-1/index.csv)

| Exemplo em SP | USD/mês |
|---|---|
| 2.000 e-mails no Essentials | 0,32 |
| 5 GB de fotos | 0,20 |
| 500 mil GETs | 0,28 |
| **Total** | **0,80** |

### Inferences
- Nos desenhos (a) e (b), poucos GB de fotos cabem no disco já pago; o S3 é opcional e melhora a segurança das cópias.
- O custo do S3 está na saída (US$ 0,15/GB em SP após 100 GB), não no armazenamento.

### Gaps
- SES começa em sandbox e exige pedido de liberação; não pesquisei prazo nem critérios.
- Não verifiquei o que acontece com o site ao passar da franquia do plano gratuito do CloudFront.
