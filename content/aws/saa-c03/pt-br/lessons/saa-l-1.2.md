---
id: saa-l-1.2
exam: saa-c03
lang: pt-br
title: "Projeto seguro de VPC: sub-redes, grupos de segurança, ACLs de rede, NAT e endpoints"
summary: "Projete arquiteturas de VPC com sub-redes públicas e privadas, grupos de segurança, ACLs de rede, gateways NAT e endpoints de VPC."
---

## Cenário

Uma startup da área de saúde roda uma aplicação web em três camadas: um site público, uma camada de aplicação e um banco de dados PostgreSQL. Um teste de invasão descobriu que a sub-rede do banco de dados tem uma rota para o gateway de internet, que os servidores de aplicação têm IPs públicos e que as instâncias acessam o S3 pela internet pública. Você precisa redesenhar a rede para que somente o balanceador de carga seja acessível pela internet e para que o tráfego para os serviços da AWS permaneça na rede da AWS.

## O que você precisa saber

### Blocos de construção de uma VPC

Uma **VPC** é uma rede privada em uma Região, com um intervalo CIDR. Uma **sub-rede** fica em uma única Zona de Disponibilidade. Uma sub-rede é **pública** quando sua tabela de rotas tem uma rota para um **gateway de internet** e as instâncias têm endereços públicos. Uma sub-rede é **privada** quando não tem essa rota. Uma **tabela de rotas** decide para onde vai o tráfego de cada destino: `local` para o intervalo da VPC, `0.0.0.0/0` para o gateway de internet ou para um gateway NAT, e rotas para peering, Transit Gateway ou VPN. A rota mais específica vence.

Um padrão comum são três camadas em pelo menos duas AZs: sub-redes públicas para balanceadores de carga e gateways NAT, sub-redes privadas de aplicação e sub-redes privadas de dados, sem nenhuma rota para a internet.

### Grupos de segurança

Um grupo de segurança é um firewall virtual anexado a uma interface de rede (portanto, a uma instância, um balanceador de carga, um banco RDS ou uma função Lambda em uma VPC). Propriedades que você precisa conhecer:

- Ele é **com estado** (stateful): se a requisição de entrada é permitida, a resposta de saída é permitida independentemente das regras de saída.
- Ele tem somente regras de **permissão** (allow). Não existe regra de negação.
- O padrão de um grupo novo: nenhuma regra de entrada, toda a saída permitida.
- As regras podem referenciar outro grupo de segurança como origem. Essa é a forma preferida de encadear camadas: o grupo do banco permite a porta 5432 a partir do grupo da aplicação, e não a partir de um intervalo de IPs.
- Todas as regras são avaliadas em conjunto, e as alterações valem imediatamente.

### ACLs de rede

Uma ACL de rede é um filtro sem estado (stateless) na fronteira da sub-rede. Ela tem regras numeradas de **permissão e negação**, avaliadas em ordem, da menor numeração para a maior, e a primeira correspondência vence. Como ela não tem estado, o tráfego de retorno precisa ser permitido explicitamente, incluindo as portas efêmeras (de 1024 a 65535 para muitos clientes). A ACL de rede padrão permite todo o tráfego. Use as ACLs como uma camada extra e grosseira, por exemplo para negar um intervalo CIDR já conhecido como malicioso, e confie nos grupos de segurança para o controle fino.

| Característica | Grupo de segurança | ACL de rede |
|---|---|---|
| Nível | Interface de rede (instância) | Sub-rede |
| Estado | Com estado | Sem estado |
| Regras | Somente permissão | Permissão e negação |
| Avaliação | Todas as regras juntas | Em ordem numérica, primeira correspondência |
| Aplica-se a | Somente aos recursos aos quais está anexado | Todos os recursos da sub-rede |

### Gateways NAT

Instâncias em sub-redes privadas às vezes precisam de acesso de saída à internet para atualizações ou APIs. Um **gateway NAT** em uma sub-rede pública permite que elas iniciem conexões de saída, enquanto bloqueia conexões de entrada vindas da internet. Ele é um recurso gerenciado e zonal, que escala automaticamente. Para resiliência, crie um por AZ e direcione cada sub-rede privada para o gateway NAT da própria AZ. Um gateway NAT pode ser público (com um Elastic IP) ou privado (para traduzir entre redes privadas). Para IPv6, um **gateway de internet somente de saída** (egress-only) oferece acesso apenas de saída.

### Endpoints de VPC

Um endpoint permite que recursos de uma VPC acessem um serviço da AWS sem passar pela internet, por um gateway NAT ou por uma VPN.

