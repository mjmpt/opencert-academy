---
id: saa-l-1.2c
exam: saa-c03
lang: pt-br
title: "Serviços de detecção de ameaças e governança: GuardDuty, Macie, Inspector, Security Hub, Config e CloudTrail"
summary: "Escolha os serviços de segurança da AWS que detectam ameaças, encontram dados sensíveis, verificam vulnerabilidades e registram atividades."
---

## Cenário

Uma empresa de logística recebe um alerta de um cliente: uma instância EC2 na conta dela está se conectando a um pool conhecido de mineração de criptomoedas. Ninguém percebeu por uma semana. O líder de segurança também descobre que um bucket do S3 guarda planilhas de clientes com números de documentos nacionais, que várias AMIs rodam pacotes vulneráveis e que ninguém consegue dizer qual pessoa excluiu um grupo de segurança no mês passado. A equipe tem orçamento para serviços gerenciados, não para construir um pipeline de detecção.

## O que você precisa saber

O exame descreve muitos serviços de segurança por caso de uso. Uma forma confiável de separá-los é perguntar qual pergunta cada um responde.

| Pergunta | Serviço |
|---|---|
| Alguém está atacando ou usando indevidamente minha conta ou minhas cargas de trabalho agora? | Amazon GuardDuty |
| Onde estão os dados sensíveis armazenados no S3? | Amazon Macie |
| Minhas instâncias, imagens de contêiner e funções Lambda são vulneráveis? | Amazon Inspector |
| Qual é a postura de segurança combinada entre contas e serviços? | AWS Security Hub |
| Quem chamou qual API, de onde e quando? | AWS CloudTrail |
| Qual é a configuração dos meus recursos e ela se desviou das regras? | AWS Config |
| O que causou um achado e até onde ele se espalhou? | Amazon Detective |

### Amazon GuardDuty

O GuardDuty é um serviço gerenciado de detecção de ameaças. Ele analisa eventos de gerenciamento e de dados do CloudTrail, logs de fluxo da VPC, logs de consultas DNS e, com planos de proteção opcionais, eventos de dados do S3, logs de auditoria do EKS e atividade em tempo de execução, atividade de login do RDS, atividade de rede do Lambda e malware em volumes EBS ou objetos do S3. Ele usa feeds de inteligência de ameaças e aprendizado de máquina, e produz achados com gravidade. Você não instala agentes para as fontes de dados básicas e não precisa ativar os logs manualmente. Em uma organização, uma conta de administrador delegado pode ativar o GuardDuty para todas as contas-membro. Os achados podem disparar regras do EventBridge que invocam o Lambda ou o Systems Manager para isolar uma instância.

### Amazon Macie

O Macie descobre e protege dados sensíveis no Amazon S3. Ele faz o inventário dos buckets, sinaliza os públicos ou sem criptografia, e executa trabalhos de descoberta que usam identificadores de dados gerenciados (por exemplo, números de cartão de crédito e documentos nacionais) e identificadores personalizados. Os resultados são achados enviados ao Security Hub e ao EventBridge. Use o Macie quando o requisito for "encontrar informações pessoais identificáveis no S3".

### Amazon Inspector

O Inspector verifica vulnerabilidades de software e exposições de rede não intencionais em instâncias do Amazon EC2, em imagens de contêiner no Amazon ECR e em funções do AWS Lambda. Ele roda continuamente e faz nova verificação quando uma nova vulnerabilidade é publicada ou quando a carga de trabalho muda. Os achados incluem uma pontuação de risco baseada na explorabilidade e na exposição. A verificação de instâncias EC2 usa o agente do Systems Manager, ou um método sem agente para instâncias que não o têm.

### AWS Security Hub

O Security Hub reúne achados do GuardDuty, do Inspector, do Macie, do Firewall Manager, do IAM Access Analyzer e de produtos de parceiros, normaliza tudo em um formato padrão e executa verificações automáticas contra padrões como o AWS Foundational Security Best Practices e o CIS AWS Foundations Benchmark. Ele fornece uma pontuação e um único lugar para ver as tendências entre contas e Regiões.

### AWS CloudTrail

O CloudTrail registra chamadas de API e ações do console como eventos. Os **eventos de gerenciamento** (plano de controle, por exemplo `CreateBucket`) são registrados por padrão no histórico de eventos de 90 dias. Os **eventos de dados** (por exemplo, `GetObject` no S3 e `Invoke` no Lambda) têm custo extra e precisam ser ativados. Uma **trilha** (trail) entrega os eventos ao S3, opcionalmente ao CloudWatch Logs, e pode cobrir todas as Regiões e a organização inteira. Ative a validação dos arquivos de log para detectar adulteração, criptografe com o KMS e envie os logs para uma conta separada de arquivamento, com acesso restrito. O CloudTrail Lake oferece consultas SQL sobre os eventos.

