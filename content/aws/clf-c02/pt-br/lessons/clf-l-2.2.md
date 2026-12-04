---
id: clf-l-2.2
exam: clf-c02
lang: pt-br
title: "Segurança, governança e conformidade: Artifact, criptografia, CloudTrail e Config"
summary: "Onde encontrar os relatórios de conformidade da AWS, como os dados são criptografados em trânsito e em repouso com o AWS KMS, e quais serviços registram atividade, configuração e evidências de auditoria."
---

## Cenário

Uma empresa de pagamentos se prepara para a avaliação anual de PCI DSS. O avaliador envia uma lista com três itens. Primeiro, a prova de que a própria AWS atende ao PCI DSS para a infraestrutura que a empresa usa. Segundo, a prova de que os dados de cartão armazenados estão criptografados e de que a empresa controla as chaves. Terceiro, o registro de quem alterou o security group na frente da API de pagamentos no dia 14 do mês passado, e como o grupo estava antes e depois. O gerente de conformidade encaminha a lista para a equipe de nuvem com uma nota: "Me diga qual serviço da AWS me dá cada resposta, e configure tudo para que o próximo ano leve uma tarde."

## O que você precisa saber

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

## Como funciona na prática

A equipe de nuvem responde ao avaliador item por item e automatiza o próximo ano.

```text
Item 1: evidência de PCI DSS da AWS
  Console: AWS Artifact > Reports > pesquisar "PCI"
  Baixar o atestado atual e guardá-lo na pasta de auditoria

Item 2: criptografia dos dados de cartão armazenados
  Bucket S3 card-vault: criptografia padrão SSE-KMS, chave gerenciada pelo cliente
  Banco RDS payments: armazenamento criptografado com a mesma família de chaves
  Política da chave: somente a função payments-app pode descriptografar
  Evidências: JSON da política da chave, resultados da regra do Config, eventos Decrypt do CloudTrail

Item 3: alteração do security group no dia 14
  CloudTrail: evento AuthorizeSecurityGroupIngress, usuário, IP de origem, horário
  Config: linha do tempo de configuração do sg-0a1b2c3d, antes e depois
```

### Encontrando a mudança no CloudTrail

Pela CLI, o engenheiro procura o evento pelo nome:

```text
aws cloudtrail lookup-events --lookup-attributes AttributeKey=EventName,AttributeValue=AuthorizeSecurityGroupIngress --max-results 20
```

O resultado mostra o usuário, o horário, o IP de origem e os parâmetros da requisição, que incluem a porta e o intervalo CIDR que foram adicionados.

### Facilitando o próximo ano

1. Crie uma **trilha da organização** para que cada conta envie os logs do CloudTrail a um único bucket S3 protegido, com retenção longa.
2. Ative o **AWS Config** em todas as contas e Regiões em uso, com um pacote de conformidade para o ambiente de pagamentos.
3. Configure uma avaliação no **AWS Audit Manager** com o framework PCI DSS para que as evidências sejam coletadas continuamente.
4. Mantenha a etapa de download do Artifact no runbook de auditoria, porque o atestado é renovado todo ano.

## Armadilhas comuns

- **Usar o CloudTrail para responder "como era a configuração".** O CloudTrail registra a chamada de API. O Config registra a configuração resultante e o estado de conformidade.
- **Achar que o Artifact comprova a sua conformidade.** Ele cobre apenas os controles da AWS. Seus próprios controles precisam de suas próprias evidências.
- **Depender dos 90 dias do Histórico de eventos.** Auditorias muitas vezes exigem um ano ou mais; crie uma trilha para o S3.
- **Presumir que todos os serviços estão no escopo de todos os programas.** Confira a lista de serviços no escopo do framework.
- **Tratar o CloudWatch como o log de auditoria.** O CloudWatch serve para métricas, logs e alarmes; o CloudTrail é o registro das ações de API.

## Foco do exame

- Saiba que o AWS Artifact fornece relatórios de conformidade da AWS e acordos sob demanda.
- Diferencie o CloudTrail (quem fez o quê), o Config (estado dos recursos e regras) e o CloudWatch (desempenho e alarmes).
- Descreva a criptografia em trânsito e em repouso, e o papel do AWS KMS na gestão de chaves.
- Reconheça o AWS Audit Manager para a coleta contínua de evidências mapeadas para frameworks.
- Entenda que os requisitos de conformidade variam por serviço e por programa.

## Resumo

- O AWS Artifact oferece downloads gratuitos de relatórios de auditoria da AWS e permite aceitar acordos.
- O AWS KMS cria e controla as chaves de criptografia; as políticas de chave controlam o uso delas.
- O CloudTrail registra a atividade de API; o Histórico de eventos cobre 90 dias, e as trilhas guardam logs por mais tempo.
- O AWS Config registra o histórico de configuração e o verifica em relação a regras.
- O Audit Manager coleta evidências para frameworks; o Security Hub reúne achados em uma visão única.
