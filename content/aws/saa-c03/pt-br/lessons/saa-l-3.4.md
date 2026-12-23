---
id: saa-l-3.4
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-3.4]
lang: pt-br
title: "Projeto de arquitetura de rede: layout de VPC, endereçamento IP, roteamento, peering e Transit Gateway"
summary: "Planeje o espaço de endereços e acompanhe o tráfego nos dois sentidos por uma conexão de peering de VPC ou Transit Gateway."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/vpc/latest/userguide/vpc-cidr-blocks.html
    title: "VPC CIDR blocks"
    checked: 2026-12-23
    expect: ["cidr block", "overlap"]
  - url: https://docs.aws.amazon.com/vpc/latest/userguide/subnet-sizing.html
    title: "Subnet CIDR blocks"
    checked: 2026-12-23
    expect: ["first four ip addresses", "last ip address"]
  - url: https://docs.aws.amazon.com/vpc/latest/userguide/route-tables-priority.html
    title: "How VPC route priority works"
    checked: 2026-12-23
    expect: ["longest prefix match", "static routes"]
  - url: https://docs.aws.amazon.com/vpc/latest/peering/vpc-peering-basics.html
    title: "How VPC peering connections work"
    checked: 2026-12-23
    expect: ["transitive peering", "limitations"]
  - url: https://docs.aws.amazon.com/vpc/latest/tgw/tgw-transit-gateways.html
    title: "Transit gateways in AWS Transit Gateway"
    checked: 2026-12-23
    expect: ["route table", "route propagation"]
  - url: https://docs.aws.amazon.com/vpc/latest/tgw/tgw-vpc-attachments.html
    title: "Amazon VPC attachments in AWS Transit Gateway"
    checked: 2026-12-23
    expect: ["availability zone", "attachment"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/ec2/describe-route-tables.html
    title: "AWS CLI reference: ec2 describe-route-tables"
    checked: 2026-12-23
    expect: ["--filters", "destinationcidrblock"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Um serviço compartilhado funciona em uma VPC e falha em outra
Uma varejista adiciona VPCs para um novo aplicativo e para um ambiente de teste. Os dois precisam acessar um serviço interno de faturamento existente, mas os ambientes devem continuar isolados entre si. Quando o aplicativo de teste muda para uma nova sub-rede, o DNS ainda resolve o endpoint de faturamento, mas o cliente não conclui a solicitação. O chamado de mudança pede um desenho de conexão escalável e uma prova de que o tráfego de retorno chega ao aplicativo.
:::

## Reserve espaço de endereços antes de criar anexos

Escolha blocos CIDR sem sobreposição entre as VPCs conectadas e as redes locais que você pretende rotear. Use o Amazon VPC IP Address Manager ou um plano mantido de forma central para acompanhar a alocação e o crescimento. Uma sub-rede pertence a uma AZ. Separe cada camada entre AZs distintas quando ela precisar sobreviver à indisponibilidade de uma AZ. Reserve endereços para expansão, interfaces de load balancer, VPC endpoints e implantações que executam duas versões ao mesmo tempo. Registre as sub-redes privadas necessárias para cada camada e deixe explícita a tabela de rotas esperada.

Uma sub-rede pública tem uma rota para um internet gateway para o tráfego da internet. Uma instância também precisa de um endereço adequado e de controles de rede apropriados para se comunicar com um peer externo. Uma sub-rede privada pode alcançar destinos IPv4 externos permitidos por meio de um NAT gateway, se o desenho de rota e de saída exigir isso. Uma sub-rede de banco de dados pode usar uma tabela de rotas separada, restrita às redes necessárias. Na alocação IPv4 padrão da AWS, a AWS reserva os quatro primeiros endereços e o último endereço de cada sub-rede. Uma sub-rede IPv4 /26 contém 64 endereços, dos quais 59 podem ser atribuídos. A quantidade de endereços disponíveis para interfaces pode limitar uma implantação, mesmo quando há quota suficiente de instâncias.

Para a varejista, escolha `10.40.0.0/16` para a VPC do aplicativo e `10.60.0.0/16` para faturamento. Reserve um bloco distinto para teste. Divida as sub-redes do aplicativo para deixar espaço para camadas futuras. Documente quem controla cada intervalo de endereços e quais intervalos podem aparecer no hub de roteamento compartilhado. Um intervalo sobreposto talvez não causasse problema quando duas VPCs estavam isoladas. Depois de conectá-las, uma rota não consegue identificar de forma confiável qual delas é dona do intervalo de destino. Planeje a renumeração ou o acesso no nível do serviço antes de depender de CIDRs sobrepostos em um anexo ao hub.

O exercício adapta a regra de endereços reservados do [guia de dimensionamento de sub-redes da AWS](https://docs.aws.amazon.com/vpc/latest/userguide/subnet-sizing.html). A sub-rede privada e o plano de release são exemplos ilustrativos. Nenhum recurso da AWS será provisionado.

```oca-lab
{
  "id": "saa-l-3-4-vpc-addresses",
  "type": "subnet",
  "title": "Verifique a capacidade de endereços de uma sub-rede AWS",
  "prompt": "O release usa 10.40.10.0/26 como uma sub-rede IPv4 padrão da AWS. Calcule quantos endereços podem ser atribuídos e qual é o intervalo utilizável.",
  "trademark": "Amazon VPC e AWS são marcas comerciais da Amazon.com, Inc. ou de suas afiliadas. OpenCert Academy não é afiliada à AWS.",
  "cidr": "10.40.10.0/26",
  "questions": [
    {"field":"usable","label":"Endereços IPv4 atribuíveis","answer":"59","explain":"A /26 contém 64 endereços. A AWS reserva os quatro primeiros e o último, restando 59."},
    {"field":"first","label":"Primeiro endereço IPv4 atribuível","answer":"10.40.10.4","explain":"Os endereços terminados em .0, .1, .2 e .3 são reservados nesta sub-rede."},
    {"field":"last","label":"Último endereço IPv4 atribuível","answer":"10.40.10.62","explain":"A sub-rede termina em 10.40.10.63. A AWS reserva esse endereço final, então .62 é o último que pode ser atribuído."}
  ]
}
```

Se a sub-rede de uma AZ já tem 44 interfaces usando endereços, os 15 endereços disponíveis restantes precisam cobrir a nova frota e qualquer criação simultânea de interfaces. Uma mudança que adiciona 18 interfaces antes de remover as antigas precisa de três endereços a mais do que a sub-rede oferece. Ajuste o posicionamento ou faça uma implantação em etapas antes da janela de mudança. Use a disponibilidade real da sub-rede e a sequência de implantação no relatório de verificação.

## Escolha um modelo de conexão adequado à topologia

| Requisito | Desenho | O que verificar |
|---|---|---|
| Duas VPCs precisam de tráfego privado direto | VPC peering | Peering aceito e entradas recíprocas nas tabelas de rotas |
| Muitas VPCs precisam de um hub de roteamento regional | AWS Transit Gateway | Rotas das sub-redes para o hub e tabelas de rotas e anexos corretos no hub |
| Equipes de aplicativos precisam de um serviço compartilhado e manter redes separadas | Considere AWS PrivateLink | Endpoint e configuração do serviço sem rotear os CIDRs inteiros das VPCs de aplicativos |
| Uma VPC precisa alcançar dois peers | Dois peerings distintos ou um desenho de roteamento que permita trânsito | Quais caminhos existem de fato, sobretudo quando um peer seria intermediário |

O VPC peering é uma conexão um a um. Se a VPC de aplicativo fizer peering com a VPC de faturamento, e a VPC de faturamento fizer peering com a VPC de teste, isso não cria uma rota da VPC de aplicativo para a VPC de teste através da VPC de faturamento. Em um hub, um anexo é associado a uma tabela de rotas do Transit Gateway. A tabela associada determina o encaminhamento para o tráfego que chega por aquele anexo. A propagação controla em quais tabelas de rotas do Transit Gateway as rotas do anexo são anunciadas. Esses controles podem ser diferentes. Use tabelas separadas quando produção e teste compartilharem alguns serviços, mas não puderem ter rotas gerais entre si.

Para um anexo de VPC, selecione sub-redes de anexo nas AZs que precisam de conectividade com o Transit Gateway. Verifique as rotas da sub-rede de origem na VPC, a tabela de rotas do Transit Gateway associada ao anexo de origem e as rotas de retorno necessárias nas sub-redes da VPC de destino. Uma rota de destino correspondente na sub-rede de origem é apenas uma etapa. Se o tráfego de retorno usar outra tabela de rotas do Transit Gateway, ela precisa conter o destino inverso. Teste cada sub-rede esperada, pois uma rota na tabela principal da VPC pode não corresponder à tabela associada a uma sub-rede específica.

## Inspecione as rotas da sub-rede sem modificá-las

O [exemplo de tabela de rotas da AWS CLI](https://docs.aws.amazon.com/cli/latest/reference/ec2/describe-route-tables.html#examples) usa `describe-route-tables` para consultar metadados das rotas. Esta adaptação somente leitura seleciona uma tabela de rotas existente em um sandbox e projeta as rotas e associações de sub-rede. Substitua o ID ilustrativo da tabela de rotas e a Região.

```bash
aws ec2 describe-route-tables --region eu-west-1 \
  --route-table-ids rtb-0123456789abcdef0 \
  --query 'RouteTables[0].{VPC:VpcId,Subnets:Associations[].SubnetId,IPv4:Routes[?DestinationCidrBlock!=null].{Destination:DestinationCidrBlock,TransitGateway:TransitGatewayId,State:State}}' \
  --output json
```

Na simulação, suponha que a tabela da sub-rede de aplicativo tenha uma rota para `10.60.0.0/16` pelo Transit Gateway e outra rota para `0.0.0.0/0` para a saída geral. Um pacote para `10.60.20.15` corresponde ao prefixo específico /16. Em geral, a AWS seleciona a correspondência de prefixo mais longo. Uma rota ainda mais específica para `10.60.20.0/24` teria precedência e poderia redirecionar o tráfego do serviço. Revise o estado e o destino da entrada. Se uma sub-rede não tiver associação explícita, confira também a tabela principal de rotas da VPC. Uma tabela ligada a outra sub-rede pode parecer correta enquanto o endpoint de teste usa uma tabela diferente.

Se a sub-rede de origem puder rotear para faturamento, mas a sub-rede de faturamento não tiver uma rota de retorno para `10.40.0.0/16`, uma listagem de rotas em um único sentido pode parecer correta enquanto a conexão expira. Inspecione a tabela de rotas na VPC de faturamento e a tabela do Transit Gateway associada ao anexo dela. Desenhe o caminho nos dois sentidos e identifique a associação usada na entrada do hub. Só depois de confirmar o caminho real do cliente, verifique as regras de segurança. Mantenha uma lista separada para a disponibilidade do serviço se o nome resolver para vários endereços.

Inicie o teste de aceitação em um cliente de cada sub-rede de aplicativo prevista. Resolva o nome do serviço, compare o destino com a rota e confirme uma solicitação de faturamento esperada. Quando somente a sub-rede de teste falhar, compare a associação de rota real e a rota de retorno com as da sub-rede de aplicativo que funciona. Em seguida, confira os security groups e as network ACLs da sub-rede para o tráfego do aplicativo. Registre a sub-rede de origem, o endereço de destino, a interface ou o anexo e a resposta bem-sucedida do aplicativo. Antes de encerrar a mudança, verifique que somente os caminhos de comunicação aprovados estão disponíveis.

:::exam-lens Acompanhe como as rotas são selecionadas nos dois sentidos
Os planos de endereçamento determinam quais redes podem ser conectadas. O peering conecta um par de VPCs, enquanto o Transit Gateway pode oferecer um hub de roteamento com segmentação. Acompanhe a associação específica da sub-rede de origem em cada consulta de destino e depois de volta ao cliente. Verifique a capacidade da sub-rede separadamente da alcançabilidade da rota de rede.
:::
