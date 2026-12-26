---
id: sap-l-3.2b
exam: sap-c03
exam_version: exam guide for SAP-C03 (no version number or date shown on the guide pages read)
objective_ids:
- sap-3.2
lang: pt-br
title: 'Padrões de arquitetura de custo de rede: saída centralizada, inspeção e posicionamento de endpoints'
summary: A centralização geral cobra de todo fluxo uma inspeção de que poucos precisam. Endpoints de gateway são o caminho correto e barato para
  S3 e DynamoDB. Endpoints de interface custam por hora, por zona, mais processamento. A classificação de fluxos é a habilidade central da arquitetura
  de custo de rede. A atribuição de custos prova se as regras de projeto sobreviveram ao uso.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/vpc/latest/tgw/how-transit-gateways-work.html
  title: How AWS Transit Gateway works (Amazon VPC)
  checked: 2026-12-10
  expect:
  - transit gateway
- url: https://docs.aws.amazon.com/vpc/latest/userguide/vpc-nat-gateway.html
  title: NAT gateways (Amazon VPC)
  checked: 2026-12-10
  expect:
  - nat gateway
- url: https://docs.aws.amazon.com/vpc/latest/userguide/vpc-endpoints.html
  title: VPC endpoints and PrivateLink concepts (Amazon VPC)
  checked: 2026-12-10
  expect:
  - vpc endpoints
  - privatelink
- url: https://docs.aws.amazon.com/vpc/latest/privatelink/concepts.html
  title: AWS PrivateLink concepts (Amazon VPC)
  checked: 2026-12-10
  expect:
  - privatelink
- url: https://docs.aws.amazon.com/waf/latest/developerguide/waf-chapter.html
  title: AWS WAF (AWS)
  checked: 2026-12-10
  expect:
  - aws waf
  - firewall manager
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Cenário
Um grupo regulado força toda saída de VPC por um firewall em uma conta central. Latência e custo de processamento NAT sobem, equipes de desenvolvimento reclamam que downloads aprovados de pacotes atravessam três zonas, e uma revisão posterior descobre que o tráfego do S3 também fazia o caminho em U pela via de inspeção. Você precisa de um projeto de custo de rede que mantenha a inspeção obrigatória onde a política exige, e pare de pagar pedágios de trânsito sobre tráfego que deveria permanecer local ou nos caminhos de serviços da AWS.
:::

## O que você precisa saber

### Concessões da saída centralizada

A inspeção centralizada, com um hub de transit gateway e firewall ou NAT em uma VPC de serviços compartilhados, dá um único ponto de política, logging consistente e auditoria mais simples. Os custos são o processamento de dados do transit gateway, cobranças horárias e de processamento do NAT concentradas em zonas que atendem muitos spokes, a transferência entre zonas quando o tráfego dos spokes faz o caminho em U até uma zona distante de inspeção, e a latência proveniente de saltos adicionais e do processamento de appliance. O modo appliance em anexações ao transit gateway mantém o tráfego de retorno pelo mesmo appliance com estado, o que a correção exige e a latência paga. Esses custos escalam com o volume, então um projeto central barato para o tráfego do plano de controle pode se tornar a maior linha de rede para o tráfego do plano de dados.

A pergunta de projeto é quais fluxos realmente exigem inspeção central. A saída para a internet a partir de cargas de produção, caminhos administrativos e downloads não confiáveis geralmente exigem. O tráfego para serviços da AWS por endpoints não precisa de inspeção de internet. O tráfego entre camadas dentro da VPC não precisa sair para um firewall. A replicação entre destinos conhecidos da AWS pela backbone segue a própria política. Segmentar os fluxos por destino antes de roteá-los é a habilidade de arquitetura de custo, e converte um caminho central geral num caminho de inspeção direcionado, com caminhos locais preservados para todo o resto.

