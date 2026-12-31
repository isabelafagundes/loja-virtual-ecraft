# VPS para uma loja pequena no Brasil: preços em dezembro de 2026

Coleta em **31/12/2026**, salvo data diferente indicada. Conversão: US$ 1 = R$ 5,68 e € 1 = R$ 6,01 (PTAX de venda), mais IOF de 3,5% onde indicado. Não inclui o spread do cartão nem eventual imposto somado na fatura.

## Quais são os preços atuais de 2 GB e 4 GB?

### Takeaway
Em servidor no Brasil, os menores preços oficiais para 4 GB são Hostinger KVM 1 (R$ 29,99/mês, renova a R$ 59,99) e Locaweb 4 GB (R$ 32,90, renova a R$ 63,92), ambos com contrato de 24 meses. Sem prazo longo, a Magalu Cloud (R$ 102,99) sai mais barata que Linode e Vultr em São Paulo (cerca de R$ 176 a R$ 197).

### Cited Findings

**Tabela comparativa (preço mensal)**

| Provedor / plano | Local | vCPU / RAM / disco | Tráfego | Backup / snapshot | Preço original | R$ aprox. | Fonte |
|---|---|---|---|---|---|---|---|
| **Hostinger KVM 1** | Brasil (São Paulo), sujeito a vaga | 1 / 4 GB / 50 GB NVMe | 4 TB | Semanal grátis | R$ 29,99 promo em 24 meses (R$ 719,76 no total); **renova a R$ 59,99** | 30 → 60 | [Hostinger](https://www.hostinger.com/br/servidor-vps) |
| Hostinger KVM 2 | idem | 2 / 8 GB / 100 GB NVMe | 8 TB | Semanal grátis | R$ 42,99 promo em 24 meses (R$ 1.031,76); **renova a R$ 77,99** | 43 → 78 | [Hostinger](https://www.hostinger.com/br/servidor-vps) |
| **Locaweb VPS 2 GB** | Brasil | 2 / 2 GB / 60 GB SSD | Ilimitado | 1 snapshot grátis | R$ 21,90 promo em 24 meses; **renova a R$ 31,92**; cheio R$ 39,90 | 22 → 32 | [Locaweb](https://www.locaweb.com.br/servidor-vps/) |
| **Locaweb VPS 4 GB** | Brasil | 2 / 4 GB / 70 GB SSD | Ilimitado | 1 snapshot grátis | R$ 32,90 promo em 24 meses; **renova a R$ 63,92**; cheio R$ 79,90 | 33 → 64 | [Locaweb](https://www.locaweb.com.br/servidor-vps/) |
| Magalu BV 1/2/40 | Sudeste (SE1) | 1 / 2 GB / 40 GB | Sem custo no momento | Snapshot de instância sem custo no momento | R$ 54,99 (outra página oficial diz R$ 69,99) | 55 a 70 | [Docs VM](https://docs.magalu.cloud/docs/computing/virtual-machine/instance-types-and-pricing/pricing), [Lista de preços](https://docs.magalu.cloud/docs/finops/bss/price/price-list) |
| Magalu BV 2/2/40 | SE1 | 2 / 2 GB / 40 GB | idem | idem | R$ 79,99 | 80 | [Docs VM](https://docs.magalu.cloud/docs/computing/virtual-machine/instance-types-and-pricing/pricing) |
| **Magalu BV 2/4/40** | SE1 | 2 / 4 GB / 40 GB | idem | idem | R$ 102,99 (100 GB: R$ 152,99) | 103 | [Docs VM](https://docs.magalu.cloud/docs/computing/virtual-machine/instance-types-and-pricing/pricing) |
| Vultr 2 GB | São Paulo | 1 / 2 GB / 55 GB | 2 TB | +20%; snapshot US$ 0,05/GB | US$ 15,00 (US$ 10 fora de SP) | 85; 88 com IOF | [API Vultr](https://api.vultr.com/v2/plans?per_page=500) |
| Vultr 2 vCPU / 2 GB | São Paulo | 2 / 2 GB / 65 GB | 3 TB | idem | US$ 22,50 (US$ 15 fora de SP) | 128; 132 com IOF | [API Vultr](https://api.vultr.com/v2/plans?per_page=500) |
| Vultr 4 GB | São Paulo | 2 / 4 GB / 80 GB | 3 TB | idem | US$ 30,00 (US$ 20 fora de SP) | 170; 176 com IOF | [API Vultr](https://api.vultr.com/v2/plans?per_page=500) |
| Akamai/Linode 2 GB | São Paulo (br-gru) | 1 / 2 GB / 50 GB | 2 TB | Backup US$ 3,50 | US$ 16,80 (US$ 12 na tabela geral) | 95; 99 com IOF | [API Linode](https://api.linode.com/v4/linode/types) |
| Akamai/Linode 4 GB | São Paulo (br-gru) | 2 / 4 GB / 80 GB | 4 TB | Backup US$ 7,00 | US$ 33,60 (US$ 24 na tabela geral) | 191; 197 com IOF | [API Linode](https://api.linode.com/v4/linode/types) |
| DigitalOcean 2 GB | **Sem Brasil** (EUA, Canadá, Europa, Ásia, Austrália) | 1 / 2 GB / 50 GB | 2 TB | +20% semanal ou +30% diário; snapshot US$ 0,06/GB | US$ 12,00 | 68; 71 com IOF | [DigitalOcean](https://www.digitalocean.com/pricing/droplets) |
| DigitalOcean 4 GB | idem | 2 / 4 GB / 80 GB | 4 TB | idem | US$ 24,00 | 136; 141 com IOF | [DigitalOcean](https://www.digitalocean.com/pricing/droplets) |
| Hetzner CX23 | Alemanha/Finlândia | 2 / 4 GB / 40 GB NVMe | 20 TB | Snapshot € 0,0143/GB; backup "a partir de" € 1,098 | € 5,99 sem VAT; **indisponível na página** | 36; 37 com IOF | [Hetzner](https://www.hetzner.com/cloud/cost-optimized/) |
| Hetzner CAX11 (Arm) | Alemanha/Finlândia | 2 / 4 GB / 40 GB NVMe | 20 TB | idem | € 6,49 sem VAT; **indisponível na página** | 39; 40 com IOF | [Hetzner](https://www.hetzner.com/cloud/cost-optimized/) |
| Hetzner CPX12 | Alemanha/Finlândia | 1 / 2 GB / 40 GB NVMe | 20 TB | idem | € 11,99 (Helsinque € 9,99), sem VAT | 72 (60); 75 (62) com IOF | [Hetzner](https://www.hetzner.com/cloud/regular-performance/) |
| Hetzner CPX22 | Alemanha/Finlândia | 2 / 4 GB / 80 GB NVMe | 20 TB | idem | € 19,99 (Helsinque € 16,99), sem VAT | 120 (102); 124 (106) com IOF | [Hetzner](https://www.hetzner.com/cloud/regular-performance/) |
| Hetzner CPX11 | EUA (Ashburn/Hillsboro) | 2 / 2 GB / 40 GB NVMe | 1 TB | idem | € 17,99 sem VAT | 108; 112 com IOF | [Hetzner](https://www.hetzner.com/cloud/regular-performance/) |
| Hetzner CPX21 | EUA | 3 / 4 GB / 80 GB NVMe | 2 TB | idem | € 32,49 sem VAT | 195; 202 com IOF | [Hetzner](https://www.hetzner.com/cloud/regular-performance/) |
| Contabo Cloud VPS 4 | **Sem Brasil** (UE, Reino Unido, EUA, Ásia, Austrália) | 4 / 8 GB / 100 GB SSD | "Ilimitado", com nota de rodapé não lida | 1 snapshot; preço do Auto Backup não confirmado | € 5,76 em contrato de 24 meses; a página de backup mostra também € 6,40, sem explicar | 35 a 38; 36 a 40 com IOF | [Contabo](https://contabo.com/en/pricing/), [Auto Backup](https://contabo.com/en/auto-backup) |
| Oracle Always Free A1 (Arm) | Região de origem da conta | 2 OCPU / 12 GB / até 200 GB de disco no total | 10 TB | 5 backups de volume | Grátis | 0 | [Oracle](https://docs.oracle.com/en-us/iaas/Content/FreeTier/freetier_topic-Always_Free_Resources.htm) |
| Oracle Always Free Micro (AMD) | idem | 1/8 OCPU / 1 GB (até 2 instâncias) | 50 Mbps | idem | Grátis | 0 | [Oracle](https://docs.oracle.com/en-us/iaas/Content/FreeTier/freetier_topic-Always_Free_Resources.htm) |

Backup automático da Vultr (+20%) — [Vultr](https://docs.vultr.com/support/platform/billing/how-much-does-it-cost-to-enable-automatic-backups); snapshot a US$ 0,05/GB — [Vultr](https://docs.vultr.com/support/platform/billing/does-vultr-charge-for-stored-snapshots). Os dois valores foram lidos no resumo da busca, não na página aberta.

**Detalhes por provedor**
- Com backup automático, o plano de 4 GB em São Paulo vai a US$ 36,00 na Vultr (cerca de R$ 212 com IOF) e a US$ 40,60 na Linode (cerca de R$ 239 com IOF). Cálculo sobre [API Vultr](https://api.vultr.com/v2/plans?per_page=500) e [API Linode](https://api.linode.com/v4/linode/types).
- Excedente de tráfego na Linode São Paulo: US$ 0,007/GB, contra US$ 0,005 na tabela geral — [API Linode](https://api.linode.com/v4/network-transfer/prices)
- Magalu: preços com imposto incluído, "vigentes em 02/10/2026", cobrados por segundo; o valor mensal é referência de 730 h — [Docs VM](https://docs.magalu.cloud/docs/computing/virtual-machine/instance-types-and-pricing/pricing)
- Magalu: IP público e saída de rede estão "sem custo", mas a cobrança pode começar a qualquer momento — [Lista de preços](https://docs.magalu.cloud/docs/finops/bss/price/price-list)
- Hetzner tem seis localidades, nenhuma na América do Sul: Falkenstein, Nuremberg, Helsinque, Ashburn, Hillsboro e Singapura — [Hetzner Docs](https://docs.hetzner.com/cloud/general/locations/)
- Hetzner reajustou preços duas vezes em 2026. Em 1º de abril, para clientes novos e existentes; em 15 de junho, para pedidos novos e mudanças de plano — [Hetzner, comunicado](https://www.hetzner.com/pressroom/statement-price-adjustment), [Hetzner Docs](https://docs.hetzner.com/general/infrastructure-and-availability/price-adjustment/) (lidos no resumo da busca; a segunda página deu 404 ao abrir)
- OVHcloud, fora da lista pedida: VPS-1 "a partir de" US$ 4,54, com 2 vCores, 4 GB, 40 GB NVMe, tráfego ilimitado e backup semanal incluído. A página não confirma servidor no Brasil — [OVHcloud](https://www.ovhcloud.com/en/vps/vps-brasil/)
- HostGator, fora da lista pedida (fonte de terceiros, dados de 24/12/2026): VPS NVMe 4 a R$ 33,49/mês em 3 anos. O preço cheio de 3 anos é R$ 3.830,04, contra R$ 1.204,24 na promoção — [Hackceleration](https://hackceleration.com/pt/labs/brasileiro/vps-brasil)

### Inferences
- Média de 48 meses (24 de promoção + 24 de renovação, se os preços não mudarem): Hostinger KVM 1, cerca de R$ 45/mês; Locaweb 4 GB, cerca de R$ 48/mês; Locaweb 2 GB, cerca de R$ 27/mês.
- Desembolso dos primeiros 24 meses: Hostinger KVM 1, R$ 719,76; Locaweb 4 GB, cerca de R$ 790; Locaweb 2 GB, cerca de R$ 526.
- Vultr e Linode cobram mais caro em São Paulo: +50% e +40% sobre a tabela geral.
- A Hetzner deixou de ser a opção óbvia: os planos baratos aparecem indisponíveis, os demais encareceram e não há servidor no Brasil.
- O tráfego incluído (2 TB ou mais) dificilmente será o limite de uma loja pequena. Exemplo: 100 mil visitas de 5 MB somam cerca de 500 GB.

### Gaps
- Magalu 1 vCPU / 2 GB / 40 GB: duas páginas oficiais divergem (R$ 54,99 e R$ 69,99). Confirmar na calculadora ou no console.
- Magalu: não achei o preço de snapshot de volume.
- Contabo: não confirmei o preço do Auto Backup, a taxa por região nem o limite de uso justo do tráfego.
- Hostinger: não achei o preço do backup diário nem o do plano mensal sem fidelidade.
- Locaweb: a página não informa o preço do backup pago. Só há uma proposta comercial antiga em PDF.
- Hetzner: a página mostra backup "a partir de € 1,098", sem o percentual por plano.
- Vultr: a página de preços bloqueou a leitura (403), então os valores vêm da API pública oficial.

## Qual é o câmbio e o IOF hoje?

### Takeaway
PTAX de venda em 31/12/2026: dólar a R$ 5,6768 e euro a R$ 6,0106. O IOF em compra internacional no cartão é de 3,5%.

### Cited Findings
- PTAX de fechamento, venda: dólar R$ 5,6768 em 30/12 e em 31/12; euro R$ 6,0288 em 30/12 e R$ 6,0106 em 31/12 — [Banco Central, API PTAX](https://olinda.bcb.gov.br/olinda/servico/PTAX/versao/v1/odata/)
- IOF de 3,5% sobre o valor convertido em reais, conforme o Decreto 6.306/2007 com redação do Decreto 12.499/2025, mantido pelo STF — [Jornal do Brasil, 04/12/2026](https://www.jb.com.br/editorias/2026/12/04/iof-cartao-de-credito-internacional-2026-3-5-por-cento-viagem.html)
- Ainda circulam textos com o cronograma antigo, de 3,38% em 2025, já substituído — [InfoMoney](https://www.infomoney.com.br/minhas-financas/iof-para-compras-no-exterior-com-cartao-recua-para-338-entenda-as-novas-regras/)

### Inferences
- Regra prática: multiplicar o preço em dólar por 5,88 e o preço em euro por 6,22 (câmbio + IOF) e depois somar o spread do cartão.
- Magalu e Locaweb publicam preços em reais, o que evita a oscilação do câmbio.

### Gaps
- O spread depende do banco emissor e não foi levantado.
- Não verifiquei se cada provedor estrangeiro soma imposto na fatura de clientes brasileiros.
- A Hostinger anuncia em reais, mas não confirmei se a cobrança pode sair como compra internacional, com IOF.
- Não consultei o texto do decreto na fonte oficial; o IOF vem de imprensa que o cita.

## Qual é a latência até o Brasil?

### Takeaway
Entre data centers, São Paulo–Virgínia fica perto de 115 ms e São Paulo–Frankfurt perto de 205 ms, ida e volta.

### Cited Findings
- São Paulo → Norte da Virgínia, rede da AWS: 115,24 ms — [Economize Cloud](https://www.economize.cloud/resources/aws/latency/sa-east-1-vs-us-east-1/)
- São Paulo → Frankfurt, rede da AWS: 204,81 ms — [Economize Cloud](https://www.economize.cloud/resources/aws/latency/sa-east-1-vs-eu-central-1/)
- Em teste da própria Hostinger (2022), um site voltado ao Brasil passou de 1,69 s nos EUA para 445 ms em São Paulo — [Hostinger](https://www.hostinger.com/blog/brazilian-vps-data-center/)

### Inferences
- Abrir uma conexão HTTPS nova exige algumas idas e voltas. Com servidor na Virgínia, isso soma algo como 0,3 a 0,5 s antes do primeiro byte; em Frankfurt, 0,6 a 0,8 s.
- Uma CDN com ponto no Brasil reduz o efeito nas fotos e nos arquivos estáticos, mas não nas chamadas dinâmicas da API.
- EUA é aceitável para uma loja pequena, Europa é perceptivelmente pior e Brasil é o ideal.

### Gaps
- Os números são da rede da AWS, vindos de um agregador. Não há medição a partir de operadoras móveis brasileiras nem dos provedores comparados.

## Quais são as armadilhas de cada provedor?

### Takeaway
Nos planos baratos do Brasil, o risco é a renovação perto do dobro e o contrato de 24 meses. No Oracle grátis, é perder a máquina ou nem conseguir criá-la.

### Cited Findings

**Hostinger**
- A renovação do KVM 1 custa o dobro da promoção — [Hostinger](https://www.hostinger.com/br/servidor-vps)
- O Brasil pode sumir da lista de locais quando faltam vagas. Há casos citados em abril, setembro e outubro de 2026 (fonte: um concorrente, em 17/12/2026) — [SSD Nodes](https://www.ssdnodes.com/learn/lang/pt/hostinger-vps-brazil-option-missing-at-setup)
- Trocar de local apaga os dados, e o cliente recebe recibo, não nota fiscal (fonte de terceiros) — [Hackceleration](https://hackceleration.com/pt/labs/brasileiro/vps-brasil)
- Há relato individual de julho de 2026 com 28,73% de CPU steal, isto é, CPU tomada por vizinhos, sem confirmação independente. Lido no resumo da busca, que não ligou o relato a um link específico entre as [reclamações listadas](https://www.reclameaqui.com.br/hostinger/servidor-vps-pessimo_RNgBW9Dx1gojYYmK/)
- Há reclamação sobre diferença de valor na renovação — [Reclame Aqui](https://www.reclameaqui.com.br/hostinger/reembolso-de-renovacao-diferenca-de-valores-falta-de-aviso-previo-e-clareza-de-informacao_c-LexVNVDHSJVBPx/) (a página não abriu; só título e resumo)

**Locaweb**
- O preço promocional exige 24 meses, e o VPS de 4 GB renova a quase o dobro — [Locaweb](https://www.locaweb.com.br/servidor-vps/)
- O snapshot grátis fica no próprio servidor, então não serve como único backup. Emite nota fiscal (fonte de terceiros) — [Hackceleration](https://hackceleration.com/pt/labs/brasileiro/vps-brasil)

**Oracle Always Free**
- O limite do A1 caiu de 4 OCPU / 24 GB para 2 OCPU / 12 GB em junho de 2026, sem anúncio localizado pelo autor — [DEV Community, 08/12/2026](https://dev.to/tinyvpslab/oracle-free-tier-limits-2026-the-a1-halving-15ki); o limite atual está confirmado na [Oracle](https://docs.oracle.com/en-us/iaas/Content/FreeTier/freetier_topic-Always_Free_Resources.htm)
- A Oracle pode recuperar a instância se, em 7 dias, o percentil 95 da CPU, a rede e (no A1) a memória ficarem todos abaixo de 20% — [Oracle](https://docs.oracle.com/en-us/iaas/Content/FreeTier/freetier_topic-Always_Free_Resources.htm)
- O erro "Out of host capacity" é documentado. As saídas são tentar outro domínio, esperar ou migrar para conta paga, mantendo os recursos grátis — [Oracle](https://docs.oracle.com/en-us/iaas/Content/FreeTier/freetier_topic-Always_Free_Resources.htm)
- Há relatos de falta de A1 em São Paulo, inclusive ao migrar para conta paga — [Oracle Community](https://community.oracle.com/customerconnect/discussions/tagged/arm/p1) (título lido no resumo da busca; o link exato da discussão não foi identificado)
- Há relato de conta gratuita encerrada sem aviso — [Oracle Community](https://community.oracle.com/CustomerConnect/discussion/990219/request-for-secondary-review-free-tier-tenancy-terminated-without-prior-notice-enenamzs) (só o título; a página não abriu)
- Sem SLA e sem suporte para quem usa só o gratuito; a região de origem não pode ser trocada — [DEV Community](https://dev.to/tinyvpslab/oracle-free-tier-limits-2026-the-a1-halving-15ki)

**Hetzner**
- Todos os planos CX e CAX aparecem como "currently unavailable" — [Hetzner](https://www.hetzner.com/cloud/cost-optimized/)

**Contabo**
- O preço anunciado é para 24 meses — [Contabo](https://contabo.com/en/pricing/)
- Taxa de instalação no plano de entrada em contratos de 1 e 6 meses, para pedidos após 15/04/2026. O artigo cita o "Cloud VPS 10", nome anterior ao da tabela atual — [Contabo](https://contabo.freshdesk.com/en/support/solutions/articles/103000398194-why-is-there-a-setup-fee-on-my-cloud-vps-10-order-) (lido no resumo da busca)

**Magalu Cloud**
- IP público, saída de rede e snapshot de instância estão sem cobrança só "no momento" — [Docs VM](https://docs.magalu.cloud/docs/computing/virtual-machine/instance-types-and-pricing/pricing)

**Vultr, Linode e DigitalOcean**
- A página da DigitalOcean informa cobrança por segundo desde 01/01/2026 — [DigitalOcean](https://www.digitalocean.com/pricing/droplets)

### Inferences
- Uma loja leve em Go com MySQL pode cair na regra de ociosidade da Oracle: CPU e rede tendem a ficar abaixo de 20%. No A1, manter a memória acima de 20% (cerca de 2,4 GB de 12 GB) já evita cumprir todos os critérios. A conta paga (PAYG) parece ajudar na capacidade, mas não achei regra oficial que a isente da recuperação.
- Oracle grátis serve para teste ou cópia de segurança, não como única casa de uma loja que recebe pedidos.
- Em qualquer VPS, é preciso copiar o banco e as fotos para fora do provedor.
- Vultr, Linode, DigitalOcean e Magalu cobram por uso (hora ou segundo), sem contrato longo. Dá para aumentar a máquina na semana de uma feira.
- Para esta carga, 2 GB deve bastar com o MySQL ajustado; 4 GB dá folga. É estimativa, não teste.

### Gaps
- Não achei informação sobre capacidade do A1 em Vinhedo.
- Não fiz levantamento de disponibilidade (uptime) nem de incidentes de Vultr, Linode, DigitalOcean, Magalu, Locaweb e Contabo.
- Oracle: as fontes divergem sobre a conta paga manter a franquia antiga (4 OCPU / 24 GB). Verificar no console.
