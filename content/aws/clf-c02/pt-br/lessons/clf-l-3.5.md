---
id: clf-l-3.5
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-3.5]
lang: pt-br
title: "Redes na AWS: VPC, sub-redes, Security Groups, NACLs, DNS e conectividade"
summary: "Como o tráfego percorre uma VPC, como Security Groups e Network ACLs filtram pacotes e como DNS, endpoints e serviços de borda se conectam."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/vpc/latest/userguide/what-is-amazon-vpc.html
    title: "What is Amazon VPC? (AWS documentation)"
    checked: 2026-11-24
    expect: ["subnet", "internet gateway"]
  - url: https://docs.aws.amazon.com/vpc/latest/userguide/vpc-security-groups.html
    title: "Control traffic to your AWS resources using security groups (AWS documentation)"
    checked: 2026-11-24
    expect: ["stateful"]
  - url: https://docs.aws.amazon.com/vpc/latest/userguide/vpc-network-acls.html
    title: "Control subnet traffic with network access control lists (AWS documentation)"
    checked: 2026-11-24
    expect: ["stateless"]
  - url: https://docs.aws.amazon.com/Route53/latest/DeveloperGuide/Welcome.html
    title: "What is Amazon Route 53? (AWS documentation)"
    checked: 2026-11-24
    expect: ["DNS", "health checking"]
  - url: https://docs.aws.amazon.com/global-accelerator/latest/dg/what-is-global-accelerator.html
    title: "What is AWS Global Accelerator? (AWS documentation)"
    checked: 2026-11-24
    expect: ["static IP addresses"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/ec2/describe-vpcs.html
    title: "describe-vpcs (AWS CLI Command Reference)"
    checked: 2026-12-24
    expect: ["Describes your VPCs", "VpcId"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Arquitetura VPC de um portal SaaS
Uma empresa SaaS está migrando o portal de clientes para a AWS. Os servidores web devem ser acessíveis pela internet por meio de um balanceador de carga. O banco de dados nunca pode ser acessível pela internet. Os servidores de banco ainda precisam baixar patches do sistema operacional. A equipe de segurança também quer bloquear uma faixa de IPs hostis de toda a sub-rede web depois de um ataque no mês passado, e a equipe de produto quer que os clientes acessem o portal em `portal.example.com`, com failover automático se o site principal cair. O engenheiro de rede desenha o projeto antes de começar o chamado de construção.
:::

## O que você precisa saber

### Amazon VPC

Uma **virtual private cloud (VPC)** é uma rede virtual isolada logicamente em uma Região, com uma faixa de endereços IP que você escolhe, como `10.0.0.0/16`. Dentro dela você cria **sub-redes**, cada uma com parte da faixa. **Cada sub-rede fica em exatamente uma Zona de Disponibilidade**, então um projeto de alta disponibilidade usa sub-redes em pelo menos duas AZs.

| Componente | Função |
|---|---|
| **Sub-rede** | Uma faixa de endereços IP em uma AZ, onde você coloca recursos |
| **Tabela de rotas** | Regras que decidem para onde vai o tráfego de uma sub-rede |
| **Internet gateway** | Conecta a VPC à internet nos dois sentidos |
| **NAT gateway** | Permite que instâncias em sub-redes privadas iniciem conexões de saída para a internet, bloqueando conexões iniciadas de fora |
| **VPC endpoint** | Conexão privada da VPC a serviços da AWS, como o S3, sem passar pela internet |

### Sub-redes públicas e privadas

- Uma **sub-rede pública** tem uma rota para um internet gateway. Balanceadores de carga e bastion hosts ficam aqui.
- Uma **sub-rede privada** não tem rota para um internet gateway. Servidores de aplicação e bancos de dados ficam aqui. Se precisarem de acesso de saída, por exemplo para baixar patches, a tabela de rotas envia o tráfego da internet para um NAT gateway em uma sub-rede pública.

### Security groups e network ACLs

| | Security group | Network ACL |
|---|---|---|
| Aplica-se a | Instância ou interface de rede | Sub-rede |
| Estado | **Com estado**: o tráfego de retorno é permitido automaticamente | **Sem estado**: o tráfego de retorno precisa de sua própria regra |
| Regras | Apenas regras de permissão | Regras de permissão e de negação |
| Avaliação | Todas as regras avaliadas em conjunto | Regras avaliadas em ordem numérica, vence a primeira correspondência |
| Padrão | Grupo novo: nenhuma entrada permitida, toda saída permitida | A ACL padrão permite todo o tráfego de entrada e saída |
| Uso típico | "O banco aceita a 5432 apenas do security group web" | "Negar 203.0.113.0/24 para a sub-rede inteira" |

Os security groups são o controle principal. As network ACLs acrescentam uma camada para a sub-rede inteira, por exemplo para negar uma faixa de endereços, algo que os security groups não conseguem fazer porque não têm regras de negação.

### Conectando redes

- O **VPC peering** conecta duas VPCs de forma privada. O peering não é transitivo: se A faz peering com B e B com C, A não alcança C passando por B.
- O **AWS Transit Gateway** funciona como um hub que conecta muitas VPCs e redes locais.
- A **AWS Site-to-Site VPN** e o **AWS Direct Connect** conectam um datacenter ou escritório à AWS, tratados na aula de implantação.
- O **AWS PrivateLink** expõe um serviço de forma privada para outras VPCs.

### DNS e rede de borda

- O **Amazon Route 53** é um serviço de DNS altamente disponível. Ele registra nomes de domínio, responde consultas DNS e executa **verificações de integridade**. As políticas de roteamento incluem simples, ponderada, por latência, failover e por geolocalização.
- O **Amazon CloudFront** é a rede de distribuição de conteúdo que armazena conteúdo em cache nos locais de borda.
- O **AWS Global Accelerator** oferece à sua aplicação dois **endereços IP estáticos** e envia o tráfego dos usuários pela rede global da AWS até o endpoint saudável mais próximo. Ele ajuda aplicações que não são HTTP e usuários que precisam de endereços IP fixos.

| Serviço | Funciona em | Melhor para |
|---|---|---|
| Route 53 | DNS | Nomes, failover baseado em saúde, roteamento por latência |
| CloudFront | Cache HTTP na borda | Conteúdo web estático e dinâmico perto dos usuários |
| Global Accelerator | Camada de rede, IPs anycast estáticos | Failover rápido entre Regiões, aplicações TCP ou UDP |

## Como funciona na prática

O engenheiro de rede documenta o layout.

```oca-walkthrough
{
  "id": "clf-l-3-5-vpc-traffic-flow",
  "mode": "flow",
  "platform": "Amazon VPC Multi-Tier Networking",
  "title": "Como Route 53, IGW, Network ACLs, Security Groups e NAT Gateway protegem uma aplicação de três camadas",
  "caption": "Route 53 responde ao DNS com o alias configurado para o load balancer. Os clientes então chegam ao ALB público pela Internet Gateway (IGW); NACLs sem estado podem negar IPs hostis na borda da sub-rede pública, e Security Groups com estado encadeiam ALB -> aplicação -> banco de dados. O NAT Gateway permite que instâncias privadas iniciem conexões de saída, por exemplo para buscar patches do sistema operacional.",
  "trademark": "Diagrama arquitetural original do OpenCert Academy baseado na documentação da AWS. Amazon Web Services e AWS são marcas comerciais da Amazon.com, Inc. ou de suas afiliadas. OpenCert Academy não é afiliada nem endossada pela Amazon Web Services.",
  "nodes": [
    { "id": "r53", "role": "DNS global", "label": "Route 53 + IGW" },
    { "id": "pub", "role": "Sub-rede pública", "label": "NACL + ALB + NAT GW" },
    { "id": "app", "role": "Sub-rede privada", "label": "Camada de app (SG permite ALB)" },
    { "id": "db", "role": "Sub-rede isolada", "label": "Camada de banco (somente porta 5432)" }
  ],
  "edges": [
    { "from": "r53", "to": "pub", "label": "HTTPS 443" },
    { "from": "pub", "to": "app", "label": "SG-to-SG 8080" },
    { "from": "app", "to": "db", "label": "SG-to-SG 5432" }
  ],
  "steps": [
    {
      "label": "1. Resolva portal.example.com com failover verificado (Route 53 + IGW)",
      "note": "Amazon Route 53 responde às consultas DNS com o alias do load balancer configurado. Com base no health check, o DNS pode escolher um registro secundário configurado; isso não significa que uma Região não saudável sempre fará failover automaticamente. Os clientes chegam ao ALB público pela Internet Gateway (IGW).",
      "activeNodes": ["r53"],
      "states": { "r53": "Health check = saudável" },
      "badge": "Sub-redes públicas têm rota 0.0.0.0/0 -> IGW"
    },
    {
      "label": "2. Negue explicitamente um CIDR hostil na borda da sub-rede (Network ACL)",
      "note": "Como Security Groups aceitam apenas regras Allow, adicione a regra 90 (Deny 203.0.113.0/24) da Network ACL, sem estado, antes da regra 100 (Allow all) nas sub-redes públicas que hospedam o ALB e o NAT Gateway. A avaliação usa a ordem numérica das regras; confirme também o tráfego de retorno exigido pela NACL.",
      "activeNodes": ["r53", "pub"],
      "activeEdge": "r53->pub",
      "states": { "pub": "Regra 90 bloqueia invasor" },
      "badge": "NACLs não têm estado, atuam na sub-rede, usam regras numeradas e permitem Deny explícito"
    },
    {
      "label": "3. Encadeie Security Groups com estado e use NAT Gateway para conexões de saída",
      "note": "A sub-rede privada da aplicação NÃO tem rota para o IGW; sua rota 0.0.0.0/0 aponta para o NAT Gateway, que permite às instâncias privadas iniciar conexões de saída, como buscar patches do sistema operacional. O NAT Gateway não restringe a saída apenas a patches. sg-web permite entrada na porta 8080 estritamente a partir de sg-alb.",
      "activeNodes": ["pub", "app"],
      "activeEdge": "pub->app",
      "states": { "app": "Somente saída via NAT GW" },
      "badge": "Security Groups têm estado (tráfego de retorno permitido automaticamente)"
    },
    {
      "label": "4. Isole o banco de dados em sub-redes privadas isoladas",
      "note": "As sub-redes do banco não têm rota para a internet; sg-db aceita a porta 5432 estritamente de sg-web. Use VPC Endpoints quando sub-redes privadas precisarem acessar S3 ou DynamoDB sem passar pela internet.",
      "activeNodes": ["app", "db"],
      "activeEdge": "app->db",
      "states": { "db": "Sem rota para a internet" },
      "badge": "Defesa em profundidade: rotas privadas + Security Groups encadeados"
    }
  ]
}
```

### Por que o banco está seguro

As sub-redes do banco não têm rota para a internet, então nada na internet consegue alcançá-las. Mesmo dentro da VPC, o security group do banco aceita a porta 5432 apenas de instâncias do security group web. Duas camadas independentes protegem o banco. Os servidores web nas sub-redes de aplicação baixam patches pelo NAT gateway, mas ninguém de fora consegue iniciar uma conexão com eles.

### Bloqueando a faixa hostil

Os security groups não conseguem negar, então o engenheiro acrescenta a regra 90 na network ACL das sub-redes públicas. Como as regras das ACLs são avaliadas em ordem, a negação na 90 se aplica antes da permissão na 100.

### DNS com failover

No Route 53, o engenheiro cria um registro de failover para `portal.example.com`. O primário aponta para o balanceador de carga em eu-west-1, com uma verificação de integridade; o secundário aponta para uma página estática de manutenção em outra Região. Se a verificação de integridade falhar, o Route 53 responde com o secundário.

```bash
aws ec2 describe-vpcs \
  --vpc-ids vpc-0123456789abcdef0 \
  --query 'Vpcs[0].{Id:VpcId,Cidr:CidrBlock,State:State}' \
  --region eu-west-1 \
  --output json
```

O engenheiro executa este comando depois da construção para confirmar que apenas as sub-redes públicas roteiam para o internet gateway.

:::predict Preveja antes de conferir: um chamado pede bloquear explicitamente um endereço IP de origem na borda da sub-rede. Qual controle pode expressar esse deny?
Use uma **Network ACL**, que pode ter regras explícitas de allow e deny aplicadas à sub-rede. Um Security Group permite tráfego e não tem regra deny explícita.
:::

:::warning Armadilhas comuns

- **Colocar um banco de dados em uma sub-rede pública "por conveniência".** Use sub-redes privadas e referências a security groups.
- **Esperar que um security group negue uma faixa de IPs.** Security groups apenas permitem; use uma network ACL para negar.
- **Esquecer o tráfego de retorno em uma network ACL.** As ACLs são sem estado; permita a faixa de portas efêmeras para as respostas.
- **Achar que um NAT gateway deixa a internet alcançar instâncias privadas.** Ele permite apenas conexões de saída.
- **Presumir que o peering de VPC é transitivo.** Use o Transit Gateway para conexões em formato de hub entre muitas VPCs.
:::

:::exam-lens Pontos de verificação do CLF-C02

- Descreva uma VPC, sub-redes, tabelas de rotas, internet gateways e NAT gateways.
- Diferencie security groups (com estado, nível de instância, apenas permissão) de network ACLs (sem estado, nível de sub-rede, permissão e negação).
- Coloque os recursos corretamente em sub-redes públicas ou privadas.
- Conheça o Route 53 para DNS, registro de domínios e roteamento baseado em saúde.
- Escolha o CloudFront ou o Global Accelerator para entrega na borda e roteamento global rápido.
:::

```json
{
  "Id": "vpc-0123456789abcdef0",
  "Cidr": "10.30.0.0/16",
  "State": "available"
}
```


## Resumo

- Uma VPC é a sua rede isolada em uma Região; cada sub-rede fica em uma Zona de Disponibilidade.
- Sub-redes públicas roteiam para um internet gateway; sub-redes privadas usam um NAT gateway apenas para acesso de saída.
- Security groups são firewalls com estado, apenas de permissão, em instâncias; network ACLs são regras de sub-rede sem estado, com negação.
- O peering de VPC liga duas VPCs; o Transit Gateway liga muitas redes por meio de um hub.
- O Route 53 cuida do DNS e do failover; o CloudFront armazena em cache na borda; o Global Accelerator oferece IPs estáticos pela rede da AWS.
