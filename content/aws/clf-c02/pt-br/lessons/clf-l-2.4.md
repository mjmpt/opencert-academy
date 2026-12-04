---
id: clf-l-2.4
exam: clf-c02
lang: pt-br
title: "Serviços de segurança: Shield, WAF, GuardDuty, Inspector, Security Hub e onde buscar ajuda"
summary: "Qual serviço da AWS bloqueia ataques, qual detecta ameaças, qual encontra vulnerabilidades ou dados sensíveis, como os controles de rede se encaixam e onde ficam as orientações e os produtos de segurança."
---

## Cenário

Uma vendedora de ingressos online tem uma semana ruim. Na terça-feira, uma enxurrada de tráfego atinge o site durante uma grande venda de ingressos de show. Na quarta-feira, os logs mostram chamadas de API vindas de uma faixa de IPs conhecida por ataques, usando uma chave de acesso que deveria ser usada apenas a partir do escritório. Na quinta-feira, uma varredura aponta uma biblioteca desatualizada com uma vulnerabilidade conhecida em duas instâncias EC2. Na sexta-feira, o CISO pede ao líder de operações um plano: qual serviço da AWS resolve cada problema, como a equipe vê todos os achados em um só lugar e onde buscar ajuda na próxima vez.

## O que você precisa saber

### Proteger, detectar, encontrar, responder

Os serviços de segurança da AWS se dividem em alguns grupos. Aprender primeiro o grupo facilita identificar a resposta certa.

| Grupo | Pergunta | Serviços |
|---|---|---|
| **Proteger** | Como bloqueamos os ataques antes que cheguem à aplicação? | AWS Shield, AWS WAF, AWS Firewall Manager, security groups, network ACLs |
| **Detectar** | Algo suspeito está acontecendo agora? | Amazon GuardDuty |
| **Encontrar fraquezas** | O que no nosso ambiente está vulnerável ou exposto? | Amazon Inspector, Amazon Macie, AWS Trusted Advisor |
| **Agregar** | Onde vemos tudo junto? | AWS Security Hub |
| **Investigar** | O que causou este achado? | Amazon Detective |

### AWS Shield

O **AWS Shield** protege contra ataques de negação de serviço distribuída (DDoS). O **Shield Standard** é automático e incluído sem custo adicional para todos os clientes da AWS. Ele defende contra os ataques mais comuns das camadas de rede e de transporte em serviços como o Amazon CloudFront e o Amazon Route 53. O **Shield Advanced** é um serviço pago que acrescenta mais detecção e mitigação, visibilidade dos ataques, acesso à AWS Shield Response Team e proteção de custos contra cobranças de escalonamento causadas por um ataque.

### AWS WAF

O **AWS WAF** é um firewall de aplicação web. Você escreve regras, ou usa grupos de regras gerenciados, que inspecionam requisições HTTP e HTTPS e as permitem, bloqueiam ou contam. As regras podem barrar ataques comuns, como SQL injection e cross-site scripting, limitar a taxa de requisições, bloquear bots maliciosos ou filtrar por país. O WAF roda em recursos como distribuições do Amazon CloudFront, Application Load Balancers e APIs do Amazon API Gateway. O Shield barra as enxurradas; o WAF filtra requisições pelo conteúdo.

### Amazon GuardDuty

O **Amazon GuardDuty** é um serviço de detecção de ameaças. Ele analisa fontes de dados como eventos do AWS CloudTrail, VPC Flow Logs e logs de DNS, e usa inteligência de ameaças e aprendizado de máquina para gerar achados. Exemplos são chamadas de API vindas de um IP malicioso conhecido, uma instância conversando com um pool de mineração de criptomoedas, ou credenciais usadas de um local incomum. Você o ativa por Região, sem agentes para instalar nas fontes de dados principais.

### Amazon Inspector

O **Amazon Inspector** é um serviço automatizado de gestão de vulnerabilidades. Ele verifica instâncias do Amazon EC2, imagens de contêiner no Amazon ECR e funções AWS Lambda em busca de vulnerabilidades de software conhecidas e exposições de rede não intencionais, e pontua cada achado. Ele refaz a verificação quando novas vulnerabilidades são publicadas.

### Amazon Macie e Amazon Detective

- O **Amazon Macie** descobre dados sensíveis, como informações pessoais, no Amazon S3, e aponta buckets públicos ou sem criptografia.
- O **Amazon Detective** ajuda a investigar a causa raiz de um achado, montando um grafo de atividades relacionadas.

### AWS Security Hub

O **AWS Security Hub** oferece uma visão da sua postura de segurança em todas as contas. Ele reúne achados do GuardDuty, do Inspector, do Macie e de ferramentas de parceiros em um só lugar, e executa verificações automatizadas contra padrões de segurança e boas práticas. É onde o líder de operações vê juntos os quatro dias da semana ruim.

