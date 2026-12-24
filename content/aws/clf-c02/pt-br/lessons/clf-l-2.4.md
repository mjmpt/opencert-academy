---
id: clf-l-2.4
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-2.4]
lang: pt-br
title: "Serviços de segurança: Shield, WAF, GuardDuty, Inspector, Security Hub e onde buscar ajuda"
summary: "Qual serviço bloqueia ataques, detecta ameaças, encontra vulnerabilidades ou dados sensíveis, como controles de rede se encaixam e onde encontrar orientação e produtos de segurança."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/waf/latest/developerguide/shield-chapter.html
    title: "AWS Shield (AWS documentation)"
    checked: 2026-11-24
    expect: ["DDoS"]
  - url: https://docs.aws.amazon.com/waf/latest/developerguide/waf-chapter.html
    title: "AWS WAF (AWS documentation)"
    checked: 2026-11-24
    expect: ["web application firewall"]
  - url: https://docs.aws.amazon.com/guardduty/latest/ug/what-is-guardduty.html
    title: "What is Amazon GuardDuty? (AWS documentation)"
    checked: 2026-11-24
    expect: ["threat detection"]
  - url: https://docs.aws.amazon.com/inspector/latest/user/what-is-inspector.html
    title: "What is Amazon Inspector? (AWS documentation)"
    checked: 2026-11-24
    expect: ["vulnerability", "Amazon EC2 instances", "container images in Amazon ECR", "Lambda functions"]
  - url: https://docs.aws.amazon.com/securityhub/latest/userguide/what-is-securityhub.html
    title: "What is AWS Security Hub? (AWS documentation)"
    checked: 2026-11-24
    expect: ["security posture"]
  - url: https://docs.aws.amazon.com/awssupport/latest/user/trusted-advisor.html
    title: "AWS Trusted Advisor (AWS Support User Guide)"
    checked: 2026-11-24
    expect: ["close security gaps"]
  - url: https://docs.aws.amazon.com/securityhub/latest/userguide/what-are-securityhub-services.html
    title: "What are Security Hub and Security Hub CSPM?"
    checked: 2026-12-24
    expect: ["Security Hub CSPM", "Security Hub", "GuardDuty", "Inspector"]
  - url: https://docs.aws.amazon.com/macie/latest/user/what-is-macie.html
    title: "What is Amazon Macie?"
    checked: 2026-12-24
    expect: ["sensitive data", "Amazon S3"]
  - url: https://docs.aws.amazon.com/aws-certification/latest/cloud-practitioner-02/clf-02-revisions.html
    title: "CLF-C02 exam guide revisions"
    checked: 2026-12-24
    expect: ["1.3", "October 29, 2026"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Plano de resposta a uma semana ruim
Uma vendedora de ingressos online tem uma semana ruim. Na terça-feira, uma enxurrada de tráfego atinge o site durante uma grande venda de ingressos de show. Na quarta-feira, os logs mostram chamadas de API vindas de uma faixa de IPs conhecida por ataques, usando uma chave de acesso que deveria ser usada apenas a partir do escritório. Na quinta-feira, uma varredura aponta uma biblioteca desatualizada com uma vulnerabilidade conhecida em duas instâncias EC2. Na sexta-feira, o CISO pede ao líder de operações um plano: qual serviço da AWS resolve cada problema, como a equipe vê todos os achados em um só lugar e onde buscar ajuda na próxima vez.
:::

## Como os serviços de segurança da AWS se organizam da proteção de borda à visibilidade central

```oca-walkthrough
{
  "id": "clf-l-2-4-security-pipeline",
  "mode": "flow",
  "platform": "AWS Layered Security Architecture",
  "title": "Associar DDoS, ataques web, ameaças ativas e CVEs aos serviços de segurança da AWS",
  "caption": "Shield absorve ataques DDoS, WAF filtra HTTP malicioso, GuardDuty detecta ameaças ativas em logs, Inspector verifica vulnerabilidades de software e Security Hub agrega os achados.",
  "trademark": "Diagrama original da OpenCert Academy baseado na documentação da AWS. Amazon Web Services e AWS são marcas comerciais da Amazon.com, Inc. ou de suas afiliadas. OpenCert Academy não é afiliada nem endossada pela Amazon Web Services.",
  "nodes": [
    {
      "id": "sh",
      "role": "Defesa contra DDoS",
      "label": "AWS Shield"
    },
    {
      "id": "waf",
      "role": "Filtro HTTP da camada 7",
      "label": "AWS WAF"
    },
    {
      "id": "gd",
      "role": "Detecção de ameaças",
      "label": "Amazon GuardDuty"
    },
    {
      "id": "insp",
      "role": "Verificação de CVEs",
      "label": "Amazon Inspector"
    },
    {
      "id": "hub",
      "role": "Visão centralizada",
      "label": "AWS Security Hub"
    }
  ],
  "edges": [
    {
      "from": "sh",
      "to": "waf",
      "label": "tráfego L3/L4 limpo"
    },
    {
      "from": "waf",
      "to": "gd",
      "label": "logs de execução"
    },
    {
      "from": "gd",
      "to": "hub",
      "label": "achados de ameaça"
    },
    {
      "from": "insp",
      "to": "hub",
      "label": "achados de CVE"
    }
  ],
  "steps": [
    {
      "label": "1. Absorver ataques volumétricos DDoS na borda (AWS Shield)",
      "note": "Shield Standard é automático e gratuito em todas as contas AWS (proteção L3/L4 em CloudFront e Route 53). Shield Advanced, pago, adiciona mitigação aprimorada, acesso à Shield Response Team (SRT) e proteção de custos relacionados a DDoS.",
      "activeNodes": [
        "sh"
      ],
      "states": {
        "sh": "DDoS mitigado"
      },
      "badge": "Shield interrompe floods; WAF inspeciona conteúdo HTTP"
    },
    {
      "label": "2. Filtrar solicitações HTTP maliciosas e bots (AWS WAF)",
      "note": "Anexado ao CloudFront, Application Load Balancer ou API Gateway, o WAF bloqueia SQL injection, XSS, bots maliciosos, tráfego por geolocalização e scraping de alta taxa.",
      "activeNodes": [
        "sh",
        "waf"
      ],
      "activeEdge": "sh->waf",
      "states": {
        "waf": "Regras de SQLi e taxa"
      },
      "badge": "Use AWS Firewall Manager para aplicar regras WAF e Shield em AWS Organizations"
    },
    {
      "label": "3. Detectar comprometimentos ativos em logs (Amazon GuardDuty)",
      "note": "GuardDuty analisa CloudTrail, VPC Flow Logs e logs DNS com inteligência de ameaças e machine learning, sem agentes, para sinalizar chaves comprometidas, mineração de criptomoedas ou IPs maliciosos.",
      "activeNodes": [
        "gd"
      ],
      "states": {
        "gd": "Chave roubada sinalizada"
      },
      "badge": "Serviço regional: habilite GuardDuty em cada Região ativa"
    },
    {
      "label": "4. Verificar CVEs em EC2, imagens ECR e Lambda (Amazon Inspector)",
      "note": "Inspector verifica continuamente instâncias EC2, imagens de contêiner ECR e funções Lambda em busca de vulnerabilidades conhecidas e exposição de rede não intencional, e volta a verificar quando novos CVEs são publicados.",
      "activeNodes": [
        "insp"
      ],
      "states": {
        "insp": "CVE em biblioteca desatualizada"
      },
      "badge": "Para descobrir dados pessoais sensíveis em S3, combine com Amazon Macie"
    },
    {
      "label": "5. Agregar achados e postura de segurança (AWS Security Hub)",
      "note": "Security Hub reúne achados de GuardDuty, Inspector, Macie e parceiros em um painel entre contas, comparando-os com padrões de segurança. Amazon Detective ajuda a investigar causas.",
      "activeNodes": [
        "gd",
        "insp",
        "hub"
      ],
      "activeEdge": "insp->hub",
      "states": {
        "hub": "Visão unificada da postura"
      },
      "badge": "Transforma alertas dispersos em uma fila priorizada de ações"
    }
  ]
}
```

### Serviços de segurança e orientação da AWS

#### Proteger, detectar, encontrar e responder

Os serviços de segurança da AWS se dividem em alguns grupos. Aprender primeiro o grupo facilita identificar a resposta certa.

| Grupo | Pergunta | Serviços |
|---|---|---|
| **Proteger** | Como bloqueamos os ataques antes que cheguem à aplicação? | AWS Shield, AWS WAF, AWS Firewall Manager, security groups, network ACLs |
| **Detectar** | Algo suspeito está acontecendo agora? | Amazon GuardDuty |
| **Encontrar fraquezas** | O que no nosso ambiente está vulnerável ou exposto? | Amazon Inspector, Amazon Macie, AWS Trusted Advisor |
| **Agregar** | Onde vemos tudo junto? | AWS Security Hub |
| **Investigar** | O que causou este achado? | Amazon Detective |

#### AWS Shield

O **AWS Shield** protege contra ataques de negação de serviço distribuída (DDoS). O **Shield Standard** é automático e incluído sem custo adicional para todos os clientes da AWS. Ele defende contra os ataques mais comuns das camadas de rede e de transporte em serviços como o Amazon CloudFront e o Amazon Route 53. O **Shield Advanced** é um serviço pago que acrescenta mais detecção e mitigação, visibilidade dos ataques, acesso à AWS Shield Response Team e proteção de custos contra cobranças de escalonamento causadas por um ataque.

#### AWS WAF

O **AWS WAF** é um firewall de aplicação web. Você escreve regras, ou usa grupos de regras gerenciados, que inspecionam requisições HTTP e HTTPS e as permitem, bloqueiam ou contam. As regras podem barrar ataques comuns, como SQL injection e cross-site scripting, limitar a taxa de requisições, bloquear bots maliciosos ou filtrar por país. O WAF roda em recursos como distribuições do Amazon CloudFront, Application Load Balancers e APIs do Amazon API Gateway. O Shield barra as enxurradas; o WAF filtra requisições pelo conteúdo.

#### Amazon GuardDuty

O **Amazon GuardDuty** é um serviço de detecção de ameaças. Ele analisa fontes de dados como eventos do AWS CloudTrail, VPC Flow Logs e logs de DNS, e usa inteligência de ameaças e aprendizado de máquina para gerar achados. Exemplos são chamadas de API vindas de um IP malicioso conhecido, uma instância conversando com um pool de mineração de criptomoedas, ou credenciais usadas de um local incomum. Você o ativa por Região, sem agentes para instalar nas fontes de dados principais.

#### Amazon Inspector

O **Amazon Inspector** é um serviço automatizado de gestão de vulnerabilidades. Ele verifica instâncias do Amazon EC2, imagens de contêiner no Amazon ECR e funções AWS Lambda em busca de vulnerabilidades de software conhecidas e exposições de rede não intencionais, e pontua cada achado. Ele refaz a verificação quando novas vulnerabilidades são publicadas.

#### Amazon Macie e Amazon Detective

- O **Amazon Macie** descobre dados sensíveis, como informações pessoais, no Amazon S3, e aponta buckets públicos ou sem criptografia.
- O **Amazon Detective** ajuda a investigar a causa raiz de um achado, montando um grafo de atividades relacionadas.

#### AWS Security Hub

O **AWS Security Hub** oferece uma visão da sua postura de segurança em todas as contas. Ele reúne achados do GuardDuty, do Inspector, do Macie e de ferramentas de parceiros em um só lugar, e executa verificações automatizadas contra padrões de segurança e boas práticas. É onde o líder de operações vê juntos os quatro dias da semana ruim.

#### Controles em nível de rede

- Os **security groups** são firewalls com estado em instâncias e interfaces de rede, com apenas regras de permissão.
- As **network ACLs** são regras sem estado em sub-redes, com regras de permissão e de negação.
- O **AWS Firewall Manager** aplica regras do WAF, proteções do Shield Advanced e políticas de security group em muitas contas de uma organização.

#### Onde buscar ajuda de segurança

- O **AWS Trusted Advisor** inspeciona o seu ambiente e recomenda mudanças para economizar dinheiro, melhorar a disponibilidade e o desempenho, ou ajudar a fechar brechas de segurança, como portas abertas ou um usuário root sem MFA. Todas as verificações exigem o Business Support+ ou superior; o plano Basic recebe um conjunto básico.
- O **AWS Marketplace** lista produtos de segurança de terceiros, como firewalls e proteção de endpoints, que você pode comprar e implantar na AWS.
- A **documentação da AWS**, o **AWS Knowledge Center**, o **AWS Security Center** e o **AWS Security Blog** oferecem orientações oficiais e exemplos.

## Matriz de referência rápida de serviços de segurança e orientação da AWS

| Necessidade de segurança | Serviço AWS | Palavra-chave para a prova |
|---|---|---|
| **Proteção contra DDoS** | **AWS Shield** (Standard gratuito e automático; Advanced pago, com SRT e proteção de custos) | Flood DDoS, L3/L4, Shield Response Team |
| **Filtragem de solicitações web** | **AWS WAF** (CloudFront, ALB, API Gateway) | SQL injection, XSS, bloqueio por taxa e controle de bots |
| **Regras de firewall em várias contas** | **AWS Firewall Manager** | Gerenciar WAF, Shield Advanced e Security Groups em AWS Organizations |
| **Detecção de ameaças ativas** | **Amazon GuardDuty** | Analisa CloudTrail, VPC Flow Logs e DNS com machine learning e inteligência de ameaças |
| **Verificação de vulnerabilidades** | **Amazon Inspector** | CVEs e exposição de rede em EC2, ECR e Lambda |
| **Descoberta de dados sensíveis no S3** | **Amazon Macie** | Localiza dados pessoais e cartões e identifica buckets expostos no Amazon S3 |
| **Investigação de causa raiz** | **Amazon Detective** | Visualiza atividade para investigar por que um achado ocorreu |
| **Achados e postura centralizados** | **AWS Security Hub** | Agrega achados de GuardDuty, Inspector e Macie e verifica padrões |
| **Firewalls de instância e sub-rede** | **Security Groups** (stateful, somente allow) e **Network ACLs** (stateless, allow e deny) | Controles de rede da VPC |
| **Orientação e ferramentas de terceiros** | **AWS Trusted Advisor**, **AWS Marketplace**, Knowledge Center, Security Center e documentação | Fechar portas abertas, ativar MFA do root e obter produtos parceiros |

Habilite GuardDuty na Região ativa somente quando houver autorização e uma janela aprovada. O comando de exemplo abaixo é uma solicitação de criação; no laboratório use apenas conta de treinamento e autorização explícita.

```bash
aws guardduty create-detector --enable --region eu-west-1
```



O líder de operações escreve o plano como uma única tabela de problemas e controles, seguida das etapas de configuração.


### Ativando a detecção

Pela CLI, a equipe ativa o GuardDuty na Região principal:


Os achados aparecem no console do GuardDuty com uma severidade, o recurso afetado e uma ação recomendada. O Security Hub então os mostra junto com os achados do Inspector.

### Uma regra de taxa no AWS WAF

A equipe acrescenta uma regra baseada em taxa à ACL web da distribuição do CloudFront: bloquear qualquer endereço IP único que envie mais do que um número definido de requisições em uma janela de cinco minutos. Fãs legítimos estão espalhados por muitos endereços, então passam, enquanto uma única origem barulhenta é bloqueada.

### Respondendo ao achado do GuardDuty

A chave de acesso citada no achado é desativada imediatamente, e o CloudTrail é verificado em busca de cada chamada feita com ela. O script que usava a chave passa para uma função do IAM, então não sobra nenhuma chave de longo prazo para ser roubada.

:::predict Preveja antes de conferir: um engenheiro quer encontrar automaticamente bibliotecas desatualizadas com CVEs conhecidos em EC2 e imagens ECR e detectar números de Social Security expostos em buckets Amazon S3. Quais dois serviços distintos resolvem essas tarefas?
**1. Amazon Inspector** verifica vulnerabilidades em EC2 e imagens ECR. **2. Amazon Macie** ajuda a descobrir dados sensíveis no Amazon S3.
:::

:::warning Armadilhas comuns

- **Escolher o WAF para um DDoS volumétrico.** O Shield cuida do DDoS; o WAF filtra requisições pelo conteúdo e pela taxa. Eles trabalham juntos.
- **Confundir GuardDuty com Inspector.** O GuardDuty detecta ameaças ativas a partir de logs. O Inspector encontra vulnerabilidades de software e exposição.
- **Achar que o Shield Standard custa extra.** Ele é automático e incluído para todos os clientes. O Shield Advanced é o plano pago.
- **Usar o Macie para vulnerabilidades.** O Macie encontra dados sensíveis no S3; o Inspector encontra vulnerabilidades.
- **Ativar um serviço em apenas uma Região.** O GuardDuty e o Security Hub são regionais; ative-os onde você roda as cargas de trabalho.
:::

:::exam-lens Pontos de verificação do CLF-C02

- Associe uma ameaça ao serviço certo: DDoS ao Shield, filtragem de requisições ao WAF, detecção de ameaças ao GuardDuty, vulnerabilidades ao Inspector.
- Conheça a diferença entre Shield Standard e Shield Advanced.
- Reconheça o Security Hub como a visão central dos achados e das verificações de postura.
- Identifique onde encontrar informações de segurança: Trusted Advisor, Knowledge Center, Security Center, documentação, Marketplace.
- Posicione security groups e network ACLs como controles em nível de rede.
:::

## Resumo

- O Shield protege contra DDoS; o Standard é gratuito e automático, o Advanced acrescenta ajuda de resposta e proteção de custos.
- O WAF filtra requisições web com regras no CloudFront, nos balanceadores de carga e no API Gateway.
- O GuardDuty detecta ameaças a partir de logs; o Inspector encontra vulnerabilidades; o Macie encontra dados sensíveis.
- O Security Hub reúne achados e verifica a postura contra padrões.
- O Trusted Advisor, a documentação da AWS e o Marketplace são os principais lugares para ajuda e produtos de segurança.

## Triar o incidente pela pergunta que a evidência precisa responder

Para o pico de tráfego de terça-feira, separe proteção de disponibilidade de regras para solicitações web. AWS Shield Standard oferece proteção automática contra DDoS; AWS WAF é uma web ACL configurável que pode avaliar características de solicitações HTTP e HTTPS e aplicar regras allow, block, count ou por taxa. Uma regra WAF não substitui mitigação DDoS de rede e transporte. Se o requisito mencionar um recurso pago do Shield Advanced ou uma equipe de resposta, confira contrato e elegibilidade do recurso em vez de presumir que estão incluídos no Standard. A evidência deve identificar o recurso protegido, a cobertura do serviço e o registro relevante. Não faça um flood de teste em produção.

O alerta de credencial vazada de quarta-feira é um chamado de detecção e resposta. Amazon GuardDuty analisa sinais de segurança e gera achados sobre atividade suspeita; ele não corrige a aplicação nem prova automaticamente qual funcionário era dono de uma chave. Preserve ID do achado, conta, Região, principal ou recurso afetado, primeiro horário observado e severidade. Siga o processo de resposta aprovado para identificar o principal e conter o acesso. Não copie credenciais para o chamado nem reproduza atividade suspeita. Se a pergunta for sobre um pacote com vulnerabilidade conhecida, Amazon Inspector é o verificador mais adequado.

O relatório de biblioteca desatualizada de quinta-feira também aponta para Inspector. Ele descobre continuamente instâncias EC2, imagens de contêiner ECR e funções Lambda compatíveis e informa vulnerabilidades e exposição de rede não intencional. Confirme se o ativo está no escopo, identifique pacote e responsável pela correção e verifique o achado depois de um patch aprovado. Inspector não é detector de ameaças baseado em logs; “nenhum achado” não prova que todos os pacotes, ativos não compatíveis ou dependências foram avaliados.

A pergunta de privacidade sobre identificadores de clientes no S3 aponta para Amazon Macie. Macie ajuda a descobrir dados sensíveis em S3 e avalia postura de segurança e acesso dos buckets. O responsável pelos dados precisa avaliar objeto, uso esperado e caminho de acesso. Classificar dados sensíveis não é o mesmo que verificar vulnerabilidades ou bloquear solicitações. Em treinamento, use um achado fictício, sem copiar dados reais, com nome de bucket, Região, horário da descoberta e proprietário.

AWS Security Hub e AWS Security Hub CSPM têm funções relacionadas, mas distintas na documentação atual. Security Hub oferece uma experiência unificada para priorizar e responder a achados; Security Hub CSPM avalia postura contra padrões e boas práticas. Achados de GuardDuty e Inspector podem chegar à experiência mais ampla do Security Hub. Um chamado operacional deve nomear o serviço ou recurso exato que produziu o achado. Uma visão central não substitui o serviço que detectou ameaça, verificou software ou avaliou configuração.

Um registro curto de triagem diz o que ocorreu, qual serviço oferece a primeira evidência, o que essa evidência confirma e o que não confirma. Para DDoS, registre recurso e disponibilidade antes de escolher evidência de Shield ou WAF. Para anomalia IAM, preserve contexto do GuardDuty e atividade de CloudTrail. Para CVE, examine ativo e pacote no Inspector. Para dados sensíveis em S3, encaminhe o achado do Macie ao responsável pelos dados. Security Hub pode priorizar registros em conjunto; Trusted Advisor oferece recomendações de conta e AWS Marketplace lista produtos parceiros. Nenhum substitui a investigação do achado primário.

Mantenha esta aula voltada à defesa e à escolha de serviços. A resposta correta a um alerta é preservar evidência autorizada, seguir o plano de incidente e obter aprovação do responsável antes de conter um recurso. Um exemplo de treinamento não precisa incluir tráfego de ataque, exploit, coleta de credenciais ou sondagem de endpoint real. Um achado nomeado, trecho de log inofensivo e estado antes/depois bastam para ensinar a seleção de serviço e responsabilidade.