A arquitetura de inspeção também interage com domínios de falha de maneiras que revisões de custo perdem. Um cluster central de firewall dimensionado para a saída normal pode se tornar o gargalo durante uma evacuação de zona, quando zonas sobreviventes fazem o caminho em U de tráfego adicional por ele, convertendo um evento de zona em um evento de capacidade de inspeção. Dimensionar os caminhos de inspeção para a carga dos sobreviventes pertence à mesma análise de margem que a capacidade de computação. Erros de projeto de tabela de rotas são o risco mais silencioso, em que uma rota mais específica envia o tráfego de endpoint pelo hub apesar do caminho de endpoint pretendido, e a fatura revela o erro semanas depois. A verificação contínua pelos logs de fluxo marcados pelo resultado da rota, mais alarmes de custo por VPC sobre o processamento do transit e do NAT, captura regressões de caminho enquanto ainda são defeitos de configuração, e não achados de auditoria. O DNS adiciona uma terceira camada, porque regras de resolvedor que enviam nomes de serviços da AWS pelo DNS no local podem tanto vazar consultas quanto contornar caminhos de endpoint. O projeto maduro de custo de rede verifica, portanto, os caminhos empiricamente, alarme sobre medidores de caminho por VPC, e revisa a capacidade de inspeção sob cenários de sobrevivência, tratando o plano de dados como um sistema governado em vez de um diagrama estático.

### Posicionamento de endpoints como projeto de custo e de política

Endpoints de VPC de interface cobram por hora, por endpoint, por zona, mais processamento de dados por GB, então colocá-los em toda zona de toda VPC por padrão adiciona um pedágio fixo em todo o ambiente. Endpoints de gateway para S3 e DynamoDB evitam esse padrão com entradas de tabela de rotas e são o padrão correto para esses dois serviços. Serviços de endpoint PrivateLink para aplicativos internos seguem a economia provedor-consumidor, em que o provedor financia as interfaces de rede de endpoint. Políticas de endpoint podem restringir quais principais e recursos um determinado endpoint pode alcançar, o que é um benefício de política que às vezes justifica o custo do endpoint de interface para serviços sensíveis, como KMS, STS e caminhos de controle do S3.

O posicionamento segue a localidade do tráfego. Um endpoint de interface em uma única zona atende privadamente as instâncias dessa zona, enquanto clientes em outras zonas o alcançam entre zonas ou pelos próprios endpoints, dependendo do projeto de DNS e de roteamento. Duplicar endpoints por zona compra localidade e tolerância à falha de zona a um custo horário. Centralizar endpoints em uma VPC de serviços compartilhados alcançada por um transit gateway reduz a contagem de endpoints e concentra cobranças de processamento, com implicações de latência e de roteamento transitivo. O exame espera que candidatos comparem os pedágios de endpoint contra o processamento NAT e a saída para a internet dos fluxos reais, em vez de colocar endpoints em todo lugar ou em lugar nenhum, por princípio.

### Projeto de inspeção que respeita classes de tráfego

Um padrão maduro classifica o tráfego em classes, com caminhos diferentes. O tráfego para serviços da AWS usa endpoints de gateway ou de interface dentro da VPC e nunca toca em inspeção por NAT ou firewall. A saída para a internet a partir da produção usa NAT zonal, com inspeção central apenas onde a classe do fluxo exige, ou endpoints de firewall em cada zona onde a escala os justifica. O tráfego leste-oeste entre camadas permanece dentro dos grupos de segurança da VPC. O tráfego administrativo vai por caminhos inspecionados de salto (jump hosts). O tráfego híbrido usa anexações Direct Connect ou VPN ao transit gateway, com tabelas de rotas que segmentam cada classe.

A inspeção baseada em Cloud WAN e em Gateway Load Balancer insere appliances em caminhos definidos, o que ajuda quando recursos de inspeção de terceiros são obrigatórios. Regras de firewall DNS do Route 53 Resolver podem bloquear domínios maliciosos conhecidos antes de tentativas de conexão, reduzindo tentativas de saída de forma barata. A observabilidade de custo verifica o projeto: GBs processados pelo NAT por sub-rede, processamento do transit gateway, processamento de endpoint e volumes entre AZs são cada um marcados ou atribuíveis, para que regressões sejam visíveis por VPC. A resposta profissional equilibra um requisito obrigatório de inspeção contra a classificação de fluxos, e prova com dados de custo que apenas os fluxos de que a política se importa pagam o pedágio de trânsito.

## Como funciona na prática

Classifique os fluxos, mantenha o tráfego dos serviços da AWS em endpoints, e inspecione apenas as classes de saída que a política exige. O bloco de comandos cria um endpoint de interface para um serviço sensível, com um formato restritivo de política.

