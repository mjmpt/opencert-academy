---
id: clf-l-2.2
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-2.2]
lang: pt-br
title: "Segurança, governança e conformidade: Artifact, criptografia, CloudTrail e Config"
summary: "Onde encontrar relatórios de conformidade da AWS, como criptografar dados em trânsito e em repouso com AWS KMS e quais serviços registram atividade, configuração e evidências de auditoria."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/artifact/latest/ug/what-is-aws-artifact.html
    title: "What is AWS Artifact? (AWS documentation)"
    checked: 2026-11-24
    expect: ["on-demand downloads of aws security and compliance documents"]
  - url: https://docs.aws.amazon.com/kms/latest/developerguide/overview.html
    title: "AWS Key Management Service (AWS documentation)"
    checked: 2026-11-24
    expect: ["create and control the keys used to encrypt and sign your data"]
  - url: https://docs.aws.amazon.com/awscloudtrail/latest/userguide/cloudtrail-user-guide.html
    title: "What Is AWS CloudTrail? (AWS documentation)"
    checked: 2026-11-24
    expect: ["auditing"]
  - url: https://docs.aws.amazon.com/config/latest/developerguide/WhatIsConfig.html
    title: "What Is AWS Config? (AWS documentation)"
    checked: 2026-11-24
    expect: ["configuration"]
  - url: https://docs.aws.amazon.com/audit-manager/latest/userguide/what-is.html
    title: "What is AWS Audit Manager? (AWS documentation)"
    checked: 2026-11-24
    expect: ["evidence"]
  - url: https://docs.aws.amazon.com/awscloudtrail/latest/userguide/view-cloudtrail-events.html
    title: "Working with CloudTrail event history"
    checked: 2026-12-24
    expect: ["past 90 days", "management events", "data events"]
  - url: https://docs.aws.amazon.com/config/latest/developerguide/config-concepts.html
    title: "AWS Config terminology and concepts"
    checked: 2026-12-24
    expect: ["configuration history", "AWS Config rule", "COMPLIANT"]
  - url: https://docs.aws.amazon.com/kms/latest/developerguide/data-protection.html
    title: "Data protection in AWS KMS"
    checked: 2026-12-24
    expect: ["Encryption at rest", "Encryption in transit"]
  - url: https://docs.aws.amazon.com/aws-certification/latest/cloud-practitioner-02/clf-02-revisions.html
    title: "CLF-C02 exam guide revisions"
    checked: 2026-12-24
    expect: ["1.3", "October 29, 2026"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/cloudtrail/lookup-events.html
    title: "lookup-events (AWS CLI command reference)"
    checked: 2026-12-24
    expect: ["within the last 90 days", "--lookup-attributes", "--region"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/configservice/get-resource-config-history.html
    title: "get-resource-config-history (AWS CLI command reference)"
    checked: 2026-12-24
    expect: ["--resource-type", "--resource-id", "configurationItems"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Lista anual de verificação PCI DSS
Uma empresa de pagamentos se prepara para a avaliação anual de PCI DSS. O avaliador envia uma lista com três itens. Primeiro, a prova de que a própria AWS atende ao PCI DSS para a infraestrutura que a empresa usa. Segundo, a prova de que os dados de cartão armazenados estão criptografados e de que a empresa controla as chaves. Terceiro, o registro de quem alterou o security group na frente da API de pagamentos no dia 14 do mês passado, e como o grupo estava antes e depois. O gerente de conformidade encaminha a lista para a equipe de nuvem com uma nota: "Me diga qual serviço da AWS me dá cada resposta, e configure tudo para que o próximo ano leve uma tarde."
:::

## Associar conformidade, criptografia e auditoria às perguntas exatas

### Documentos de conformidade: AWS Artifact

O **AWS Artifact** oferece downloads sob demanda de documentos de segurança e conformidade da AWS, como certificações ISO, atestados de PCI DSS e relatórios SOC. São relatórios de auditores independentes sobre os controles que a AWS mantém. O Artifact também é onde você revisa e aceita acordos com a AWS para sua conta ou organização, por exemplo um adendo de associado de negócios para dados de saúde. O acesso é pelo console e é gratuito.

O Artifact comprova o que a **AWS** é responsável. Ele não comprova que a sua própria configuração está em conformidade. Você demonstra o seu lado com suas próprias evidências, que é o modelo de responsabilidade compartilhada de novo.

### Programas de conformidade variam por serviço

A AWS participa de muitos programas de conformidade, e cada programa lista os serviços no escopo. Antes de colocar dados regulados em um serviço, confirme que o serviço está listado para aquele programa. Um serviço adequado para dados gerais pode ainda não estar no escopo de um framework específico na sua Região.

### Criptografia em trânsito e em repouso

- **Em trânsito**: os dados que trafegam entre clientes e endpoints da AWS usam TLS. Você também usa TLS entre os seus próprios componentes, por exemplo da aplicação até o banco de dados.
- **Em repouso**: a maioria dos serviços de armazenamento e banco de dados da AWS pode criptografar os dados no disco. Muitos agora fazem isso por padrão. O Amazon S3, por exemplo, criptografa novos objetos por padrão.

### AWS Key Management Service

O **AWS KMS** permite criar e controlar as chaves usadas para criptografar e assinar seus dados. As chaves são protegidas por módulos de segurança de hardware e nunca saem do KMS em texto puro. Outros serviços, como Amazon S3, Amazon EBS e Amazon RDS, chamam o KMS para proteger suas chaves de dados.

| Tipo de chave | Quem gerencia | Uso típico |
|---|---|---|
| **Chaves pertencentes à AWS** | AWS, usadas em muitas contas | Criptografia padrão quando você não precisa ver nem gerenciar a chave |
| **Chaves gerenciadas pela AWS** | AWS, na sua conta, para um serviço | Criptografia com uma chave que você pode ver na sua conta e auditar |
| **Chaves gerenciadas pelo cliente** | Você | Sua própria política de chave, configurações de rotação e a opção de desativar a chave |

Uma **política de chave** decide quem pode usar e gerenciar cada chave. Para o avaliador, as chaves gerenciadas pelo cliente mostram que a empresa controla o acesso às chaves dos dados de cartão, e cada uso de chave é registrado no CloudTrail.

### Registrando atividade, configuração e evidências

Vários serviços respondem a perguntas diferentes de auditoria. Aprenda-os como um conjunto.

| Serviço | Responde à pergunta | Exemplo |
|---|---|---|
| **AWS CloudTrail** | Quem fez o quê, quando, de onde? | A chamada `AuthorizeSecurityGroupIngress` pelo usuário dana às 22:41 |
| **AWS Config** | Como este recurso era ao longo do tempo, e ele segue as minhas regras? | O security group antes e depois, e uma regra que sinaliza a porta 22 aberta para o mundo |
| **Amazon CloudWatch** | Como está o desempenho, e alguém deve ser alertado? | Métricas, logs e alarmes da API de pagamentos |
| **AWS Audit Manager** | Como coleto evidências e as mapeio para um framework? | Evidências dos controles de PCI DSS coletadas continuamente |
| **AWS Security Hub** | Onde estão meus achados de segurança e como me comparo com os padrões? | Uma visão única dos achados em todas as contas |

### CloudTrail em mais detalhes

O CloudTrail registra a atividade de API na sua conta: ações no console, chamadas da CLI e do SDK, e chamadas feitas por serviços da AWS em seu nome. O **Histórico de eventos** no console mostra os últimos 90 dias de eventos de gerenciamento sem custo adicional. Para uma retenção maior, você cria uma **trilha** que entrega os arquivos de log a um bucket do S3, ou usa o CloudTrail Lake para consultar eventos.

### Config em mais detalhes

O AWS Config registra a configuração dos recursos suportados e mantém um histórico de mudanças. As **regras do Config** avaliam os recursos em relação às configurações desejadas, como "todos os volumes EBS criptografados" ou "nenhum security group permite SSH de qualquer lugar", e marcam cada recurso como compatível ou não compatível. Os **pacotes de conformidade** agrupam regras para um framework.

### Governança em escala

Empresas maiores também usam o **AWS Organizations** com políticas de controle de serviço para bloquear ações em todas as contas-membro, e o **AWS Control Tower** para configurar um ambiente multiconta governado com salvaguardas. Esses temas voltam nas aulas de acesso e de faturamento.

## Consultar alterações de API durante uma investigação

A equipe de nuvem responde ao avaliador item por item e automatiza o próximo ano.


### Encontrando a mudança no CloudTrail

Pela CLI, o engenheiro procura o evento pelo nome:


O resultado mostra o usuário, o horário, o IP de origem e os parâmetros da requisição, que incluem a porta e o intervalo CIDR que foram adicionados.

### Facilitando o próximo ano

1. Crie uma **trilha da organização** para que cada conta envie os logs do CloudTrail a um único bucket S3 protegido, com retenção longa.
2. Ative o **AWS Config** em todas as contas e Regiões em uso, com um pacote de conformidade para o ambiente de pagamentos.
3. Configure uma avaliação no **AWS Audit Manager** com o framework PCI DSS para que as evidências sejam coletadas continuamente.
4. Mantenha a etapa de download do Artifact no runbook de auditoria, porque o atestado é renovado todo ano.

:::predict Preveja antes de conferir: o auditor precisa do histórico de um security group EC2 dos últimos seis meses e da avaliação de volumes EBS conforme a regra de criptografia da conta. Qual serviço da AWS atende às duas perguntas?
**AWS Config.** O recorder precisa ter coberto os recursos, Região e período relevantes. O histórico de configuração mostra estados capturados e uma regra configurada avalia criptografia de EBS. Use CloudTrail para identificar quem chamou a API.
:::

:::warning Armadilhas comuns

- **Usar o CloudTrail para responder "como era a configuração".** O CloudTrail registra a chamada de API. O Config registra a configuração resultante e o estado de conformidade.
- **Achar que o Artifact comprova a sua conformidade.** Ele cobre apenas os controles da AWS. Seus próprios controles precisam de suas próprias evidências.
- **Depender dos 90 dias do Histórico de eventos.** Auditorias muitas vezes exigem um ano ou mais; crie uma trilha para o S3.
- **Presumir que todos os serviços estão no escopo de todos os programas.** Confira a lista de serviços no escopo do framework.
- **Tratar o CloudWatch como o log de auditoria.** O CloudWatch serve para métricas, logs e alarmes; o CloudTrail é o registro das ações de API.
:::

:::exam-lens Pontos de verificação do CLF-C02

- Saiba que o AWS Artifact fornece relatórios de conformidade da AWS e acordos sob demanda.
- Diferencie o CloudTrail (quem fez o quê), o Config (estado dos recursos e regras) e o CloudWatch (desempenho e alarmes).
- Descreva a criptografia em trânsito e em repouso, e o papel do AWS KMS na gestão de chaves.
- Reconheça o AWS Audit Manager para a coleta contínua de evidências mapeadas para frameworks.
- Entenda que os requisitos de conformidade variam por serviço e por programa.
:::

## Resumo

- O AWS Artifact oferece downloads gratuitos de relatórios de auditoria da AWS e permite aceitar acordos.
- O AWS KMS cria e controla as chaves de criptografia; as políticas de chave controlam o uso delas.
- O CloudTrail registra a atividade de API; o Histórico de eventos cobre 90 dias, e as trilhas guardam logs por mais tempo.
- O AWS Config registra o histórico de configuração e o verifica em relação a regras.
- O Audit Manager coleta evidências para frameworks; o Security Hub reúne achados em uma visão única.


## Separar evidência de auditoria da avaliação de configuração

O auditor faz duas perguntas sobre o Security Group `sg-0a1b`: quem chamou a API que o alterou e como o recurso estava antes e depois. CloudTrail é o registro de atividade. Um evento de gerenciamento pode mostrar horário, ator, endereço de origem, operação de API e detalhes da solicitação. AWS Config é o serviço de histórico de configuração e avaliação de regras do recurso. Sua linha do tempo pode mostrar itens de configuração registrados, e uma regra pode classificar um recurso como `COMPLIANT` ou `NON_COMPLIANT`. O resultado do Config não identifica, sozinho, a pessoa que fez a alteração. Correlacione horário, ID do recurso e Região entre as duas fontes.

O Event history do CloudTrail está disponível sem criar uma trail e mostra até 90 dias de eventos de gerenciamento em uma Região. Ele não mostra eventos de dados como cada leitura de objeto no S3. Uma investigação de seis meses não pode depender apenas da visualização atual do Event history. Antes do incidente, a organização precisa ter configurado uma trail ou um event data store com retenção e tipos de eventos adequados. Os logs não são coletados retroativamente para períodos anteriores à configuração. O registro do CloudTrail mostra que uma solicitação de API foi feita, não que o recurso permaneceu em estado compatível depois.

A evidência do AWS Config também depende da cobertura. O recorder precisa estar habilitado para o tipo de recurso e a Região relevantes. Se o security group não foi registrado, talvez não exista histórico completo. O estado atual de uma regra e os itens históricos de configuração respondem a perguntas diferentes: o status de conformidade avalia condições atuais ou agendadas; um item de configuração descreve o estado capturado. Preserve nome da regra, ID do recurso, horário da captura, resultado e achado usado. O resultado de uma regra comprova a avaliação dessa regra, não que todos os controles de um framework estejam atendidos.

Use solicitações somente leitura na conta de auditoria aprovada. Limite a consulta de atividade recente ao evento e à Região esperados, depois compare seu horário com a linha do tempo do Config. Para histórico de recurso, indique tipo e ID e não despeje configurações sem relação com o chamado. Se houver AccessDenied, preserve o erro e peça ao responsável da conta uma função de evidência com escopo adequado. Não solicite permissão ampla de gravação para ler registros.

TLS protege dados durante a comunicação entre cliente e serviço; uma chave KMS apoia criptografia em repouso de um recurso integrado. Criar uma chave KMS não a aplica automaticamente a todo bucket S3, volume EBS ou banco RDS. Confirme a configuração real de criptografia do recurso e a política ou permissão de serviço necessária para usar a chave. Chaves gerenciadas pelo cliente dão mais controle de política e ciclo de vida, mas também criam a responsabilidade de não desabilitar ou excluir a chave que protege dados ativos.

AWS Artifact responde a outra pergunta de auditoria. Ele oferece relatórios de conformidade e acordos da AWS. Esses documentos ajudam a entender controles da AWS, mas não certificam a aplicação do cliente nem provam que a configuração da conta está em conformidade. Registre título do relatório, período de cobertura, serviços aplicáveis e status do acordo. Se o auditor perguntar sobre o security group ou a criptografia do cliente, use evidência de atividade e configuração da conta.

### Ler apenas a evidência necessária para o chamado

Os comandos abaixo consultam atividade de gerenciamento recente no CloudTrail e o histórico registrado do Config para um security group. Eles não alteram recursos. O Event history do CloudTrail cobre eventos de gerenciamento em uma Região e os últimos 90 dias. Para seis meses, use uma trail ou event data store configurado anteriormente com retenção adequada. O Config só retorna tipos de recursos gravados e itens de configuração retidos. A data e o ID abaixo são fictícios. Se a consulta de evento vier vazia, verifique Região, evento, intervalo e limite de 90 dias. Se o Config disser que o recurso não foi registrado, não alegue que há histórico limpo.

```bash
aws cloudtrail lookup-events \
  --lookup-attributes AttributeKey=EventName,AttributeValue=AuthorizeSecurityGroupIngress \
  --start-time 2026-11-14T00:00:00Z --end-time 2026-11-14T23:59:59Z \
  --region eu-west-1 --max-items 20 \
  --query 'Events[].{Time:EventTime,User:Username,Event:EventName,Resources:Resources}' \
  --output table

aws configservice get-resource-config-history \
  --resource-type AWS::EC2::SecurityGroup --resource-id sg-0123456789abcdef0 \
  --region eu-west-1 --max-items 20 \
  --query 'configurationItems[].{CapturedAt:configurationItemCaptureTime,Status:configurationItemStatus}' \
  --output table
```
