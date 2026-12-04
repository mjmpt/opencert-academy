---
id: clf-l-3.5
exam: clf-c02
lang: pt-br
title: "Redes na AWS: VPC, sub-redes, security groups, network ACLs e Route 53"
summary: "Como uma VPC é organizada, como o tráfego chega a sub-redes públicas e privadas, a diferença entre security groups com estado e network ACLs sem estado, e como o DNS e os serviços de borda direcionam os usuários."
---

## Cenário

Uma empresa SaaS está migrando o portal de clientes para a AWS. Os servidores web devem ser acessíveis pela internet por meio de um balanceador de carga. O banco de dados nunca pode ser acessível pela internet. Os servidores de banco ainda precisam baixar patches do sistema operacional. A equipe de segurança também quer bloquear uma faixa de IPs hostis de toda a sub-rede web depois de um ataque no mês passado, e a equipe de produto quer que os clientes acessem o portal em `portal.example.com`, com failover automático se o site principal cair. O engenheiro de rede desenha o projeto antes de começar o chamado de construção.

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

```text
VPC portal-prod  10.0.0.0/16  eu-west-1

Sub-rede          AZ          CIDR          Rota 0.0.0.0/0 para  Hospeda
public-a          eu-west-1a  10.0.0.0/24   internet gateway     ALB, NAT gateway
public-b          eu-west-1b  10.0.1.0/24   internet gateway     ALB
app-a             eu-west-1a  10.0.10.0/24  NAT gateway          servidores web
app-b             eu-west-1b  10.0.11.0/24  NAT gateway          servidores web
db-a              eu-west-1a  10.0.20.0/24  nenhuma              banco primário
db-b              eu-west-1b  10.0.21.0/24  nenhuma              banco standby

Security groups
  sg-alb   entrada 443 de 0.0.0.0/0
  sg-web   entrada 8080 somente de sg-alb
  sg-db    entrada 5432 somente de sg-web
Network ACL nas sub-redes públicas
  regra 90  negar tudo de 203.0.113.0/24
  regra 100 permitir tudo (comportamento padrão mantido)
```

### Por que o banco está seguro

As sub-redes do banco não têm rota para a internet, então nada na internet consegue alcançá-las. Mesmo dentro da VPC, o security group do banco aceita a porta 5432 apenas de instâncias do security group web. Duas camadas independentes protegem o banco. Os servidores web nas sub-redes de aplicação baixam patches pelo NAT gateway, mas ninguém de fora consegue iniciar uma conexão com eles.

### Bloqueando a faixa hostil

Os security groups não conseguem negar, então o engenheiro acrescenta a regra 90 na network ACL das sub-redes públicas. Como as regras das ACLs são avaliadas em ordem, a negação na 90 se aplica antes da permissão na 100.

### DNS com failover

No Route 53, o engenheiro cria um registro de failover para `portal.example.com`. O primário aponta para o balanceador de carga em eu-west-1, com uma verificação de integridade; o secundário aponta para uma página estática de manutenção em outra Região. Se a verificação de integridade falhar, o Route 53 responde com o secundário.

```text
aws ec2 describe-route-tables --filters Name=vpc-id,Values=vpc-0abc123 --query "RouteTables[].Routes[]"
```

O engenheiro executa este comando depois da construção para confirmar que apenas as sub-redes públicas roteiam para o internet gateway.

## Armadilhas comuns

- **Colocar um banco de dados em uma sub-rede pública "por conveniência".** Use sub-redes privadas e referências a security groups.
- **Esperar que um security group negue uma faixa de IPs.** Security groups apenas permitem; use uma network ACL para negar.
- **Esquecer o tráfego de retorno em uma network ACL.** As ACLs são sem estado; permita a faixa de portas efêmeras para as respostas.
- **Achar que um NAT gateway deixa a internet alcançar instâncias privadas.** Ele permite apenas conexões de saída.
- **Presumir que o peering de VPC é transitivo.** Use o Transit Gateway para conexões em formato de hub entre muitas VPCs.

## Foco do exame

- Descreva uma VPC, sub-redes, tabelas de rotas, internet gateways e NAT gateways.
- Diferencie security groups (com estado, nível de instância, apenas permissão) de network ACLs (sem estado, nível de sub-rede, permissão e negação).
- Coloque os recursos corretamente em sub-redes públicas ou privadas.
- Conheça o Route 53 para DNS, registro de domínios e roteamento baseado em saúde.
- Escolha o CloudFront ou o Global Accelerator para entrega na borda e roteamento global rápido.

## Resumo

- Uma VPC é a sua rede isolada em uma Região; cada sub-rede fica em uma Zona de Disponibilidade.
- Sub-redes públicas roteiam para um internet gateway; sub-redes privadas usam um NAT gateway apenas para acesso de saída.
- Security groups são firewalls com estado, apenas de permissão, em instâncias; network ACLs são regras de sub-rede sem estado, com negação.
- O peering de VPC liga duas VPCs; o Transit Gateway liga muitas redes por meio de um hub.
- O Route 53 cuida do DNS e do failover; o CloudFront armazena em cache na borda; o Global Accelerator oferece IPs estáticos pela rede da AWS.