```bash
aws ec2 create-vpc-endpoint --vpc-id vpc-0123456789abcdef0 --vpc-endpoint-type Interface --service-name com.amazonaws.us-east-1.kms --subnet-ids subnet-111aaa,subnet-222bbb --security-group-ids sg-0123456789abcdef0 --region us-east-1
```

Passo 1: classifique os fluxos pela classe de destino: serviços da AWS, saída para a internet, camadas dentro da VPC, locais híbridos, caminhos administrativos. Para cada classe, registre a inspeção exigida, o caminho permitido e o medidor que será cobrado.

Passo 2: mova o tráfego dos serviços da AWS para endpoints de gateway para S3 e DynamoDB em toda parte, e endpoints de interface apenas para serviços cuja política ou privacidade os exige, posicionados por zona onde a latência exige.

Passo 3: mantenha o NAT zonal para a saída para a internet, roteie a saída de produção pelo caminho de inspeção que o regulador exige, e remova por completo o tráfego para S3 e DynamoDB desse caminho. Confirme com logs de fluxo que chamadas ao S3 a partir de sub-redes privadas não atingem mais o NAT nem o firewall.

Passo 4: instrumente GBs processados pelo NAT, processamento de transit e processamento de endpoint por VPC, com tags de custo, alarme sobre crescimento, e revise o caminho central trimestralmente conforme as classes de tráfego mudam com serviços novos.

### Comparação

| Classe de tráfego | Caminho recomendado | Razão de custo |
| --- | --- | --- |
| S3 e DynamoDB a partir de sub-redes privadas | Endpoint de VPC de gateway | Sem pedágio horário de endpoint e sem processamento NAT |
| Caminhos sensíveis de controle de serviços da AWS | Endpoint de interface com política | Privacidade e política justificam hora mais processamento |
| Saída de produção para a internet | NAT zonal, inspecionado onde exigido | Paga processamento apenas na classe de saída |
| Tráfego leste-oeste entre camadas | Dentro dos grupos de segurança da VPC | Sem pedágio de trânsito nem de inspeção |
| Replicação híbrida por linha alugada | Anexação Direct Connect | O tratamento de transferência difere da saída para a internet |

:::predict Uma VPC central de inspeção processa a maior parte do tráfego de saída, mas a fatura mostra muito processamento NAT e acessos repetidos ao S3 por cargas privadas. O que a equipe de rede deve avaliar primeiro?
Separe a saída necessária para a internet do tráfego de serviço, quantifique cada fluxo e seu caminho e avalie endpoints de gateway para S3 quando apropriado. Mantenha a inspeção nos fluxos que precisam dela e compare o caminho de dados revisado e o volume de processamento medido antes de alterar o roteamento compartilhado.
:::

:::warning Armadilhas comuns
- Forçar todo tráfego, incluindo chamadas a serviços da AWS, pela inspeção central.
- Colocar endpoints de interface em toda zona de toda VPC, sem uma necessidade de fluxo.
- Economizar o custo horário do NAT com um único gateway compartilhado e pagar mais em transferência entre zonas.
- Inspecionar o tráfego do S3 por firewalls que adicionam latência e custo de processamento.
- Centralizar a saída sem atribuição de custo por VPC para provar qual fluxo paga.
:::

:::exam-lens Foco do exame
- Classifique os fluxos antes de escolher caminhos e inspeção.
- Mantenha o tráfego dos serviços da AWS em endpoints e fora dos caminhos NAT.
- Pague pedágios de endpoint de interface apenas onde privacidade ou política exige.
- Inspecione classes de saída obrigatórias e deixe as classes locais em paz.
- Atribua o processamento de NAT, de transit e de endpoint por VPC, para revisão.
:::

## Resumo

- A centralização geral cobra de todo fluxo uma inspeção de que poucos precisam.
- Endpoints de gateway são o caminho correto e barato para S3 e DynamoDB.
- Endpoints de interface custam por hora, por zona, mais processamento.
- A classificação de fluxos é a habilidade central da arquitetura de custo de rede.
- A atribuição de custos prova se as regras de projeto sobreviveram ao uso.
