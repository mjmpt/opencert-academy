---
id: cdl-l-5.2b
exam: gcp-cdl
lang: pt-br
title: "Produtos de proteção de rede e de dados, e como o Google Cloud conquista confiança"
summary: "O que Cloud VPC, firewalls, Cloud VPN, Cloud Interconnect, Cloud Armor, Identity-Aware Proxy, Certificate Manager, Cloud Logging, IAM, Sensitive Data Protection e Confidential Computing fazem, e como relatórios de transparência, auditorias, soberania e residência de dados constroem confiança."
---

## Cenário

Uma seguradora na Alemanha está movendo seu sistema de administração de apólices para o Google Cloud. O conselho de trabalhadores, o encarregado de proteção de dados e o regulador têm, cada um, suas perguntas. A equipe de rede precisa conectar o datacenter da sede. A equipe web precisa proteger o portal do cliente contra ataques. Os reguladores de sinistros que trabalham de casa precisam acessar um app interno sem uma VPN complicada. E o encarregado de proteção de dados pergunta: "Como sabemos que o Google faz o que diz, e podemos manter nossos dados na UE?"

## O que você precisa saber

### Produtos de segurança de rede

- **Cloud VPC (Virtual Private Cloud)**: uma rede privada, definida por software, para seus recursos do Google Cloud. As redes VPC são globais, com sub-redes nas regiões que você escolher. Os recursos conversam por endereços IP internos sem passar pela internet.
- **Firewalls**: regras e políticas de firewall da VPC permitem ou negam tráfego de e para recursos com base em faixas de IP, protocolos, portas, tags e contas de serviço. Negar por padrão o tráfego de entrada, abrindo apenas as portas necessárias, segue o privilégio mínimo.
- **Cloud VPN**: estende com segurança sua rede local até sua rede VPC por meio de um túnel **IPsec** criptografado pela internet. Rápida de configurar, boa para largura de banda moderada.
- **Cloud Interconnect**: uma conexão privada e de alta largura de banda entre sua rede e a do Google, que não passa pela internet pública. O **Dedicated Interconnect** é um link físico direto em uma instalação de colocation; o **Partner Interconnect** conecta por meio de um provedor de serviços suportado.
- **Cloud Armor**: protege aplicações expostas à internet atrás dos balanceadores de carga do Google contra ataques **DDoS** e, como **web application firewall (WAF)**, contra ataques web comuns, como injeção de SQL e cross-site scripting.
- **Identity-Aware Proxy (IAP)**: controla o acesso a aplicações e VMs com base na identidade e no contexto do usuário, em vez da localização na rede. Uma forma zero trust de acessar apps internos sem VPN.
- **Certificate Manager**: obtém, implanta e gerencia certificados TLS para seus serviços, incluindo renovação automática, para que conexões criptografadas não quebrem quando um certificado expira.

| Necessidade | Produto |
|---|---|
| Rede privada para recursos de nuvem | Cloud VPC |
| Permitir ou bloquear tráfego por regra | Regras e políticas de firewall |
| Link criptografado com o escritório pela internet | Cloud VPN |
| Link privado e de alta largura de banda com um datacenter | Cloud Interconnect |
| Parar DDoS e ataques web na borda | Cloud Armor |
| Acessar apps internos por identidade, sem VPN | Identity-Aware Proxy |
| Gerenciar e renovar certificados TLS | Certificate Manager |

### Produtos de dados, identidade e visibilidade

- **IAM**: quem pode fazer o quê em qual recurso.
- **Cloud Logging**: coleta, armazena e pesquisa logs, incluindo o Cloud Audit Logs, para investigação e evidências de conformidade.
- **Sensitive Data Protection**: descobre, classifica e desidentifica dados sensíveis, como nomes, números fiscais ou dados de saúde, por exemplo mascarando-os em conjuntos de teste.
- **Confidential Computing**: mantém os dados criptografados enquanto são processados.

### Como o Google Cloud conquista e mantém a confiança

A confiança se constrói com evidências, não com promessas. O guia do exame cita vários mecanismos:

