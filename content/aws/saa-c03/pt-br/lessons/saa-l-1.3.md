---
id: saa-l-1.3
exam: saa-c03
lang: pt-br
title: "Criptografia de dados em repouso: AWS KMS, políticas de chave e criptografia de armazenamento"
summary: "Escolha a criptografia e o gerenciamento de chaves certos para dados em repouso, incluindo tipos de chave do KMS, políticas de chave, concessões e criptografia no S3, EBS, RDS e DynamoDB."
---

## Cenário

Uma empresa de pagamentos armazena registros relacionados a cartões no S3, em volumes EBS, em bancos RDS e em tabelas do DynamoDB. Um auditor faz três perguntas: quem pode usar as chaves de criptografia, a empresa consegue provar que uma chave foi usada somente por uma aplicação aprovada, e a empresa consegue desabilitar, sob demanda, o acesso a todos os dados de um cliente? A configuração atual depende de chaves de criptografia padrão que ninguém gerencia.

## O que você precisa saber

### Por que criptografar em repouso e onde ficam as chaves

A criptografia em repouso protege os dados armazenados caso a mídia ou os backups sejam expostos. A questão de projeto é quem controla a chave. O AWS KMS é o serviço gerenciado para criar e controlar chaves. Chaves do KMS nunca saem do KMS sem criptografia. Os serviços chamam o KMS para criptografar pequenas chaves de dados, e os dados em si são criptografados com essas chaves de dados. Esse padrão é a **criptografia de envelope** (envelope encryption): uma chave de dados criptografa os dados, e uma chave do KMS criptografa a chave de dados. A chave de dados criptografada fica armazenada ao lado dos dados.

### Tipos de chave do KMS

| Tipo | Quem gerencia | Rotação | Custo e controle |
|---|---|---|---|
| Chave de propriedade da AWS | A AWS, compartilhada entre contas, invisível para você | A AWS decide | Sem cobrança, sem controle nem auditoria |
| Chave gerenciada pela AWS (`aws/s3`, `aws/ebs` e assim por diante) | A AWS a cria na sua conta | Rotacionada automaticamente todo ano | Visível, mas você não pode editar a política |
| Chave gerenciada pelo cliente | Você | Rotação automática opcional (padrão de um ano, configurável) ou manual | Cobrança mensal e por requisição, controle total da política |

As chaves são **simétricas** (AES-256-GCM, o padrão e o que a maioria dos serviços usa) ou **assimétricas** (RSA ou ECC, para assinatura ou para criptografia fora da AWS). O material da chave pode ser gerado pelo KMS, importado (material próprio) ou mantido em um armazenamento de chaves personalizado apoiado pelo CloudHSM. As chaves multirregionais compartilham o mesmo ID de chave e o mesmo material em várias Regiões, para replicação entre Regiões e recuperação de desastres.

### Políticas de chave, concessões e IAM

Toda chave do KMS tem uma **política de chave**, que é o principal controle de acesso. Uma política de chave que permite o principal root da conta também habilita as políticas do IAM a conceder acesso à chave. Sem essa instrução, as políticas do IAM sozinhas não fazem nada para aquela chave. Portanto, o acesso é a combinação da política de chave, das políticas do IAM e das **concessões** (grants), que são permissões temporárias e programáticas que serviços como EBS e RDS criam quando usam uma chave em seu nome. Separe as funções na política de chave: os administradores da chave (criar, rotacionar, desabilitar) não são necessariamente os usuários da chave (criptografar, descriptografar, gerar chave de dados). Use condições como `kms:ViaService` para permitir que uma chave seja usada somente por meio do S3 ou do EBS, e `kms:EncryptionContext` para vincular o uso a um contexto. Para uso entre contas, a política de chave precisa permitir a outra conta, e a outra conta precisa conceder acesso aos seus principais no IAM.

Desabilitar uma chave, ou agendar a exclusão dela (período de espera de 7 a 30 dias), torna ilegíveis todos os dados criptografados com ela. Essa é a resposta de "destruição criptográfica" (crypto-shredding) para a terceira pergunta do auditor, e também um risco se for feita por engano.

### Criptografia nos principais serviços de armazenamento

