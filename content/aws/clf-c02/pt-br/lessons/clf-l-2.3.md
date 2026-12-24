---
id: clf-l-2.3
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-2.3]
lang: pt-br
title: "Gerenciamento de acesso: usuários, funções e políticas do IAM, usuário root e IAM Identity Center"
summary: "Quem pode fazer o quê em uma conta AWS, como proteger o usuário root, avaliar políticas e funções com privilégio mínimo e onde se encaixam IAM Identity Center e Secrets Manager."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/IAM/latest/UserGuide/best-practices.html
    title: "Security best practices in IAM (AWS documentation)"
    checked: 2026-11-24
    expect: ["temporary credentials", "least-privilege", "MFA"]
  - url: https://docs.aws.amazon.com/IAM/latest/UserGuide/id_root-user.html
    title: "AWS account root user (AWS documentation)"
    checked: 2026-11-24
    expect: ["root user"]
  - url: https://docs.aws.amazon.com/singlesignon/latest/userguide/what-is.html
    title: "What is IAM Identity Center? (AWS documentation)"
    checked: 2026-11-24
    expect: ["IAM Identity Center"]
  - url: https://docs.aws.amazon.com/secretsmanager/latest/userguide/intro.html
    title: "What is AWS Secrets Manager? (AWS documentation)"
    checked: 2026-11-24
    expect: ["rotate"]
  - url: https://docs.aws.amazon.com/IAM/latest/UserGuide/reference_policies_evaluation-logic.html
    title: "IAM policy evaluation logic"
    checked: 2026-12-23
    expect: ["explicit deny", "identity-based policies"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/example-policies-s3.html
    title: "Identity-based policy examples for Amazon S3"
    checked: 2026-12-23
    expect: ["s3:getobject", "s3:putobject", "s3:listbucket"]
  - url: https://docs.aws.amazon.com/IAM/latest/UserGuide/id_credentials_getting-report.html
    title: "Generate credential reports for your AWS account"
    checked: 2026-12-23
    expect: ["credential report", "generated within the past four hours"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/iam/get-credential-report.html
    title: "AWS CLI command reference: get-credential-report"
    checked: 2026-12-23
    expect: ["base64-encoded", "generatedtime"]
  - url: https://docs.aws.amazon.com/singlesignon/latest/userguide/revoke-user-permissions.html
    title: "Revoke user access in IAM Identity Center"
    checked: 2026-12-23
    expect: ["permission set assignments", "revoke user access"]
  - url: https://docs.aws.amazon.com/secretsmanager/latest/userguide/rotating-secrets.html
    title: "Rotate AWS Secrets Manager secrets"
    checked: 2026-12-23
    expect: ["automatic rotation", "rotation by lambda function"]
  - url: https://docs.aws.amazon.com/IAM/latest/UserGuide/access_policies_identity-vs-resource.html
    title: "Identity-based policies and resource-based policies"
    checked: 2026-12-24
    expect: ["Identity-based policies are attached", "Resource-based policies are attached", "both accounts"]
  - url: https://docs.aws.amazon.com/IAM/latest/UserGuide/reference_policies_evaluation-logic_policy-eval-basics.html
    title: "Policy evaluation for requests within a single account"
    checked: 2026-12-24
    expect: ["explicit deny in any", "same account"]
  - url: https://docs.aws.amazon.com/aws-certification/latest/cloud-practitioner-02/clf-02-revisions.html
    title: "CLF-C02 exam guide revisions"
    checked: 2026-12-24
    expect: ["1.3", "October 29, 2026"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Correção de acessos antes da auditoria
Uma agência de marketing abriu sua conta da AWS há dois anos com o e-mail do fundador. Todos ainda entram como usuário root com uma senha compartilhada. A chave de acesso de um script de relatórios noturno está colada em um documento compartilhado, e um terceirizado que saiu em março ainda sabe a senha. Um cliente marcou uma revisão de segurança para o próximo mês. O novo gerente de TI recebe um chamado: "Corrija o acesso antes da revisão. Ninguém usa o root, todo mundo tem seu próprio login, e o script deixa de usar uma chave armazenada."
:::

## Componentes fundamentais do AWS IAM e proteção do usuário root

### O usuário root

O e-mail e a senha usados para criar a conta pertencem ao **usuário root**. Ele tem acesso completo a todos os serviços e recursos da conta, e as políticas do IAM na conta não conseguem limitá-lo. Por causa desse poder, a AWS recomenda:

- Proteger o usuário root com **MFA**. A AWS exige MFA para usuários root, mas você ainda precisa cadastrar e proteger o dispositivo.
- Não criar chaves de acesso para o usuário root.
- Usá-lo apenas para as tarefas que exigem root, e usar outras identidades para o trabalho diário.

Tarefas que exigem root incluem trocar o e-mail ou a senha do root, encerrar a conta, restaurar permissões quando o único administrador do IAM ficou bloqueado para fora, e editar uma política de bucket do S3 que nega todos os principais. A documentação do IAM mantém a lista completa.

### Blocos de construção do IAM

O **AWS Identity and Access Management (IAM)** controla quem pode fazer login (autenticação) e o que cada um pode fazer (autorização).

| Item | O que é | Para que usar |
|---|---|---|
| **Usuário do IAM** | Uma identidade com credenciais de longo prazo em uma conta | Casos raros que não podem usar federação ou funções |
| **Grupo do IAM** | Uma coleção de usuários que compartilham políticas | Conceder as mesmas permissões a vários usuários |
| **Função do IAM** | Uma identidade que alguém ou algo assume, com credenciais temporárias | Cargas de trabalho na AWS, acesso entre contas, colaboradores federados |
| **Política do IAM** | Um documento JSON que permite ou nega ações sobre recursos | Definir permissões |

### Como funcionam as políticas e a precedência de negação

Uma política tem instruções. Cada instrução tem um **Effect** (Allow ou Deny), **Actions** (como `s3:GetObject`), **Resources** (como um bucket) e **Conditions** opcionais. As requisições são negadas por padrão. Um Allow explícito concede acesso, e um Deny explícito sempre vence um Allow.

As **políticas gerenciadas pela AWS** são escritas e atualizadas pela AWS para funções de trabalho comuns. As **políticas gerenciadas pelo cliente** são suas e podem ser mais precisas. Comece com políticas gerenciadas para avançar, depois migre para políticas gerenciadas pelo cliente que concedam apenas o necessário.

### Boas práticas que a prova cobra

- **Privilégio mínimo**: conceda apenas as permissões que uma tarefa precisa e depois refine com base nos dados de acesso.
- **Credenciais temporárias**: as pessoas entram por federação, e as cargas de trabalho usam funções. Uma instância EC2 ou uma função Lambda recebe uma função do IAM em vez de uma chave de acesso armazenada.
- **MFA** para todo ser humano com acesso ao console, e principalmente para o root.
- **Remover o que não é usado**: usuários, funções, chaves e permissões. O IAM mostra informações de último uso para ajudar.
- **Usar condições** para acrescentar salvaguardas, como exigir MFA ou uma rede específica.

### IAM Identity Center

O **AWS IAM Identity Center** é a forma recomendada de dar acesso à força de trabalho a muitas contas e aplicações da AWS. Os usuários fazem login uma vez, usando o diretório do Identity Center ou um provedor de identidade externo, como o Microsoft Entra ID ou o Okta. Os **conjuntos de permissões** definem o que um usuário pode fazer em cada conta, e o Identity Center cria as funções correspondentes. Quando alguém sai, remova as atribuições e siga o [procedimento de revogação de sessões ativas do IAM Identity Center](https://docs.aws.amazon.com/singlesignon/latest/userguide/revoke-user-permissions.html). Desativar a identidade no provedor não encerra imediatamente sessões IAM já emitidas.

### Segredos e chaves

O **AWS Secrets Manager** armazena segredos, como senhas de banco de dados e chaves de API, controla quem pode lê-los com o IAM e pode **girar** (rotacionar) esses segredos automaticamente. O **AWS Systems Manager Parameter Store** armazena valores de configuração e segredos mais simples. As aplicações buscam o segredo em tempo de execução, então ele nunca fica no código nem em um documento compartilhado.

### Comparando formas de dar acesso

| Necessidade | Melhor escolha |
|---|---|
| Acesso da equipe a várias contas com um único login | IAM Identity Center com conjuntos de permissões |
| Uma instância EC2 lendo do S3 | Função do IAM anexada à instância |
| Uma conta parceira lendo um bucket | Função do IAM entre contas ou política de bucket |
| Uma ferramenta de terceiros que não pode usar funções | Usuário do IAM com política restrita e chaves rotacionadas, como último recurso |

## Laboratório interativo: aplicar avaliação IAM com privilégio mínimo

Ative ou desative as regras de `reporting_lambda_role`. O exercício começa com uma permissão Allow antiga que já permite excluir um objeto de campanha. Ao final, a função deve ler uma chave de entrada conhecida e gravar uma chave de relatório conhecida. Não deve excluir a entrada nem listar o bucket de origem. O laboratório testa regras correspondentes em uma função. Não avalia condições, permissions boundaries, políticas da organização ou políticas de bucket.

```oca-lab
{
  "id": "clf-l-2-3-iam-policy",
  "type": "policy",
  "title": "Avaliar privilégio mínimo e negação explícita no AWS IAM",
  "prompt": "Habilite as regras mínimas para a função Lambda ler campaigns/q4.csv, gravar reports/q4.csv e não excluir o arquivo de entrada nem listar o bucket de origem.",
  "trademark": "Exercício simulado de políticas do AWS IAM. Amazon Web Services e AWS são marcas comerciais da Amazon.com, Inc. ou de suas afiliadas. OpenCert Academy não é afiliada nem endossada pela Amazon Web Services.",
  "rules": [
    {
      "id": "iam-lambda-read-campaign",
      "effect": "ALLOW",
      "subject": "reporting_lambda_role",
      "action": "s3:GetObject",
      "resource": "arn:aws:s3:::agency-campaign-data/campaigns/q4.csv",
      "enabled": true
    },
    {
      "id": "iam-lambda-write-reports",
      "effect": "ALLOW",
      "subject": "reporting_lambda_role",
      "action": "s3:PutObject",
      "resource": "arn:aws:s3:::agency-reports/reports/q4.csv",
      "enabled": false
    },
    {
      "id": "iam-lambda-broad-delete-legacy",
      "effect": "ALLOW",
      "subject": "reporting_lambda_role",
      "action": "s3:DeleteObject",
      "resource": "arn:aws:s3:::agency-campaign-data/campaigns/q4.csv",
      "enabled": true
    },
    {
      "id": "iam-explicit-deny-delete-campaign",
      "effect": "DENY",
      "subject": "reporting_lambda_role",
      "action": "s3:DeleteObject",
      "resource": "arn:aws:s3:::agency-campaign-data/campaigns/q4.csv",
      "enabled": false
    }
  ],
  "requests": [
    {
      "label": "A função Lambda lê agency-campaign-data",
      "subject": "reporting_lambda_role",
      "action": "s3:GetObject",
      "resource": "arn:aws:s3:::agency-campaign-data/campaigns/q4.csv",
      "expect": "ALLOW",
      "explain": "A permissão Allow explícita concede leitura do bucket de campanhas de origem."
    },
    {
      "label": "A função Lambda grava em agency-reports",
      "subject": "reporting_lambda_role",
      "action": "s3:PutObject",
      "resource": "arn:aws:s3:::agency-reports/reports/q4.csv",
      "expect": "ALLOW",
      "explain": "Habilite iam-lambda-write-reports para que a função grave os relatórios finalizados."
    },
    {
      "label": "A função Lambda tenta executar s3:DeleteObject em agency-campaign-data",
      "subject": "reporting_lambda_role",
      "action": "s3:DeleteObject",
      "resource": "arn:aws:s3:::agency-campaign-data/campaigns/q4.csv",
      "expect": "DENY",
      "explain": "Habilite iam-explicit-deny-delete-campaign ou desative a permissão Allow antiga. Uma negação explícita sempre prevalece sobre qualquer permissão Allow."
    },
    {
      "label": "A função Lambda tenta listar o bucket de origem",
      "subject": "reporting_lambda_role",
      "action": "s3:ListBucket",
      "resource": "arn:aws:s3:::agency-campaign-data",
      "expect": "DENY",
      "explain": "O processo lê uma chave conhecida. Nenhuma regra concede a ação ListBucket no nível do bucket."
    }
  ]
}
```

## Escrever uma política de identidade S3 com escopo limitado

Use os [exemplos de políticas de identidade do Amazon S3](https://docs.aws.amazon.com/AmazonS3/latest/userguide/example-policies-s3.html) para escolher o tipo de recurso de cada ação. A função recebe as duas chaves pela configuração do job e não precisa navegar pelos buckets. Esta política permite acesso aos objetos nomeados e omite ações de bucket. Os nomes são exemplos; o cenário pressupõe a mesma conta e objetos sem permissões KMS adicionais.

```json
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Effect": "Allow",
      "Action": "s3:GetObject",
      "Resource": "arn:aws:s3:::agency-campaign-data/campaigns/q4.csv"
    },
    {
      "Effect": "Allow",
      "Action": "s3:PutObject",
      "Resource": "arn:aws:s3:::agency-reports/reports/q4.csv"
    }
  ]
}
```

Anexe permissões como estas à função de execução. Separadamente, a política de confiança permite ao serviço Lambda assumi-la. A relação de confiança responde quem pode obter credenciais da função; a política de permissões responde o que ela pode fazer depois. Remova a antiga permissão de exclusão quando não for mais necessária. Durante a transição, uma negação explícita com escopo para `s3:DeleteObject` no objeto de entrada prevalece sobre uma concessão Allow correspondente. Teste também uma listagem de bucket e a leitura de um objeto não relacionado para provar que o acesso é limitado.

## Tratar acesso da equipe e sessões ativas separadamente

Crie permission sets diferentes para analistas, operadores e responsáveis por implantação, de acordo com as tarefas aprovadas. Quando um terceirizado sair, remova as atribuições que permitem assumir funções e siga o procedimento documentado para revogar sessões já ativas quando for necessário encerrar o acesso antes da expiração. Desativar a identidade no provedor de identidade não encerra imediatamente sessões IAM já emitidas. Confirme que a pessoa não consegue obter uma nova sessão e que as sessões existentes foram tratadas.

Um desenvolvedor não se torna usuário root por meio de uma política de identidade que concede uma ação de login inventada. Mova o trabalho rotineiro para funções atribuídas e proteja login e recuperação do root. A atividade administrativa deve ser atribuível a identidades próprias e registrada no CloudTrail.

## Auditar credenciais da conta com o IAM Credential Report

Depois de migrar o script de relatórios, siga a [documentação do credential report](https://docs.aws.amazon.com/IAM/latest/UserGuide/id_credentials_getting-report.html) para conferir usuários e chaves antigas. Peça a um operador autorizado que gere um relatório se não houver um recente. O comando recupera um relatório existente com `GetCredentialReport`; execute-o em um diretório de auditoria aprovado.

```bash
aws iam get-credential-report --query Content --output text | base64 --decode > credential-report.csv
```

`get-credential-report` retorna conteúdo CSV codificado em Base64. O relatório inclui status de senha e MFA e informações sobre as duas primeiras access keys por usuário IAM. A AWS pode reutilizar um relatório gerado nas quatro horas anteriores. Compare o horário de geração com a mudança de credenciais antes de usá-lo como evidência. Revise atribuições e sessões do IAM Identity Center separadamente, pois elas não aparecem no relatório de credenciais do IAM.

:::predict Preveja antes de conferir: um usuário IAM pertence a dois grupos. O Grupo A permite `s3:*` em todos os buckets; o Grupo B nega `s3:DeleteObject` em `arn:aws:s3:::agency-campaign-data/*`. O usuário pode excluir objetos desse bucket?
**Não.** Uma negação explícita correspondente prevalece sobre a permissão Allow do outro grupo. A associação a vários grupos não remove a negação.
:::

:::warning Armadilhas comuns

- **Usar o root no trabalho diário.** As políticas do IAM não conseguem limitar o root. Proteja-o com MFA e use-o apenas para tarefas exclusivas do root.
- **Guardar chaves de acesso em instâncias ou no código.** Anexe uma função e deixe a AWS entregar credenciais temporárias.
- **Conceder AdministratorAccess para andar mais rápido.** Comece com privilégio mínimo e adicione permissões quando surgir uma necessidade real.
- **Achar que um Allow vence um Deny.** Um Deny explícito sempre vence.
- **Criar usuários do IAM em todas as contas para cada pessoa.** Use o IAM Identity Center para login central em várias contas.
:::

:::exam-lens Pontos de verificação do CLF-C02

- Explique por que o usuário root deve ser protegido com MFA e reservado para tarefas exclusivas do root.
- Diferencie usuários, grupos, funções e políticas do IAM, e escolha uma função para cargas de trabalho.
- Aplique o privilégio mínimo e reconheça as regras de negação padrão e de negação explícita.
- Escolha o IAM Identity Center para o single sign-on da força de trabalho em várias contas.
- Escolha o Secrets Manager para armazenar e girar credenciais.
:::

## Resumo

- O usuário root tem acesso total e ilimitado; proteja-o com MFA e evite o uso diário.
- Usuários, grupos, funções e políticas do IAM definem quem pode fazer o quê; as funções dão credenciais temporárias.
- As requisições são negadas por padrão, o Allow concede, e um Deny explícito sempre vence.
- O IAM Identity Center dá à equipe um único login para muitas contas, por meio de conjuntos de permissões.
- O Secrets Manager armazena e gira segredos para que eles nunca fiquem em código ou documentos.

## Comparar políticas de identidade, políticas de recurso e confiança da função

Uma política de identidade é anexada a usuário, grupo ou função e define o que essa identidade pode solicitar. Uma política de recurso é anexada ao recurso, como um bucket S3, e define quais principais podem usá-lo e para quais ações. A função também tem uma política de confiança que define quem pode chamar `sts:AssumeRole`. A confiança não substitui as permissões da função.

Esta política de bucket de exemplo, na mesma conta, permite que a função leia o objeto de entrada e nega solicitações S3 sem TLS. A concessão não remove acesso concedido por outra política aplicável. Uma negação explícita correspondente prevalece sobre uma permissão Allow.

```json
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Sid": "DenyRequestsWithoutTLS",
      "Effect": "Deny",
      "Principal": "*",
      "Action": "s3:*",
      "Resource": [
        "arn:aws:s3:::agency-campaign-data",
        "arn:aws:s3:::agency-campaign-data/*"
      ],
      "Condition": { "Bool": { "aws:SecureTransport": "false" } }
    },
    {
      "Sid": "AllowReportRoleReadInput",
      "Effect": "Allow",
      "Principal": { "AWS": "arn:aws:iam::111122223333:role/reporting_lambda_role" },
      "Action": "s3:GetObject",
      "Resource": "arn:aws:s3:::agency-campaign-data/campaigns/q4.csv"
    }
  ]
}
```

A função de relatório usa a mesma conta dos buckets de exemplo. A política de identidade permite `s3:GetObject` em uma chave de entrada e `s3:PutObject` em uma chave de relatório. Não há `s3:ListBucket`, exclusão ou acesso wildcard. Em um cenário entre contas, a conta da identidade precisa autorizar o principal e a conta do recurso precisa autorizá-lo na política do recurso. Avalie os dois lados; em todos os casos, uma negação explícita correspondente prevalece.

A política de confiança abaixo nomeia somente o principal de serviço Lambda. Não contém access key nem senha.

```json
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Effect": "Allow",
      "Principal": { "Service": "lambda.amazonaws.com" },
      "Action": "sts:AssumeRole"
    }
  ]
}
```

A política de permissões continua sendo a política de identidade de dois objetos mostrada anteriormente. A confiança responde “quem pode obter esta função?”; `s3:GetObject` e `s3:PutObject` respondem “o que a função pode fazer depois de assumida?”. O relatório de credenciais ajuda a inventariar senhas e access keys de usuários IAM, mas não substitui revisão de atribuições IAM Identity Center, confiança de funções ou políticas de bucket. Guarde o relatório em local aprovado e nunca inclua valores secretos ou chaves reais no chamado.