- **Relatórios de transparência**: o Google publica dados sobre solicitações governamentais de dados de usuários e como responde a elas, e documenta suas políticas para essas solicitações.
- **Auditorias de terceiros**: auditores independentes verificam o Google Cloud em relação a normas como ISO/IEC 27001, SOC 1, SOC 2 e SOC 3, e PCI DSS.
- **Recursos de conformidade**: o centro de recursos de conformidade lista certificações e regulamentos, e os clientes podem baixar relatórios de auditoria pelo **Compliance Reports Manager**.
- **Soberania digital**: dar aos clientes controle sobre seus dados, operações e software, por exemplo sobre quem pode acessar os dados e onde as chaves ficam.
- **Residência de dados**: escolher o local geográfico onde os dados são armazenados. O **Assured Workloads** ajuda a impor isso com limites de dados, por exemplo restringindo recursos a regiões da UE, junto com controles de acesso e de pessoal.

| Pergunta de confiança | Mecanismo |
|---|---|
| O Google segue as próprias regras? | Auditorias e certificações de terceiros |
| Conseguimos as evidências? | Compliance Reports Manager |
| E as solicitações governamentais? | Relatórios de transparência e políticas publicadas |
| Nossos dados podem ficar na UE? | Residência de dados com limites regionais (Assured Workloads) |
| Mantemos o controle? | Opções de soberania: controle de chaves, controles de acesso |

## Como funciona na prática

O arquiteto de nuvem da seguradora escreve o desenho de segurança.

```text
Connectivity
  head office  -> Partner Interconnect (2 links) to europe-west3
  branch sites -> Cloud VPN (IPsec) as backup path
Network
  one VPC, subnets in europe-west3 and europe-west4
  firewall: deny all ingress; allow 443 from load balancer ranges only
Customer portal
  external Application Load Balancer + Cloud Armor (DDoS, WAF rules)
  certificates: Certificate Manager, auto renewal
Adjuster app
  behind Identity-Aware Proxy; group claims-adjusters; managed devices only
Data
  Sensitive Data Protection masks customer data in test projects
  Cloud Logging keeps audit logs for 1 year
Compliance
  Assured Workloads folder with EU data boundary
  download ISO 27001 and SOC 2 reports from Compliance Reports Manager
```

### Respondendo ao encarregado de proteção de dados

Os dados ficam em regiões da UE porque o limite do Assured Workloads bloqueia recursos em outros lugares. Relatórios de auditoria independentes mostram que os controles são testados. Os relatórios de transparência mostram como o Google trata solicitações governamentais. Os logs de auditoria mostram quem acessou o quê. O regulador recebe as mesmas evidências.

### Respondendo aos reguladores de sinistros

Eles abrem o app interno no navegador. O IAP verifica a identidade e se o dispositivo é gerenciado, e então libera o acesso. Sem cliente VPN, e o app nunca fica exposto à internet aberta.

## Armadilhas comuns

- **Escolher VPN quando a necessidade é um link grande, privado e estável.** O Cloud Interconnect dá mais largura de banda e não usa a internet pública.
- **Usar regras de firewall para parar ataques web.** Firewalls de rede filtram portas e endereços; o WAF do Cloud Armor inspeciona requisições web.
- **Abrir apps internos à internet ou a uma VPN ampla.** O IAP dá acesso baseado em identidade.
- **Deixar certificados expirarem.** O Certificate Manager automatiza a renovação.
- **Confundir residência de dados com soberania.** Residência é onde os dados ficam armazenados; soberania é um controle mais amplo sobre dados, acessos e operações.

## Foco do exame

- Associar Cloud VPC, firewalls, Cloud VPN, Cloud Interconnect, Cloud Armor, IAP e Certificate Manager a casos de uso.
- Reconhecer os papéis de IAM, Cloud Logging, Sensitive Data Protection e Confidential Computing.
- Descrever como relatórios de transparência, auditorias de terceiros, recursos de conformidade, soberania digital e residência de dados constroem a confiança dos clientes.

## Resumo

- VPC e firewalls criam e protegem redes privadas na nuvem.
- O Cloud VPN usa IPsec pela internet; o Cloud Interconnect é um link privado de alta largura de banda.
- O Cloud Armor bloqueia DDoS e ataques web; o IAP dá acesso por identidade, sem VPN.
- O Certificate Manager mantém os certificados TLS válidos.
- O Sensitive Data Protection encontra e mascara dados sensíveis.
- Auditorias, relatórios de transparência, relatórios de conformidade, soberania e residência de dados conquistam confiança.
