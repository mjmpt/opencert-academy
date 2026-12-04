---
id: saa-l-4.4
exam: saa-c03
lang: pt-br
title: "Redes com custo otimizado: gateways NAT, endpoints de VPC, transferência de dados e CloudFront"
summary: "Como a transferência de dados e os serviços de rede impulsionam os custos da AWS, e como reduzi-los com endpoints de gateway e de interface da VPC, projeto de gateways NAT, cache no CloudFront, manutenção do tráfego em uma AZ ou Região e a conexão híbrida certa."
---

## Cenário

Uma empresa de análise de dados vê um item grande chamado "EC2-Other" na fatura. O Cost Explorer mostra que a maior parte é processamento de dados do gateway NAT e transferência de dados. Sub-redes privadas em três AZs enviam terabytes de dados para o S3 pelos gateways NAT todos os dias, servidores de uma AZ se comunicam intensamente com um banco de dados em outra AZ, e os clientes baixam relatórios diretamente de um bucket do S3 em uma única Região. O arquiteto deve reduzir as cobranças de rede sem expor as instâncias privadas à internet.

## O que você precisa saber

### Para onde vai o dinheiro da rede

- A **transferência de dados para a internet** é cobrada por GB, com faixas de preço.
- A **transferência entre AZs** dentro de uma Região é cobrada nos dois sentidos para muitos serviços.
- A **transferência entre Regiões** é cobrada quando os dados cruzam Regiões.
- O **gateway NAT** cobra uma taxa horária por gateway, mais uma taxa de **processamento de dados por GB** sobre todo o tráfego que passa por ele.
- Os **endpoints de interface da VPC** (PrivateLink) cobram por hora por AZ, mais por GB.
- A **VPN** e o **Direct Connect** têm taxas de porta ou de conexão, mais as cobranças de transferência de dados.
- A transferência de dados **para** a AWS vinda da internet é geralmente gratuita.

### Cortando os custos

Os **endpoints de gateway da VPC** para o **Amazon S3** e o **DynamoDB** levam o tráfego das sub-redes privadas diretamente a esses serviços, sem passar por um gateway NAT, e **não têm cobrança adicional**. Muitas vezes essa é a maior economia isolada para cargas privadas que movimentam muitos dados.

Os **endpoints de interface** alcançam muitos outros serviços da AWS de forma privada. Eles custam dinheiro, mas podem sair mais baratos que o processamento NAT em volumes altos, além de melhorar a segurança.

**Projeto de gateway NAT**: um gateway NAT por AZ evita cobranças entre AZs e dá resiliência por AZ; mandar todas as AZs por um único gateway NAT economiza as taxas horárias, mas acrescenta cobranças entre AZs e um ponto único de falha. Escolha de acordo com o volume de tráfego e as necessidades de disponibilidade.

**Mantenha o tráfego local**: coloque os componentes que trocam muitas mensagens na mesma AZ, quando o projeto de disponibilidade permitir, use balanceamento de carga com consciência de AZ e evite chamadas entre Regiões em caminhos críticos.

O **Amazon CloudFront** armazena o conteúdo em pontos de borda perto dos usuários. A transferência de dados das origens da AWS para o CloudFront não é cobrada, e o preço da transferência de saída do CloudFront costuma ser menor que o de servir diretamente do S3 ou do EC2, enquanto o cache reduz a carga na origem. As **classes de preço do CloudFront** limitam quais pontos de borda são usados, para reduzir o custo.

A **compressão** e os formatos eficientes reduzem os bytes transferidos. O **S3 Transfer Acceleration** acelera uploads, mas acrescenta custo; use-o somente quando for necessário.

**Conectividade híbrida**: a VPN Site-to-Site é barata para começar; o **Direct Connect** tem um preço de transferência de saída por GB menor e desempenho consistente para volumes grandes e constantes.

### Comparação

| Caminho | Comportamento de custo | Alternativa mais barata |
|---|---|---|
| EC2 privado para o S3 via gateway NAT | Taxa horária do NAT + processamento por GB | Endpoint de gateway do S3 (sem cobrança extra) |
| EC2 privado para outras APIs da AWS via NAT | NAT por GB | Endpoints de interface para alto volume |
| Aplicação na AZ-a para banco na AZ-b | Entre AZs por GB, nos dois sentidos | Posicionar na mesma AZ o tráfego de leitura, quando possível |
| Usuários baixam diretamente do S3 | Transferência de saída para a internet | CloudFront na frente do S3 |
| Grande transferência constante do local pela VPN | Tarifas de transferência da internet | Direct Connect |

### Encontrando as cobranças

