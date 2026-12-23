---
id: ace-l-2.3c
exam: gcp-ace
exam_version: "exam guide current on 2026-11-22 (PDF carries no date)"
objective_ids: [ace-2.3]
lang: pt-br
title: "Balanceamento de carga, DNS e conectividade híbrida"
summary: "Escolha um tipo de balanceador de carga, crie backends com verificação de integridade, publique nomes com o Cloud DNS e conecte o ambiente local com VPN ou Interconnect."
origin: ai-draft
sources:
  - url: https://cloud.google.com/load-balancing/docs/load-balancing-overview
    title: "Cloud Load Balancing overview (Google Cloud)"
    checked: 2026-11-23
    expect: ["load balancer"]
  - url: https://cloud.google.com/load-balancing/docs/health-checks
    title: "Health checks overview (Google Cloud)"
    checked: 2026-11-23
    expect: ["health check"]
  - url: https://cloud.google.com/dns/docs/overview
    title: "Cloud DNS overview (Google Cloud)"
    checked: 2026-11-23
    expect: ["cloud dns"]
  - url: https://cloud.google.com/network-connectivity/docs/vpn/concepts/overview
    title: "Cloud VPN overview (Google Cloud)"
    checked: 2026-11-23
    expect: ["ha vpn"]
  - url: https://cloud.google.com/network-connectivity/docs/interconnect/concepts/overview
    title: "Cloud Interconnect overview (Google Cloud)"
    checked: 2026-11-23
    expect: ["interconnect"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Cenário operacional
A camada web da loja roda em um grupo de instâncias gerenciado em duas regiões. Clientes do mundo inteiro usam `shop.retail.example`, e a empresa quer que a região saudável mais próxima responda, o TLS seja encerrado na borda, e um serviço interno seja acessível apenas de dentro da VPC. Enquanto isso, o data center precisa se conectar à VPC com links criptografados agora e com um link dedicado depois.
:::

## Balanceadores, Cloud DNS e links híbridos

### Cloud Load Balancing

Os balanceadores de carga do Google são serviços gerenciados, não VMs que você executa. Você escolhe pelo **tipo de tráfego** (HTTP(S), TCP/SSL, UDP), pelo **escopo** (externo ou interno) e pelo **escopo de implantação** (global ou regional). A nomenclatura dos produtos segue a função, por exemplo **Application Load Balancer externo global**, **Application Load Balancer interno regional**, **Network Load Balancer passthrough externo** e **Network Load Balancer passthrough interno**.

| Necessidade | Escolha típica |
|---|---|
| Site público, HTTP(S), várias regiões, um IP anycast | Application Load Balancer externo global |
| HTTP(S) entre serviços internos em uma região | Application Load Balancer interno regional |
| TCP ou UDP, preservar o IP do cliente, alto desempenho | Network Load Balancer passthrough (externo ou interno) |
| Proxy TCP com descarregamento de TLS para não HTTP | Network Load Balancer proxy |

Partes de um Application Load Balancer: uma **regra de encaminhamento** com um endereço IP, um **proxy HTTPS de destino** com um certificado SSL, um **mapa de URLs** para roteamento por host e caminho, **serviços de backend** com verificações de integridade, e **backends** como grupos de instâncias gerenciados, NEGs sem servidor (Cloud Run) ou buckets do Cloud Storage. Os balanceadores globais podem ativar o **Cloud CDN** e as políticas de segurança do **Cloud Armor** para cache e proteção WAF.

### Verificações de integridade

Uma **verificação de integridade** testa os backends em uma porta e um caminho, em intervalos regulares. Depois de um número de falhas, um backend é marcado como não saudável e não recebe novo tráfego, e quando se recupera volta a participar. As sondagens partem dos intervalos do Google `130.211.0.0/22` e `35.191.0.0/16`, então as regras de firewall precisam permitir esse tráfego.

### Cloud DNS

O **Cloud DNS** hospeda zonas DNS autoritativas na rede do Google. Uma **zona pública** responde à internet. Uma **zona privada** responde apenas para as redes VPC que você selecionar, o que é adequado para nomes de serviços internos. Os conjuntos de registros mapeiam nomes para endereços, e o SLA e a publicação anycast são gerenciados. O **encaminhamento e o peering de DNS** permitem que as VPCs resolvam nomes locais e compartilhem zonas.

### Conectividade híbrida

| Opção | O que é | Uso |
|---|---|---|
| HA VPN | Túneis IPsec pela internet, SLA de 99,99 por cento quando configurado com dois túneis | Rápido, criptografado, largura de banda moderada |
| Dedicated Interconnect | Conexão física direta em um data center de colocation | Alta largura de banda, baixa latência, você gerencia o cross-connect |
| Partner Interconnect | Conexão por meio de um provedor de serviço | Quando você não consegue alcançar uma instalação do Google |
| Cross-Cloud Interconnect | Link para outro provedor de nuvem | Multinuvem |

Todas usam o **Cloud Router**, que troca rotas com o roteador local por meio de **BGP**, então as rotas são atualizadas automaticamente. O Dedicated e o Partner Interconnect não são criptografados por padrão; o MACsec, ou uma HA VPN sobre o Interconnect, acrescenta criptografia.

O **peering de VPC** conecta duas VPCs de forma privada. O peering não é transitivo, e os intervalos não podem se sobrepor. A **VPC compartilhada** compartilha uma rede de um projeto host com projetos de serviço (lição 3.3).

## Rotear tráfego externo e local

Crie um Application Load Balancer externo global à frente de um grupo de instâncias gerenciado existente, `web-mig`, em `europe-west4`:

```bash
gcloud compute health-checks create http web-hc --port=8080 --request-path=/healthz

gcloud compute backend-services create web-be --global \
  --load-balancing-scheme=EXTERNAL_MANAGED --protocol=HTTP --health-checks=web-hc
gcloud compute backend-services add-backend web-be --global \
  --instance-group=web-mig --instance-group-region=europe-west4

gcloud compute url-maps create web-map --default-service=web-be
gcloud compute ssl-certificates create web-cert --domains=shop.retail.example --global
gcloud compute target-https-proxies create web-proxy --url-map=web-map --ssl-certificates=web-cert
gcloud compute addresses create web-ip --global
gcloud compute forwarding-rules create web-fr --global \
  --load-balancing-scheme=EXTERNAL_MANAGED --network-tier=PREMIUM \
  --address=web-ip --target-https-proxy=web-proxy --ports=443
```

Aponte o nome para o endereço com o Cloud DNS:

```bash
gcloud dns managed-zones create retail-zone --dns-name=retail.example. --description="public zone"
gcloud dns record-sets create shop.retail.example. --zone=retail-zone --type=A --ttl=300 \
  --rrdatas=$(gcloud compute addresses describe web-ip --global --format="value(address)")
```

Crie uma HA VPN até o data center, com dois túneis e um Cloud Router para o BGP:

```bash
gcloud compute vpn-gateways create ha-gw --network=retail-vpc --region=europe-west4
gcloud compute routers create vpn-router --network=retail-vpc --region=europe-west4 --asn=64514
gcloud compute external-vpn-gateways create onprem-gw --interfaces=0=203.0.113.10,1=203.0.113.11
gcloud compute vpn-tunnels create tun0 --region=europe-west4 --vpn-gateway=ha-gw --interface=0 \
  --peer-external-gateway=onprem-gw --peer-external-gateway-interface=0 \
  --shared-secret="$SECRET" --router=vpn-router --ike-version=2
```

Um segundo túnel na interface 1 completa o par, e as sessões BGP no roteador trocam as rotas. Use o Secret Manager para o segredo compartilhado.

### Guia de decisão para links híbridos

| Situação | Escolha |
|---|---|
| Precisa de conectividade criptografada nesta semana | HA VPN |
| Tráfego sustentado de vários gigabits, baixa latência | Dedicated Interconnect |
| Sem presença de colocation perto do Google | Partner Interconnect |
| Duas VPCs no Google Cloud | Peering de VPC ou VPC compartilhada |

### Níveis de rede Premium e Standard

O tráfego entre usuários e o Google pode trafegar pelo backbone do Google na maior parte do caminho (Premium Tier), ou sair da rede do Google perto da região de origem e atravessar a internet pública (Standard Tier). O Premium é o padrão e é exigido para o balanceamento de carga global com um único endereço anycast. O Standard Tier é mais barato e adequado a serviços regionais em que a latência até usuários distantes importa menos. O nível é escolhido no endereço IP ou na regra de encaminhamento, e uma questão de prova que menciona "menor custo para uma ferramenta interna regional" pode estar apontando para o Standard Tier, enquanto "menor latência no mundo" aponta para o Premium.

### Protegendo a entrada

Anexe uma política de segurança do **Cloud Armor** ao serviço de backend para filtrar por intervalo de IP, país ou um conjunto de regras WAF predefinido, e para limitar a taxa de clientes abusivos. Use **certificados gerenciados pelo Google**, para que a renovação não exija nenhuma ação, e configure um redirecionamento de HTTP para HTTPS com uma segunda regra de encaminhamento ou com um redirecionamento no mapa de URLs. Para serviços privados, um **Application Load Balancer interno** usa uma sub-rede somente-proxy na região, que precisa existir antes que o balanceador funcione. Um erro comum é criar o balanceador interno, não ver nenhum backend saudável e esquecer a regra de firewall da verificação de integridade ou a sub-rede somente-proxy.

### Resolução de nomes dentro e fora

As zonas DNS privadas do Cloud DNS se associam a redes VPC, então `db.internal.retail.example` resolve apenas por dentro. Para resolver nomes locais a partir do Google Cloud, crie uma **zona de encaminhamento** que envia as consultas de `corp.example` para os servidores DNS locais pela VPN ou pelo Interconnect. Para que hosts locais resolvam nomes privados do Google Cloud, crie uma **política de servidor de entrada** que forneça um endereço interno para consulta. Também mantenha os TTLs baixos antes de uma migração ou troca, por exemplo 60 segundos, um dia antes, para que os clientes captem a mudança rapidamente.

## Pontos de atenção operacionais

- **Esquecer as regras de firewall da verificação de integridade.** O balanceador de carga informa que não há backends saudáveis.
- **Escolher um balanceador HTTP(S) para tráfego que não é HTTP.** Use um Network Load Balancer para TCP ou UDP.
- **Esperar que o peering de VPC seja transitivo.** Faça o peering de cada par ou use um desenho em hub.
- **Usar um único túnel de VPN.** O SLA de 99,99 por cento exige a configuração HA com redundância nos dois lados.
- **Presumir que o tráfego do Interconnect é criptografado.** Adicione MACsec ou uma VPN de sobreposição.
- **Esperar um certificado gerenciado sem apontar o DNS.** Os certificados gerenciados pelo Google são provisionados depois que o DNS aponta para o balanceador de carga.

:::warning Combine o escopo e o protocolo do balanceador de carga com a localização do cliente
Escolha um **external Application Load Balancer** para roteamento HTTP/HTTPS global com URL maps e Cloud Armor WAF, um **regional internal Application Load Balancer** para cargas HTTP privadas na VPC e um **passthrough Network Load Balancer** quando os clientes precisarem preservar o IP de origem ou usar protocolos TCP/UDP que não sejam HTTP.
:::

:::predict Um data center local precisa de conectividade privada e criptografada com uma VPC do Google Cloud pela internet pública, em até duas horas, para um teste piloto. Qual opção híbrida pode ser implantada mais rapidamente?
O **Cloud VPN** (HA VPN) pode ser implantado em minutos pela internet pública usando túneis IPsec. Reserve o **Cloud Interconnect** (Dedicated ou Partner) para circuitos privados de alta largura de banda, baixa latência e desempenho consistente, que levam mais tempo para provisionar.
:::

:::exam-lens O que o exame testa
- Selecione um balanceador de carga pelo protocolo, pelo escopo e pelas necessidades de IP do cliente.
- Descreva os blocos de construção de um balanceador HTTP(S) e as suas verificações de integridade.
- Escolha zonas do Cloud DNS públicas ou privadas.
- Escolha entre HA VPN, Dedicated Interconnect e Partner Interconnect.
- Saiba que o peering não é transitivo e que os intervalos não podem se sobrepor.
:::