- **Endpoints de gateway** suportam Amazon S3 e DynamoDB. Eles são alvos nas tabelas de rotas, são gratuitos, e você pode restringi-los com uma política de endpoint.
- **Endpoints de interface** (AWS PrivateLink) criam interfaces de rede elásticas com IPs privados nas suas sub-redes, para muitos serviços e para serviços publicados por outras contas ou fornecedores. Eles têm cobrança por hora e por dados, e são protegidos por grupos de segurança.

Uma política de bucket pode exigir que as requisições cheguem por um endpoint específico com a condição `aws:SourceVpce`, o que fecha o acesso vindo de qualquer outro lugar.

### Estratégia de segmentação

Coloque em sub-redes públicas somente o que precisa ser público, normalmente balanceadores de carga, gateways NAT e alternativas a bastion. Prefira o Session Manager do AWS Systems Manager ao SSH de entrada, já que ele não precisa de porta aberta e registra as sessões. Coloque os bancos de dados em sub-redes sem rota para a internet. Use VPCs ou contas separadas para produção e não produção.

## Como funciona na prática

Projeto para a aplicação de saúde, duas AZs, VPC `10.0.0.0/16`:

| Camada de sub-rede | CIDRs | Rota para a internet |
|---|---|---|
| Pública (ALB, NAT) | 10.0.0.0/24, 10.0.1.0/24 | Gateway de internet |
| Aplicação (privada) | 10.0.10.0/24, 10.0.11.0/24 | Gateway NAT na mesma AZ |
| Dados (privada) | 10.0.20.0/24, 10.0.21.0/24 | Nenhuma |

Cadeia de grupos de segurança:

1. `sg-alb`: entrada na porta 443 a partir de `0.0.0.0/0`.
2. `sg-app`: entrada na porta 8080 somente a partir de `sg-alb`.
3. `sg-db`: entrada na porta 5432 somente a partir de `sg-app`.

Crie um endpoint de gateway para o S3, para que as instâncias parem de usar o gateway NAT para o S3:

```bash
aws ec2 create-vpc-endpoint \
  --vpc-id vpc-0abc1234 \
  --service-name com.amazonaws.eu-west-1.s3 \
  --route-table-ids rtb-0app1 rtb-0app2
```

Depois, verifique na tabela de rotas se existe uma rota de lista de prefixos apontando para `vpce-...`. Remova os IPs públicos da camada de aplicação, apague a rota para a internet das sub-redes de dados e teste a aplicação novamente. O VPC Reachability Analyzer pode confirmar que não existe um caminho da internet até o banco de dados.

## Armadilhas comuns

- **Abrir o banco de dados para um CIDR em vez de um grupo de segurança.** Os IPs mudam, as referências a grupos não.
- **Colocar um gateway NAT em uma sub-rede privada.** Ele precisa estar em uma sub-rede pública com rota para o gateway de internet.
- **Um único gateway NAT para todas as AZs.** Uma falha em uma AZ corta o acesso de saída das demais. É mais barato, mas menos resiliente.
- **Esquecer as portas efêmeras em uma ACL.** Regras sem estado precisam de regras para o tráfego de retorno.
- **Usar endpoints de interface para o S3 quando um endpoint de gateway basta.** O endpoint de gateway é gratuito.
- **IPs públicos em instâncias da camada privada.** Elas ficam expostas sempre que uma rota ou regra muda.

## Foco do exame

- Decida entre sub-redes públicas e privadas e onde cada componente deve ficar.
- Escolha entre grupo de segurança e ACL de rede para um requisito (negar um intervalo específico de IPs aponta para a ACL de rede).
- Escolha um gateway NAT para acesso somente de saída, e endpoints para manter o tráfego dos serviços da AWS privado.
- Escolha endpoints de gateway para S3 e DynamoDB, e endpoints de interface para os demais serviços e para o PrivateLink.
- Encadeie grupos de segurança por referência entre as camadas.

## Resumo

- Uma sub-rede só é pública quando tem rota para um gateway de internet. As camadas de dados não devem ter rota para a internet.
- Grupos de segurança são listas de permissão com estado, anexadas às interfaces. ACLs de rede são listas de permissão e negação sem estado, nas sub-redes.
- Gateways NAT dão às sub-redes privadas acesso de saída, um por AZ para resiliência.
- Endpoints de gateway (S3, DynamoDB) são gratuitos. Endpoints de interface usam o PrivateLink.
- Referencie grupos de segurança entre si para modelar as camadas.
- Use o Session Manager em vez de abrir portas de gerenciamento.