### AWS Config

O Config registra as alterações de configuração dos recursos compatíveis e mantém um histórico. **Regras do Config** avaliam os recursos contra as configurações desejadas (por exemplo, "buckets do S3 devem ter criptografia ativada" ou "grupos de segurança não podem permitir 0.0.0.0/0 na porta 22"). **Ações de remediação** usam documentos de Automação do Systems Manager para corrigir a não conformidade. Os **pacotes de conformidade** agrupam regras. Os agregadores coletam dados de muitas contas.

### Outros serviços da mesma família

- **Amazon Detective** monta um grafo a partir do CloudTrail, dos logs de fluxo da VPC e dos achados do GuardDuty para investigar a causa raiz.
- **IAM Access Analyzer** encontra recursos compartilhados fora da sua zona de confiança e acessos não utilizados.
- **AWS Systems Manager Patch Manager** aplica patches. O Inspector encontra a vulnerabilidade, e o Patch Manager a corrige.
- **Amazon Security Lake** centraliza dados de segurança em um formato padrão (OCSF) na sua conta.

## Como funciona na prática

Plano de resposta para o incidente de mineração, montado com serviços gerenciados:

1. Ative o GuardDuty em todas as contas e Regiões pelo administrador delegado da organização. Achados como `CryptoCurrency:EC2/BitcoinTool.B!DNS` aparecem no console.
2. Crie uma regra do EventBridge que corresponda aos achados de alta gravidade do GuardDuty.
3. Aponte a regra para uma função Lambda (ou para uma automação do SSM) que troca o grupo de segurança da instância por um grupo de isolamento, cria snapshots dos volumes e marca a instância com tags.
4. Ative o Macie no bucket com as planilhas e execute um trabalho de descoberta. Corrija o bucket com criptografia e uma política mais restrita.
5. Ative o Inspector para EC2 e ECR. Use os achados para priorizar os patches e construa uma nova AMI de referência (golden AMI).
6. Verifique o histórico de eventos do CloudTrail em busca de `DeleteSecurityGroup` e leia `userIdentity` para descobrir quem fez isso.
7. Use o Config para ver como era o grupo de segurança antes da alteração e adicione uma regra para alertar sobre SSH aberto.

Um padrão de evento do EventBridge para achados do GuardDuty com gravidade 7 ou superior:

```json
{
  "source": ["aws.guardduty"],
  "detail-type": ["GuardDuty Finding"],
  "detail": { "severity": [{ "numeric": [">=", 7] }] }
}
```

Consulte um evento pela CLI:

```bash
aws cloudtrail lookup-events \
  --lookup-attributes AttributeKey=EventName,AttributeValue=DeleteSecurityGroup \
  --max-results 5
```

## Armadilhas comuns

- **Usar o GuardDuty para encontrar dados sensíveis.** Isso é trabalho do Macie. O GuardDuty encontra ameaças.
- **Esperar que o CloudTrail gere alertas.** Ele registra. Combine-o com filtros de métricas do CloudWatch, com o EventBridge ou com o GuardDuty.
- **Deixar os eventos de dados desativados.** Os eventos de gerenciamento não mostram quem leu um objeto do S3.
- **Manter as trilhas na mesma conta que os atacantes podem acessar.** Envie os logs para uma conta de arquivamento bloqueada.
- **Confundir o Config com o CloudTrail.** O CloudTrail mostra quem fez o quê. O Config mostra como o recurso está e se ele está em conformidade.
- **Ativar os serviços em uma única Região.** As ameaças também aparecem em Regiões não usadas.

## Foco do exame

- Associe um requisito ao GuardDuty, Macie, Inspector, Security Hub, Detective, Config ou CloudTrail.
- Projete a remediação automática com EventBridge, Lambda e Systems Manager.
- Centralize logs e achados entre contas com recursos em nível de organização.
- Proteja os logs de auditoria com validação, criptografia com KMS e uma conta separada.
- Escolha regras do Config para desvios de conformidade e o CloudTrail para a auditoria de APIs.

## Resumo

- O GuardDuty detecta ameaças a partir de logs e feeds, o Macie encontra dados sensíveis no S3 e o Inspector encontra vulnerabilidades.
- O Security Hub agrega achados e verifica padrões. O Detective ajuda na investigação.
- O CloudTrail registra a atividade de API. Os eventos de gerenciamento ficam ativos por padrão no histórico de eventos, e os eventos de dados precisam ser ativados.
- O Config acompanha o estado dos recursos e avalia regras, com remediação opcional.
- O EventBridge conecta os achados a respostas automáticas.
- Ative os serviços em todas as contas e Regiões pela organização.
