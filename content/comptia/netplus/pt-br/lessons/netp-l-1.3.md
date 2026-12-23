---
id: netp-l-1.3
exam: netplus
exam_version: "V9 (N10-009), launched 2024-06-20"
objective_ids: [netp-1.3]
lang: pt-br
title: "Conceitos de nuvem: modelos, serviços e redes virtuais"
summary: "Modelos de implantação e de serviço, funções de rede virtualizadas e os blocos de construção de rede virtual de um provedor de nuvem."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/glossary/term/cloud_computing
    title: "Cloud computing (NIST CSRC glossary)"
    checked: 2026-11-23
    expect: ["cloud"]
  - url: https://www.rfc-editor.org/rfc/rfc1918
    title: "RFC 1918, Address Allocation for Private Internets (IETF)"
    checked: 2026-11-23
    expect: ["private internets"]
  - url: https://www.rfc-editor.org/rfc/rfc7348
    title: "RFC 7348, VXLAN (IETF)"
    checked: 2026-11-23
    expect: ["virtual extensible"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Migração lift-and-shift expõe sub-redes públicas mal configuradas
Um varejista quer lançar uma loja virtual sazonal em seis semanas. Comprar servidores, montá-los em racks e esperar por um circuito levaria doze. O arquiteto propõe hospedar a loja em uma nuvem pública, manter por enquanto o banco de dados de clientes no local e conectar os dois lados de forma privada. O técnico de rede precisa entender o vocabulário desse projeto: qual é o modelo, quem administra cada camada e como é uma rede virtual dentro do provedor.
:::

## Comparar IaaS, PaaS, SaaS e modelos de implantação em nuvem

### A definição da NIST

A NIST descreve a computação em nuvem como um modelo de acesso de rede sob demanda a um conjunto compartilhado de recursos configuráveis, que podem ser provisionados com esforço mínimo de gestão. As características clássicas são autosserviço sob demanda, acesso amplo pela rede, agrupamento de recursos, elasticidade rápida e serviço medido.

### Modelos de implantação

| Modelo | Quem usa | Implicação para a rede |
|---|---|---|
| Público | Muitos locatários compartilham a infraestrutura de um provedor | Acessado pela Internet ou por links privados |
| Privado | Uma única organização, no local ou hospedado | Você é dono do projeto de rede |
| Híbrido | Privado mais público, conectados | Exige um link seguro e endereçamento consistente |
| Comunitário | Organizações com requisitos em comum | Governança compartilhada |
| Multinuvem | Vários provedores | Exige um plano de conectividade e segurança para cada provedor |

### Modelos de serviço

| Modelo | Você gerencia | O provedor gerencia | Exemplo |
|---|---|---|---|
| IaaS | SO, middleware, aplicações, regras de rede | Hardware, virtualização, data center | Máquinas virtuais, redes virtuais |
| PaaS | Aplicação e dados | Runtime, SO, hardware | Banco de dados gerenciado, plataforma de aplicações |
| SaaS | Configuração e usuários | Todo o restante | E-mail hospedado, CRM |
| DaaS | Imagens de desktop e políticas | Hospedagem dos desktops virtuais | Desktops hospedados na nuvem |

O **modelo de responsabilidade compartilhada** diz que o provedor protege a própria nuvem, e o cliente protege o que coloca nela. Uma regra de firewall do cliente que expõe um banco de dados é responsabilidade do cliente.

### Características que a prova cobra

- **Elasticidade** adiciona e remove recursos automaticamente conforme a demanda muda. **Escalabilidade** é a capacidade de crescer, por escala vertical (uma máquina maior) ou horizontal (mais máquinas).
- **Multitenancy** permite que vários clientes compartilhem a mesma infraestrutura com isolamento lógico.
- **Agrupamento de recursos** e **uso medido** permitem que o provedor cobre pelo consumo.

### Funções de rede virtualizadas

**Network Functions Virtualization (NFV)** executa funções como roteadores, firewalls e load balancers como software em servidores padrão, em vez de appliances dedicados. **Software-defined networking (SDN)** separa o plano de controle (decisões) do plano de dados (encaminhamento) e os gerencia por um controlador central e por APIs.

### Blocos de construção de rede virtual

Os provedores de nuvem usam objetos parecidos com nomes diferentes:

| Conceito | Significado |
|---|---|
| Virtual private cloud / rede virtual (VPC, VNet) | Um espaço de endereços privado e isolado que você define, como `10.20.0.0/16` |
| Sub-rede | Uma fatia da VPC colocada em uma zona de disponibilidade |
| Tabela de rotas | Regras que enviam o tráfego para destinos locais, Internet, NAT ou VPN |
| Gateway de Internet | Dá às sub-redes públicas um caminho de entrada e saída da Internet |
| Gateway NAT | Permite que instâncias privadas iniciem conexões de saída sem serem alcançáveis de fora |
| Security group | Regras de permissão com estado em uma NIC virtual ou instância |
| Network ACL | Regras de permissão e negação sem estado em uma sub-rede |
| NIC virtual e IP elástico ou público | Conectam instâncias às sub-redes e dão a elas endereços públicos |

O planejamento de endereços usa o espaço privado da RFC 1918 (`10.0.0.0/8`, `172.16.0.0/12`, `192.168.0.0/16`). Sobreposição com as faixas do local impede o roteamento híbrido, por isso planeje blocos únicos antes de tudo. Dentro do data center, tecnologias de overlay como o VXLAN (RFC 7348) transportam segmentos de Camada 2 sobre uma rede de Camada 3 e permitem muito mais segmentos do que as 4094 VLANs do 802.1Q.

## Projetar sub-redes VPC, grupos de segurança e tabelas de rota

Para a loja virtual, o arquiteto desenha o seguinte:

```
On-premises 192.168.0.0/16                Cloud VPC 10.20.0.0/16
  DB server 192.168.5.20   <== VPN ==>     public subnet  10.20.1.0/24 (load balancer)
                                           private subnet 10.20.2.0/24 (web servers)
                                           NAT gateway for patches
```

1. Crie a VPC `10.20.0.0/16`. Ela não se sobrepõe a `192.168.0.0/16`.
2. Crie uma sub-rede pública (a tabela de rotas tem `0.0.0.0/0` apontando para o gateway de Internet) e uma sub-rede privada (rota `0.0.0.0/0` apontando para o gateway NAT).
3. Coloque o load balancer na sub-rede pública e os servidores web na privada.
4. Adicione regras de security group: o load balancer permite TCP 443 de qualquer origem; os servidores web permitem TCP 8080 somente do grupo do load balancer; e o banco de dados local permite TCP 5432 somente da sub-rede web, pela VPN.
5. Verifique a partir de um servidor web:

```
$ ip -br addr
eth0   UP   10.20.2.15/24
$ ip route
default via 10.20.2.1 dev eth0
10.20.0.0/16 dev eth0 proto kernel scope link src 10.20.2.15
$ nc -zv 192.168.5.20 5432
Connection to 192.168.5.20 5432 port [tcp/postgresql] succeeded!
```

Uma sub-rede pública se diferencia de uma privada apenas pela sua rota para o gateway de Internet, e não pelo nome. Se os servidores web não conseguirem alcançar o banco de dados, você verifica nesta ordem: estado do túnel VPN, entrada da tabela de rotas para `192.168.0.0/16`, security group e, por último, o firewall local.

### Comparando modelos de nuvem em um cenário

| Se o requisito for | Escolha |
|---|---|
| Controle do SO e das regras de rede, migração de servidores como estão (lift and shift) | IaaS |
| Desenvolvedores querem um runtime sem gerenciar servidores | PaaS |
| Usuários precisam de e-mail sem trabalho de infraestrutura | SaaS |
| Os dados devem ficar no local, mas há necessidade de capacidade extra sob demanda | Híbrido |

Identifique cada sub-rede e tabela de rota com seu responsável e separe camadas públicas de bancos de dados privados.

:::predict Em uma VPC na nuvem, o que diferencia um security group com estado de uma NACL sem estado?
O security group acompanha o estado da conexão e libera o retorno automaticamente; a NACL avalia entrada e saída de forma explícita.
:::

:::warning Evitar assumir que sub-redes padrão bloqueiam portas de gerência
- **Espaços de endereços sobrepostos.** Dois sites usando `10.0.0.0/16` não conseguem se rotear entre si sem NAT.
- **Presumir que o provedor protege tudo.** Security groups mal configurados e armazenamento aberto são responsabilidade do cliente.
- **Acreditar que uma sub-rede privada é privada pelo nome.** Só a tabela de rotas decide.
- **Confundir filtros stateful e stateless.** Security groups acompanham conexões; as network ACLs não, e precisam de regras de retorno.
- **Usar escala vertical quando é preciso escala horizontal.** Uma VM maior não dá alta disponibilidade.
- **Ignorar o custo de saída e a latência.** Dados que saem do provedor costumam ser cobrados, e a distância adiciona atraso.
:::

:::exam-lens Alinhar modelos de nuvem à responsabilidade compartilhada
- Identificar o modelo de implantação e o modelo de serviço a partir de uma descrição.
- Saber o que NFV e SDN mudam em relação a appliances dedicados.
- Nomear os blocos de rede de nuvem (VPC, sub-rede, gateway, security group, ACL) e o que cada um faz.
- Explicar com suas palavras elasticidade, escalabilidade e multitenancy.
- Aplicar a ideia de responsabilidade compartilhada a uma configuração incorreta.

Pontos principais:

- Público, privado, híbrido e comunitário descrevem onde a nuvem roda; IaaS, PaaS e SaaS descrevem quanto você gerencia.
- O cliente sempre continua responsável por configurar o acesso aos próprios recursos.
- NFV virtualiza appliances, e SDN separa o controle do encaminhamento.
- Uma VPC é um espaço de endereços isolado com sub-redes, tabelas de rotas, gateways e filtros.
- Um planejamento de endereços único e sem sobreposição é o primeiro passo de qualquer projeto híbrido.
:::