- **Amazon S3**: todos os objetos novos são criptografados em repouso por padrão com **SSE-S3** (chaves gerenciadas pelo S3, AES-256). Alternativas: **SSE-KMS** (chave do KMS, com auditoria no CloudTrail e controle por chave), **DSSE-KMS** (duas camadas), **SSE-C** (chave fornecida pelo cliente em cada requisição) e criptografia do lado do cliente. As Bucket Keys reduzem o custo de requisições ao KMS no SSE-KMS.
- **Amazon EBS**: a criptografia usa o KMS e protege o volume, os snapshots dele, os dados que trafegam entre o volume e a instância e os volumes criados a partir de snapshots. Você pode ativar a criptografia padrão no nível da conta, por Região. A criptografia não tem efeito perceptível no desempenho dos tipos de instância atuais. Um snapshot sem criptografia pode ser copiado para um snapshot criptografado.
- **Amazon RDS e Aurora**: a criptografia é escolhida na criação. Backups, snapshots, réplicas de leitura e logs de uma instância criptografada também são criptografados. Para criptografar um banco existente que não está criptografado, você copia um snapshot com criptografia ativada e o restaura.
- **Amazon DynamoDB**: sempre criptografado em repouso. Você escolhe uma chave de propriedade da AWS (padrão), uma chave gerenciada pela AWS ou uma chave gerenciada pelo cliente.
- **Amazon EFS e FSx**: criptografia em repouso definida na criação do sistema de arquivos, com chaves do KMS.
- **CloudTrail, CloudWatch Logs, Secrets Manager, SQS, SNS e variáveis de ambiente do Lambda** são compatíveis com o KMS.

### Outros serviços de chave

O **AWS CloudHSM** oferece módulos de segurança de hardware dedicados e de locatário único dentro da sua VPC, que você controla. Escolha-o quando uma regulamentação exigir custódia exclusiva das chaves. O **AWS Encryption SDK** oferece criptografia de envelope do lado do cliente. As **cotas do KMS** importam em grande escala: taxas altas de requisições contra uma única chave podem sofrer limitação (throttling), mais um motivo para usar Bucket Keys do S3 ou cache de chaves de dados.

## Como funciona na prática

Corrigindo a empresa de pagamentos:

1. Crie uma chave gerenciada pelo cliente `payments-data` por ambiente, com uma política que separe administradores e usuários, e ative a rotação automática.
2. Use SSE-KMS no bucket do S3 e defina a criptografia padrão para essa chave. Adicione uma política de bucket que negue `PutObject` sem o cabeçalho de criptografia correto.
3. Ative a criptografia padrão do EBS em cada Região e defina a chave padrão.
4. Crie novos bancos RDS criptografados restaurando cópias criptografadas de snapshots.
5. Crie as tabelas do DynamoDB com a chave gerenciada pelo cliente.
6. Revise no CloudTrail os eventos `Decrypt` e `GenerateDataKey` por função de aplicação.

Instruções de política de chave para separação de funções:

```json
{
  "Sid": "AllowUseOfKeyViaS3AndEBS",
  "Effect": "Allow",
  "Principal": { "AWS": "arn:aws:iam::111122223333:role/payments-app" },
  "Action": ["kms:Encrypt", "kms:Decrypt", "kms:GenerateDataKey*", "kms:DescribeKey"],
  "Resource": "*",
  "Condition": { "StringEquals": { "kms:ViaService": ["s3.eu-west-1.amazonaws.com", "ec2.eu-west-1.amazonaws.com"] } }
}
```

Criptografando um snapshot EBS existente pela CLI:

```bash
aws ec2 copy-snapshot --source-region eu-west-1 --source-snapshot-id snap-0123456789abcdef0 \
  --encrypted --kms-key-id alias/payments-data
```

## Armadilhas comuns

- **Supor que um allow do IAM basta para o KMS.** A política de chave também precisa permitir o acesso, diretamente ou habilitando as políticas do IAM.
- **Usar chaves gerenciadas pela AWS quando a auditoria exige controle.** Você não pode editar a política delas nem desabilitá-las.
- **Tentar criptografar uma instância RDS existente no local.** Use uma cópia de snapshot.
- **Excluir uma chave para economizar.** Todos os dados sob ela ficam irrecuperáveis depois do período de espera.
- **Compartilhar um snapshot criptografado com uma chave gerenciada pela AWS.** Outras contas não podem usar essa chave. Use uma chave gerenciada pelo cliente.
- **Ignorar os custos e limites de requisições do KMS.** Bucket Keys e cache reduzem os dois.

## Foco do exame

- Escolha o tipo de chave que corresponde aos requisitos de controle, auditoria e custo.
- Escreva ou leia uma política de chave, e explique política de chave versus política do IAM versus concessões.
- Selecione as opções de criptografia por serviço, incluindo as variantes SSE do S3, a criptografia padrão do EBS e a criptografia de snapshots do RDS.
- Reconheça o CloudHSM para hardware dedicado e as chaves multirregionais para projetos entre Regiões.
- Use a desabilitação ou a exclusão de chaves para cortar o acesso aos dados.

## Resumo

- O KMS usa criptografia de envelope. As chaves nunca saem do KMS em texto puro.
- Chaves gerenciadas pelo cliente oferecem controle, configurações de rotação, políticas e auditoria pelo CloudTrail.
- A política de chave é o principal controle. Políticas do IAM e concessões acrescentam a ela.
- O S3 criptografa objetos novos por padrão. EBS, RDS, EFS e DynamoDB são compatíveis com chaves do KMS.
- Bancos e volumes existentes sem criptografia são criptografados copiando snapshots.
- O CloudHSM oferece módulos dedicados quando a regulamentação exige.