### Controles em nível de rede

- Os **security groups** são firewalls com estado em instâncias e interfaces de rede, com apenas regras de permissão.
- As **network ACLs** são regras sem estado em sub-redes, com regras de permissão e de negação.
- O **AWS Firewall Manager** aplica regras do WAF, proteções do Shield Advanced e políticas de security group em muitas contas de uma organização.

### Onde buscar ajuda de segurança

- O **AWS Trusted Advisor** inspeciona o seu ambiente e recomenda mudanças para economizar dinheiro, melhorar a disponibilidade e o desempenho, ou ajudar a fechar brechas de segurança, como portas abertas ou um usuário root sem MFA. Todas as verificações exigem o Business Support+ ou superior; o plano Basic recebe um conjunto básico.
- O **AWS Marketplace** lista produtos de segurança de terceiros, como firewalls e proteção de endpoints, que você pode comprar e implantar na AWS.
- A **documentação da AWS**, o **AWS Knowledge Center**, o **AWS Security Center** e o **AWS Security Blog** oferecem orientações oficiais e exemplos.

## Como funciona na prática

O líder de operações escreve o plano como uma única tabela de problemas e controles, seguida das etapas de configuração.

```text
Problema                        Serviço             Ação
Terça: enxurrada de tráfego     Shield Standard     já ativo, automático
                                Shield Advanced     avaliar para dias de venda
                                AWS WAF             regra baseada em taxa no CloudFront
Quarta: chamadas de IPs ruins   GuardDuty           ativar em todas as Regiões em uso
                                IAM                 rotacionar a chave, migrar para uma função
Quinta: biblioteca vulnerável   Inspector           ativar verificação de EC2 e ECR
                                Systems Manager     aplicar patch na próxima janela de mudança
Sexta: visão única              Security Hub        ativar, adicionar GuardDuty e Inspector
```

### Ativando a detecção

Pela CLI, a equipe ativa o GuardDuty na Região principal:

```text
aws guardduty create-detector --enable --region eu-west-1
```

Os achados aparecem no console do GuardDuty com uma severidade, o recurso afetado e uma ação recomendada. O Security Hub então os mostra junto com os achados do Inspector.

### Uma regra de taxa no AWS WAF

A equipe acrescenta uma regra baseada em taxa à ACL web da distribuição do CloudFront: bloquear qualquer endereço IP único que envie mais do que um número definido de requisições em uma janela de cinco minutos. Fãs legítimos estão espalhados por muitos endereços, então passam, enquanto uma única origem barulhenta é bloqueada.

### Respondendo ao achado do GuardDuty

A chave de acesso citada no achado é desativada imediatamente, e o CloudTrail é verificado em busca de cada chamada feita com ela. O script que usava a chave passa para uma função do IAM, então não sobra nenhuma chave de longo prazo para ser roubada.

## Armadilhas comuns

- **Escolher o WAF para um DDoS volumétrico.** O Shield cuida do DDoS; o WAF filtra requisições pelo conteúdo e pela taxa. Eles trabalham juntos.
- **Confundir GuardDuty com Inspector.** O GuardDuty detecta ameaças ativas a partir de logs. O Inspector encontra vulnerabilidades de software e exposição.
- **Achar que o Shield Standard custa extra.** Ele é automático e incluído para todos os clientes. O Shield Advanced é o plano pago.
- **Usar o Macie para vulnerabilidades.** O Macie encontra dados sensíveis no S3; o Inspector encontra vulnerabilidades.
- **Ativar um serviço em apenas uma Região.** O GuardDuty e o Security Hub são regionais; ative-os onde você roda as cargas de trabalho.

## Foco do exame

- Associe uma ameaça ao serviço certo: DDoS ao Shield, filtragem de requisições ao WAF, detecção de ameaças ao GuardDuty, vulnerabilidades ao Inspector.
- Conheça a diferença entre Shield Standard e Shield Advanced.
- Reconheça o Security Hub como a visão central dos achados e das verificações de postura.
- Identifique onde encontrar informações de segurança: Trusted Advisor, Knowledge Center, Security Center, documentação, Marketplace.
- Posicione security groups e network ACLs como controles em nível de rede.

## Resumo

- O Shield protege contra DDoS; o Standard é gratuito e automático, o Advanced acrescenta ajuda de resposta e proteção de custos.
- O WAF filtra requisições web com regras no CloudFront, nos balanceadores de carga e no API Gateway.
- O GuardDuty detecta ameaças a partir de logs; o Inspector encontra vulnerabilidades; o Macie encontra dados sensíveis.
- O Security Hub reúne achados e verifica a postura contra padrões.
- O Trusted Advisor, a documentação da AWS e o Marketplace são os principais lugares para ajuda e produtos de segurança.