Use o **Cost Explorer** agrupado por tipo de uso (procure por `NatGateway-Bytes`, `DataTransfer-Regional-Bytes`, `DataTransfer-Out-Bytes`), os **VPC Flow Logs** para ver quais origens e destinos geram tráfego, e o **Cost and Usage Report** para os detalhes.

## Como funciona na prática

```text
1. Cost Explorer: agrupar "EC2-Other" por tipo de uso
   -> NatGateway-Bytes 62%, DataTransfer-Regional-Bytes 21%
2. VPC Flow Logs + análise: a maior parte dos bytes do NAT vai para listas de prefixos do S3
3. Criar um endpoint de gateway do S3; adicionar rotas às tabelas de rotas privadas
   -> o processamento do NAT cai de forma acentuada; o tráfego do S3 deixa de passar pelo NAT
4. Manter um gateway NAT por AZ para o tráfego de internet restante (resiliência, sem cobrança entre AZs)
5. Servidores de relatórios com muita leitura: mover o tráfego de leitura para um leitor Aurora na mesma AZ
6. Downloads dos clientes: distribuição do CloudFront com origem S3 (controle de acesso à origem),
   compressão ativada, classe de preço compatível com as Regiões dos clientes
7. Revisar os custos após 30 dias
```

Criando o endpoint de gateway do S3 pela CLI:

```text
aws ec2 create-vpc-endpoint --vpc-id vpc-0abc --service-name com.amazonaws.eu-west-1.s3 \
  --vpc-endpoint-type Gateway --route-table-ids rtb-0a1 rtb-0b2 rtb-0c3
```

As políticas de endpoint podem restringir quais buckets são acessíveis, o que também melhora a segurança.

### Projetando para o custo desde o início

Os custos de rede são mais fáceis de evitar do que de remover. Em projetos novos, adicione endpoints de gateway para o S3 e o DynamoDB por padrão, decida cedo quais tráfegos precisam cruzar AZs por resiliência e quais podem ficar locais, coloque o CloudFront na frente do conteúdo público e estime a transferência de dados na AWS Pricing Calculator junto com a computação e o armazenamento. Marque os gateways NAT e os endpoints por equipe, para que os custos fiquem visíveis.

### Balanceadores de carga e endereços IP

O Elastic Load Balancing cobra por hora, mais unidades de capacidade baseadas no tráfego, nas conexões e nas regras. Consolidar muitas aplicações pequenas atrás de um único Application Load Balancer, com regras por host ou por caminho, pode sair mais barato do que um balanceador por aplicação. Os endereços IPv4 públicos também têm uma cobrança horária, inclusive os Elastic IPs anexados ou ociosos, então libere os que não usa e considere IPv6 onde os clientes oferecem suporte.

### Revisando os custos de rede regularmente

As cobranças de rede mudam conforme as aplicações mudam. Acrescente uma verificação mensal dos tipos de uso de transferência de dados mais caros no Cost Explorer, e configure um alerta do AWS Budgets para os custos de gateway NAT e de transferência de dados, para que um crescimento repentino seja notado rapidamente. Quando um novo serviço começa a enviar grandes volumes entre AZs, Regiões ou para a internet, o alerta dispara uma revisão de projeto antes que o custo vire um hábito.

## Armadilhas comuns

- **Enviar o tráfego do S3 e do DynamoDB pelos gateways NAT**, em vez de usar os endpoints de gateway gratuitos.
- **Um único gateway NAT para todas as AZs**, criando cobranças entre AZs e um ponto único de falha.
- **Ignorar a transferência entre AZs** em serviços que trocam muitas mensagens.
- **Servir downloads grandes diretamente do S3 ou do EC2**, em vez de pelo CloudFront.
- **Não usar os Flow Logs** para descobrir quem gera o tráfego.

## Foco do exame

- Identifique os principais geradores de custo de rede: saída para a internet, entre AZs, entre Regiões e processamento NAT.
- Use endpoints de gateway para o S3 e o DynamoDB, e endpoints de interface para os outros serviços.
- Projete gateways NAT por AZ e mantenha o tráfego intenso local.
- Use o CloudFront e o Direct Connect para reduzir custos de transferência, quando for adequado.

## Resumo

- Gateways NAT cobram por GB processado; evite enviar o tráfego do S3 e do DynamoDB por eles.
- Os endpoints de gateway para o S3 e o DynamoDB não têm cobrança adicional.
- As transferências entre AZs e entre Regiões se acumulam; mantenha os caminhos críticos locais.
- O CloudFront reduz o custo de saída e a carga na origem.
- Use os tipos de uso do Cost Explorer e os Flow Logs para encontrar o tráfego.
