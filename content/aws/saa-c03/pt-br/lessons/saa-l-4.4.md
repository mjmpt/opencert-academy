---
id: saa-l-4.4
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-4.4]
lang: pt-br
title: "Redes com custo otimizado: NAT gateways, VPC endpoints, transferência de dados e CloudFront"
summary: "Acompanhe caminhos de dados faturados, escolha desenhos de endpoint e saída e verifique a economia sem perder a disponibilidade necessária ao serviço."
origin: ai-draft
sources:
  - url: https://aws.amazon.com/vpc/pricing/
    title: "Amazon VPC pricing"
    checked: 2026-12-23
    expect: ["regional nat gateway pricing", "data processing"]
  - url: https://docs.aws.amazon.com/vpc/latest/userguide/nat-gateways-regional.html
    title: "Regional NAT gateways for automatic multi-AZ expansion"
    checked: 2026-12-23
    expect: ["regional nat gateway", "automatic mode"]
  - url: https://docs.aws.amazon.com/vpc/latest/privatelink/gateway-endpoints.html
    title: "Gateway endpoints"
    checked: 2026-12-23
    expect: ["no additional charge", "dynamodb"]
  - url: https://aws.amazon.com/privatelink/pricing/
    title: "AWS PrivateLink pricing"
    checked: 2026-12-23
    expect: ["interface endpoint pricing", "data processing"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/ec2/describe-vpc-endpoints.html
    title: "AWS CLI reference: describe-vpc-endpoints"
    checked: 2026-12-23
    expect: ["vpcendpointtype", "routetableids"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/ec2/describe-route-tables.html
    title: "AWS CLI reference: ec2 describe-route-tables"
    checked: 2026-12-23
    expect: ["destinationprefixlistid", "natgatewayid", "state"]
  - url: https://docs.aws.amazon.com/vpc/latest/privatelink/vpc-endpoints-s3.html
    title: "Gateway endpoints for Amazon S3"
    checked: 2026-12-23
    expect: ["route tables", "prefix list", "gateway endpoint"]
  - url: https://aws.amazon.com/cloudfront/pricing/
    title: "Amazon CloudFront pricing"
    checked: 2026-12-23
    expect: ["pay-as-you-go", "flat-rate"]
  - url: https://docs.aws.amazon.com/cost-management/latest/userguide/ce-what-is.html
    title: "Analyzing costs with AWS Cost Explorer"
    checked: 2026-12-23
    expect: ["cost explorer", "usage"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief A movimentação interna de dados aparece na fatura de rede
Uma editora executa workers de renderização em três AZs. Os workers leem a maioria dos arquivos de vídeo do S3 na mesma Região e enviam resultados a um serviço de terceiros. O relatório de rede mostra processamento NAT e transferência entre AZs. O chamado de mudança pede remover trânsito desnecessário, manter a saída funcionando durante a interrupção de uma AZ e verificar se as mudanças reduzem o uso realmente faturado.
:::

## Acompanhe os bytes antes de mudar a topologia

Identifique a origem do tráfego, o destino e o próximo salto. Os mesmos bytes podem gerar uma cobrança de processamento em um serviço de rede e uma cobrança de transferência ao cruzar uma fronteira. Por exemplo, um upload ao S3 de um worker privado que usa NAT gateway pode incorrer em processamento NAT, mesmo sem cobrança de transferência comum na mesma Região. Roteá-lo por uma AZ diferente até um NAT zonal pode adicionar outra cobrança. Marque os recursos e discrimine os dados do Cost Explorer por serviço, Região, tipo de uso e horário. Compare a visão da fatura com observações de tráfego e bytes dos jobs de cópia, pois um aumento no tamanho dos arquivos de entrada ou um replay em lote pode parecer uma regressão da topologia.

| Tráfego | Opção a avaliar | Custo ou disponibilidade |
|---|---|---|
| Worker EC2 para um endpoint S3 ou DynamoDB compatível na Região | VPC gateway endpoint | Roteia o tráfego elegível do serviço sem processamento NAT e sem cobrança adicional pelo gateway endpoint |
| Acesso privado a outro serviço AWS compatível | Interface VPC endpoint | Confira horas de endpoint por AZ, bytes processados e transferência de dados |
| Saída IPv4 para o serviço público de um parceiro | NAT gateway adequado ou saída autorizada existente | Verifique horas de NAT, processamento, transferência e redundância |
| Distribuição de recursos públicos reutilizáveis | CloudFront com uma cache policy adequada | Compare solicitações e uso de transferência, comportamento do cache e plano aplicável |
| Tráfego em lote entre ambiente local e AWS | Direct Connect, VPN ou outra opção de transferência adequada | Compare custos de conexão, volumes transferidos, capacidade redundante e prazo de entrega |

Uma rota para um S3 gateway endpoint se aplica às tabelas de rotas associadas a ele. A rota da AWS-managed prefix list pode tratar o tráfego do serviço compatível da Região. Solicitações a outros destinos podem continuar usando as rotas existentes. Confira a policy do endpoint e as permissões do bucket para a ação necessária ao worker de renderização. Um gateway endpoint serve a origem VPC compatível. Avalie outro tipo de endpoint se o requisito incluir acesso de uma rede local ou de outra conexão cujo caminho não seja suportado por gateway endpoints.

Interface endpoints podem evitar um caminho via NAT para tráfego de API compatível e atender a uma exigência de acesso privado, independentemente do custo. O [guia de preços do AWS PrivateLink](https://aws.amazon.com/privatelink/pricing/) descreve horas de endpoint por AZ e processamento de dados. A implantação de endpoints separados para muitos serviços em muitas VPCs pode custar mais do que o esperado. Compare a quantidade de endpoints e seus posicionamentos em AZs, os bytes processados e quaisquer cobranças extras de transferência com a linha de base. Inclua acessibilidade de dependências e o comportamento das policies; não escolha um endpoint apenas pela cobrança nominal de dados.

## Inspecione o endpoint realmente usado pelos workers de renderização

O [exemplo de endpoint da AWS CLI](https://docs.aws.amazon.com/cli/latest/reference/ec2/describe-vpc-endpoints.html#examples) apresenta `describe-vpc-endpoints` para visualizar endpoints em uma VPC. A [referência da CLI para tabelas de rotas](https://docs.aws.amazon.com/cli/latest/reference/ec2/describe-route-tables.html) documenta `describe-route-tables` e os campos de destino, alvo, estado e associação das rotas. O [guia de S3 gateway endpoints](https://docs.aws.amazon.com/vpc/latest/privatelink/vpc-endpoints-s3.html) explica que as tabelas de rotas do endpoint recebem uma rota de prefix list do serviço com o gateway endpoint como alvo. Este exercício de terminal somente leitura adapta esses comandos documentados ao endpoint de sandbox existente e a dois workers simulados. Os IDs, associações e saídas são exemplos de treinamento, não recursos ativos.

A primeira etapa confirma `VpcEndpointType`, estado e `RouteTableIds`. A segunda inspeciona as tabelas de rotas realmente associadas a cada subnet de worker. A projeção mantém `DestinationPrefixListId` e `DestinationCidrBlock`, além de `GatewayId`, `NatGatewayId` e `State`. Essa diferença mostra a rota do serviço S3 e a rota padrão de saída na mesma tabela.

```oca-lab
{
  "id": "saa-l-4-4-s3-route-path-audit",
  "type": "terminal",
  "title": "Rastreie o caminho do worker até o S3",
  "prompt": "Inspecione o S3 gateway endpoint e as rotas reais das duas sub-redes de renderização. Identifique por que um worker ainda envia dados pelo NAT. Todos os comandos são somente leitura; os recursos e resultados são simulados.",
  "promptText": "aws-readonly$",
  "hostTitle": "AWS CLI v2 | VPC route audit",
  "envBadge": "Simulação somente leitura | eu-west-1",
  "welcome": "Simulação AWS CLI. IDs e respostas são fixtures de treinamento, não recursos ativos. Os comandos listados são somente leitura.",
  "helpText": "Use Hint para ver o comando exato da etapa atual. O laboratório só simula describe-vpc-endpoints e describe-route-tables.",
  "trademark": "Amazon VPC, Amazon S3 e AWS são marcas comerciais da Amazon.com, Inc. ou de suas afiliadas. OpenCert Academy não é afiliada à AWS.",
  "commands": {
    "aws ec2 describe-vpc-endpoints --region eu-west-1 --vpc-endpoint-ids vpce-0123456789abcdef0 --query 'VpcEndpoints[0].{Endpoint:VpcEndpointId,Service:ServiceName,Type:VpcEndpointType,State:State,RouteTables:RouteTableIds}' --output json": "{\n  \"Endpoint\": \"vpce-0123456789abcdef0\",\n  \"Service\": \"com.amazonaws.eu-west-1.s3\",\n  \"Type\": \"Gateway\",\n  \"State\": \"available\",\n  \"RouteTables\": [\n    \"rtb-0123456789abcdef0\",\n    \"rtb-0fedcba9876543210\"\n  ]\n}",
    "aws ec2 describe-route-tables --region eu-west-1 --route-table-ids rtb-0123456789abcdef0 rtb-0abc1234def567890 --query 'RouteTables[].{RouteTable:RouteTableId,VPC:VpcId,Associations:Associations[].{Subnet:SubnetId,Main:Main},Routes:Routes[].{CIDR:DestinationCidrBlock,PrefixList:DestinationPrefixListId,Gateway:GatewayId,NAT:NatGatewayId,State:State}}' --output json": "[\n  {\n    \"RouteTable\": \"rtb-0123456789abcdef0\",\n    \"VPC\": \"vpc-0123456789abcdef0\",\n    \"Associations\": [\n      {\n        \"Subnet\": \"subnet-0aaa1111bbb222ccc\",\n        \"Main\": false\n      }\n    ],\n    \"Routes\": [\n      {\n        \"CIDR\": \"10.80.0.0/16\",\n        \"PrefixList\": null,\n        \"Gateway\": \"local\",\n        \"NAT\": null,\n        \"State\": \"active\"\n      },\n      {\n        \"CIDR\": null,\n        \"PrefixList\": \"pl-63a5400a\",\n        \"Gateway\": \"vpce-0123456789abcdef0\",\n        \"NAT\": null,\n        \"State\": \"active\"\n      },\n      {\n        \"CIDR\": \"0.0.0.0/0\",\n        \"PrefixList\": null,\n        \"Gateway\": null,\n        \"NAT\": \"nat-0123456789abcdef0\",\n        \"State\": \"active\"\n      }\n    ]\n  },\n  {\n    \"RouteTable\": \"rtb-0abc1234def567890\",\n    \"VPC\": \"vpc-0123456789abcdef0\",\n    \"Associations\": [\n      {\n        \"Subnet\": \"subnet-0bbb2222ccc333ddd\",\n        \"Main\": false\n      }\n    ],\n    \"Routes\": [\n      {\n        \"CIDR\": \"10.80.0.0/16\",\n        \"PrefixList\": null,\n        \"Gateway\": \"local\",\n        \"NAT\": null,\n        \"State\": \"active\"\n      },\n      {\n        \"CIDR\": \"0.0.0.0/0\",\n        \"PrefixList\": null,\n        \"Gateway\": null,\n        \"NAT\": \"nat-0123456789abcdef0\",\n        \"State\": \"active\"\n      }\n    ]\n  }\n]",
    "aws ec2 describe-route-tables --region eu-west-1 --route-table-ids rtb-0123456789abcdef0 --query 'RouteTables[].{RouteTable:RouteTableId,VPC:VpcId,Associations:Associations[].{Subnet:SubnetId,Main:Main},Routes:Routes[].{CIDR:DestinationCidrBlock,PrefixList:DestinationPrefixListId,Gateway:GatewayId,NAT:NatGatewayId,State:State}}' --output json": "[\n  {\n    \"RouteTable\": \"rtb-0123456789abcdef0\",\n    \"VPC\": \"vpc-0123456789abcdef0\",\n    \"Associations\": [\n      {\n        \"Subnet\": \"subnet-0aaa1111bbb222ccc\",\n        \"Main\": false\n      }\n    ],\n    \"Routes\": [\n      {\n        \"CIDR\": \"10.80.0.0/16\",\n        \"PrefixList\": null,\n        \"Gateway\": \"local\",\n        \"NAT\": null,\n        \"State\": \"active\"\n      },\n      {\n        \"CIDR\": null,\n        \"PrefixList\": \"pl-63a5400a\",\n        \"Gateway\": \"vpce-0123456789abcdef0\",\n        \"NAT\": null,\n        \"State\": \"active\"\n      },\n      {\n        \"CIDR\": \"0.0.0.0/0\",\n        \"PrefixList\": null,\n        \"Gateway\": null,\n        \"NAT\": \"nat-0123456789abcdef0\",\n        \"State\": \"active\"\n      }\n    ]\n  }\n]"
  },
  "tasks": [
    {
      "id": "inspect-s3-gateway-endpoint",
      "prompt": "Etapa 1: confirme o tipo e o estado do endpoint S3 e anote os RouteTables associados. Isso já prova que as duas sub-redes usam o endpoint?",
      "hint": "aws ec2 describe-vpc-endpoints --region eu-west-1 --vpc-endpoint-ids vpce-0123456789abcdef0 --query 'VpcEndpoints[0].{Endpoint:VpcEndpointId,Service:ServiceName,Type:VpcEndpointType,State:State,RouteTables:RouteTableIds}' --output json",
      "accept": [
        "^aws ec2 describe-vpc-endpoints --region eu-west-1 --vpc-endpoint-ids vpce-0123456789abcdef0 --query 'VpcEndpoints\\[0\\]\\.\\{Endpoint:VpcEndpointId,Service:ServiceName,Type:VpcEndpointType,State:State,RouteTables:RouteTableIds\\}' --output json$"
      ],
      "success": "O endpoint está disponível e é do tipo Gateway. RouteTables lista as tabelas associadas ao endpoint; ainda é preciso identificar a tabela realmente associada a cada subnet de worker.",
      "diagnostics": [
        {
          "match": "^aws ec2 describe-route-tables",
          "why": "Esta etapa confirma primeiro o tipo e as RouteTables associados ao endpoint. Use describe-vpc-endpoints antes de inspecionar cada subnet."
        }
      ]
    },
    {
      "id": "trace-worker-route-tables",
      "prompt": "Etapa 2: compare as route tables associadas aos workers render-a e render-b. Encontre a rota ativa de prefix list S3 e explique por que render-b ainda sai pelo NAT.",
      "hint": "aws ec2 describe-route-tables --region eu-west-1 --route-table-ids rtb-0123456789abcdef0 rtb-0abc1234def567890 --query 'RouteTables[].{RouteTable:RouteTableId,VPC:VpcId,Associations:Associations[].{Subnet:SubnetId,Main:Main},Routes:Routes[].{CIDR:DestinationCidrBlock,PrefixList:DestinationPrefixListId,Gateway:GatewayId,NAT:NatGatewayId,State:State}}' --output json",
      "accept": [
        "^aws ec2 describe-route-tables --region eu-west-1 --route-table-ids rtb-0123456789abcdef0 rtb-0abc1234def567890 --query 'RouteTables\\[\\]\\.\\{RouteTable:RouteTableId,VPC:VpcId,Associations:Associations\\[\\]\\.\\{Subnet:SubnetId,Main:Main\\},Routes:Routes\\[\\]\\.\\{CIDR:DestinationCidrBlock,PrefixList:DestinationPrefixListId,Gateway:GatewayId,NAT:NatGatewayId,State:State\\}\\}' --output json$"
      ],
      "success": "render-a tem a rota ativa de prefix list S3 com GatewayId vpce-0123456789abcdef0. render-b está associado a outra route table: ela não tem essa rota e seu destino 0.0.0.0/0 usa o NAT gateway. Próximo passo candidato: associar a route table de render-b ao endpoint sob mudança aprovada e repetir estas leituras. Não altere recursos neste laboratório.",
      "diagnostics": [
        {
          "match": "^aws ec2 describe-route-tables --region eu-west-1 --route-table-ids rtb-0123456789abcdef0 --query 'RouteTables\\[\\]\\.\\{RouteTable:RouteTableId,VPC:VpcId,Associations:Associations\\[\\]\\.\\{Subnet:SubnetId,Main:Main\\},Routes:Routes\\[\\]\\.\\{CIDR:DestinationCidrBlock,PrefixList:DestinationPrefixListId,Gateway:GatewayId,NAT:NatGatewayId,State:State\\}\\}' --output json$",
          "why": "A saída é válida, mas cobre somente a route table de render-a. Ela não mostra a subnet de render-b. Inclua os dois IDs de route table e compare Associations.Subnet com os destinos das Routes."
        },
        {
          "match": "^aws ec2 describe-vpc-endpoints",
          "why": "O endpoint informa quais route tables estão associadas a ele, não qual route table cada worker usa. Agora inspecione as duas route tables das subnets."
        }
      ]
    }
  ]
}
```

No resultado simulado, `render-a` está associado a uma tabela que contém a rota ativa de prefix list S3 para `vpce-0123456789abcdef0`. `render-b` usa outra tabela de rotas explícita. Sua única rota não local é `0.0.0.0/0` para um NAT gateway; por isso, as solicitações ao endpoint público S3 seguem essa rota padrão. O estado `available` do endpoint não instala a rota em todas as tabelas da VPC. A lista `RouteTables` do comando do endpoint precisa incluir a tabela de rotas usada por um worker para que esse worker use o gateway endpoint.

O fixture mostra associações explícitas de sub-rede. Se uma subnet não tiver uma associação explícita, ela usa implicitamente a route table principal da VPC; `describe-route-tables` não retorna o ID dessa subnet para uma associação implícita. Confira a associação `Main` e inspecione a tabela principal antes de concluir que falta uma rota. Em uma mudança real, a correção candidata é associar a route table do worker ao S3 gateway endpoint e, em seguida, verificar a rota de prefix list inserida e testar uma leitura aprovada de objeto. Este laboratório não altera recursos. A rota do endpoint tem precedência para tráfego S3 correspondente na mesma Região; sem ela, a rota padrão ativa envia esse tráfego ao NAT. Registre separadamente o uso NAT residual de destinos que ainda exigem saída pública.

## Mantenha o requisito de recuperação por AZ no modelo de custo

Um NAT gateway zonal pode ficar em cada AZ, com rotas das sub-redes privadas apontando para o gateway local. Isso evita depender de outra AZ para a saída e pode evitar tráfego entre AZs até o NAT. Um Regional NAT gateway pode ter um único ID de gateway e se expandir até as AZs de carga de trabalho no modo automático. A AWS cobra a tarifa horária em cada AZ onde o Regional NAT gateway está configurado, além do processamento de dados e das taxas de transferência aplicáveis. Um único ID não significa uma única cobrança horária nas três AZs compatíveis.

Suponha que o estúdio estime que um S3 gateway endpoint possa redirecionar 8.000 GB do processamento NAT atual por mês. Modele separadamente o processamento NAT evitado para esses bytes e o caminho de internet ou entre AZs restante. Se o serviço do parceiro ainda exigir NAT, as horas do NAT gateway continuam fazendo parte do desenho. Compare com um modelo que mantém cada AZ utilizável de forma independente e teste então um worker em cada AZ pelos caminhos S3 e do parceiro. Uma estimativa de economia baseada em reduzir toda a saída a um único gateway pode prejudicar o objetivo de recuperação.

Uma distribuição do CloudFront pode reduzir a quantidade de solicitações públicas de preview de vídeo que chegam à origem. Analise o volume de solicitações, bytes servidos, cache hits, carga da origem e plano de preços do CloudFront escolhido. Atribua responsáveis explícitos pela transferência entre Regiões e pelo tráfego privado que cruza AZs. Antes de consolidar cada transferência, determine se ela atende a um requisito de resiliência, latência ou movimentação de dados. Meça a topologia mais recente em relação ao prazo de entrega original e ao novo relatório de custos.

:::exam-lens Identifique o salto faturado e o limite de falha necessário
Use gateway endpoints para tráfego S3 e DynamoDB elegível originado na VPC. Compare cobranças de interface endpoints com os requisitos de NAT e conectividade privada. Um Regional NAT gateway simplifica a configuração de roteamento e conta horas por AZ compatível. Verifique todo o caminho do tráfego e a disponibilidade antes de afirmar a economia total.
:::

## Revise a fatura depois da mudança de rota

Antes da implantação, escolha duas horas comparáveis do processo de renderização. Registre jobs concluídos, bytes lidos do S3, bytes NAT e bytes enviados a APIs externas. Mude a rota de uma sub-rede de workers e repita a mesma carga. Valide que a role ainda consegue ler os recursos aprovados e gravar as saídas esperadas. Mais jobs concluídos podem aumentar o total de cobranças de transferência mesmo quando o custo da rota por job melhora.

Confira o acesso ao endpoint privado a partir de uma segunda AZ. Durante um ensaio de falha, execute as mesmas verificações de leitura e gravação com um worker na sub-rede alternativa. Se alguma falhar, examine a associação da tabela de rotas e a policy do endpoint antes de mover as cargas restantes. Depois da mudança, revise cobranças por hora e tráfego e calcule o valor mensal esperado com a demanda observada. Se a fatura ainda mostrar processamento NAT, identifique fluxos a APIs externas ou repositórios de pacotes que ainda seguem a rota padrão e contabilize-os separadamente.
