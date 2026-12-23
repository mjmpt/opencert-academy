---
id: dva3-l-2.1
exam: dva-c03
exam_version: DVA-C03, in use beginning 2026-12-01
objective_ids:
- dva3-2.1
lang: pt-br
title: 'IAM para desenvolvedores: papéis, políticas, STS e acesso entre contas'
summary: Políticas baseadas em identidade e em recurso, como uma requisição é avaliada, papéis e políticas de confiança, AssumeRole, PassRole e padrões entre contas.
sources:
- url: https://docs.aws.amazon.com/IAM/latest/UserGuide/reference_policies_evaluation-logic.html
  title: Policy evaluation logic (AWS IAM)
  checked: 2026-12-13
  expect:
  - explicit deny
- url: https://docs.aws.amazon.com/IAM/latest/UserGuide/id_roles.html
  title: IAM roles
  checked: 2026-12-13
  expect:
  - iam role
  - temporary
- url: https://docs.aws.amazon.com/STS/latest/APIReference/API_AssumeRole.html
  title: AssumeRole (AWS STS API reference)
  checked: 2026-12-13
  expect:
  - assumerole
  - durationseconds
- url: https://docs.aws.amazon.com/IAM/latest/UserGuide/id_roles_use_passrole.html
  title: Grant a user permissions to pass a role to an AWS service
  checked: 2026-12-13
  expect:
  - passrole
- url: https://docs.aws.amazon.com/IAM/latest/UserGuide/best-practices.html
  title: Security best practices in IAM
  checked: 2026-12-13
  expect:
  - least privilege
  - temporary credentials
---

:::brief A role de execução da Lambda possui permissões amplas no S3 em produção
Uma função Lambda de relatórios na conta A precisa ler um bucket do S3 que pertence à conta B, e o job de CI de um desenvolvedor precisa implantar em uma conta de produção sem que ninguém crie chaves de acesso de longa duração. Um colega colou `"Action": "*", "Resource": "*"` em uma política "só para fazer funcionar". Você deve substituir isso por privilégio mínimo e explicar por que a leitura entre contas falha com `AccessDenied`, mesmo depois que a política do bucket foi alterada.
:::

## Aplicar roles IAM, políticas, STS AssumeRole e acesso entre contas

### Principais, identidades e credenciais

Um **principal** é uma entidade que pode fazer uma requisição: um usuário do IAM, um papel do IAM, um usuário federado, um serviço da AWS ou um chamador anônimo. Para aplicações, a orientação da AWS é consistente: **não use chaves de acesso de longa duração**. Dê às cargas de trabalho **papéis do IAM** e deixe que recebam **credenciais temporárias** (um id de chave de acesso, uma chave secreta e um token de sessão) do AWS Security Token Service (STS). Os papéis são assumidos por funções Lambda, tarefas ECS, instâncias EC2 (por meio de perfis de instância), jobs de CI/CD e por pessoas, por meio de federação.

### Tipos de política

- **Políticas baseadas em identidade**: JSON anexado a um usuário, grupo ou papel. Elas dizem o que aquela identidade pode fazer.
- **Políticas baseadas em recurso**: JSON anexado a um recurso (política de bucket do S3, política de fila do SQS, política de chave do KMS, política de recurso do Lambda, política de confiança de um papel). Elas dizem quem pode acessar aquele recurso, incluindo principais de outras contas.
- **Limites de permissão** (permissions boundaries): definem o máximo de permissões que uma política baseada em identidade pode conceder a um usuário ou papel.
- **Políticas de controle de serviço (SCPs)** no AWS Organizations: definem o máximo para as contas.
- **Políticas de sessão**: passadas ao assumir um papel para restringir ainda mais aquela sessão.

Uma instrução de política tem `Effect` (Allow ou Deny), `Action`, `Resource`, `Principal` opcional (somente em políticas de recurso) e `Condition` opcional.

```json
{
  "Version": "2012-10-17",
  "Statement": [{
    "Sid": "ReadOneTable",
    "Effect": "Allow",
    "Action": ["dynamodb:GetItem", "dynamodb:Query"],
    "Resource": "arn:aws:dynamodb:eu-west-1:111122223333:table/Orders",
    "Condition": {"ForAllValues:StringEquals": {"dynamodb:LeadingKeys": ["${aws:userid}"]}}
  }]
}
```

### Como uma requisição é avaliada

Para uma requisição, a AWS avalia todas as políticas aplicáveis:

1. Por padrão, **tudo é negado** (negação implícita).
2. Um **Deny explícito** em qualquer política aplicável vence todos os Allow.
3. Caso contrário, é preciso existir um **Allow**, e os limites (SCP, limite de permissão, política de sessão) também precisam permitir.
4. Dentro de **uma mesma conta**, um Allow na política de identidade **ou** na política de recurso basta (com algumas exceções, como chaves KMS, cuja política de chave precisa permitir o acesso).
5. Para acesso **entre contas**, **os dois lados** precisam permitir: a política de identidade na conta de quem chama e a política de recurso na conta do recurso.

Essa é a resposta para o cenário: a política do bucket na conta B permitia o papel da conta A, mas o papel da função na conta A não tinha `s3:GetObject` para esse bucket. O acesso entre contas precisa de Allow dos dois lados.

### Papéis: política de confiança e permissões

Um papel do IAM tem dois tipos de política:

- Uma **política de confiança** (uma política baseada em recurso no papel) que diz **quem pode assumi-lo**, por exemplo `lambda.amazonaws.com`, um papel de outra conta ou uma identidade federada.
- **Políticas de permissões** que dizem o que o papel pode fazer depois de assumido.

```json
{
  "Version": "2012-10-17",
  "Statement": [{
    "Effect": "Allow",
    "Principal": {"AWS": "arn:aws:iam::111122223333:role/ci-deployer"},
    "Action": "sts:AssumeRole",
    "Condition": {"StringEquals": {"sts:ExternalId": "partner-7781"}}
  }]
}
```

A condição `ExternalId` protege contra o problema do "delegado confuso" (confused deputy), quando um terceiro assume papéis na sua conta.

### AWS STS e AssumeRole

O `sts:AssumeRole` devolve credenciais temporárias para um papel. O `DurationSeconds` tem padrão de uma hora, e a duração máxima de sessão do papel (de uma hora até 12 horas) limita esse valor. O encadeamento de papéis (um papel assumindo outro) fica limitado a uma sessão de uma hora. Chamadas relacionadas: `AssumeRoleWithWebIdentity` (provedores de identidade OIDC, usados por contas de serviço do Kubernetes e pelo GitHub Actions), `AssumeRoleWithSAML` e `GetSessionToken`. `aws sts get-caller-identity` informa qual identidade você está usando.

### PassRole

Quando você dá um papel a um serviço (por exemplo, criar uma função Lambda com um papel de execução, ou uma tarefa ECS), quem chama precisa de **`iam:PassRole`** sobre esse papel. Isso impede que um usuário entregue um papel mais poderoso a um serviço e escale privilégios. Restrinja o PassRole a ARNs de papéis específicos e ao serviço, com a chave de condição `iam:PassedToService`.

### Papéis de serviço e papéis de execução

Um **papel de serviço** é um papel que um serviço assume para agir na sua conta (CodePipeline, CloudFormation, Lambda). Mantenha cada um restrito, por função ou por pipeline.

### Acesso baseado em atributos e em condições

As condições refinam as permissões por tag, IP, horário, criptografia, autenticação multifator ou tags do principal da requisição. O **ABAC (controle de acesso baseado em atributos)** compara as tags do principal e do recurso (`aws:PrincipalTag/team` igual a `aws:ResourceTag/team`), para que uma única política escale para muitas equipes.

| Padrão de acesso | Use para | Verificação principal |
|---|---|---|
| Papel do IAM com credenciais temporárias | Cargas de trabalho e acesso entre contas | Ajustar as políticas de confiança e permissões |
| Grupo de usuários do Cognito | Login de usuários da aplicação | Validar o JWT e as declarações esperadas |
| Grupo de identidades do Cognito | Credenciais temporárias da AWS para usuários | Limitar o papel aos recursos do usuário |
| URL pré-assinada | Acesso temporário a uma operação do S3 | Proteger a URL como credencial portadora |

- **Uma sessão mais longa do que o papel permite.** O `DurationSeconds` não pode ultrapassar a duração máxima de sessão do papel.

```oca-lab
{
  "id": "dva3-l-2-1-iam-least-privilege",
  "type": "policy",
  "title": "Verificação de menor privilégio para role de execução da Lambda",
  "prompt": "Ajuste as regras para que order_fn leia orders/in.json, grave results/out.json e não possa excluir pedidos nem chamar ações IAM.",
  "trademark": "Simulação no navegador baseada na documentação oficial da AWS. Amazon Web Services e AWS são marcas comerciais da Amazon.com, Inc. ou de suas afiliadas. A OpenCert Academy não tem vínculo com a AWS.",
  "rules": [
    {
      "id": "allow-s3-get-orders",
      "effect": "ALLOW",
      "subject": "order_fn_role",
      "action": "s3:GetObject",
      "resource": "arn:aws:s3:::acme-orders/orders/in.json",
      "enabled": true
    },
    {
      "id": "allow-s3-put-results",
      "effect": "ALLOW",
      "subject": "order_fn_role",
      "action": "s3:PutObject",
      "resource": "arn:aws:s3:::acme-orders/results/out.json",
      "enabled": false
    },
    {
      "id": "allow-s3-delete-legacy",
      "effect": "ALLOW",
      "subject": "order_fn_role",
      "action": "s3:DeleteObject",
      "resource": "arn:aws:s3:::acme-orders/orders/in.json",
      "enabled": true
    },
    {
      "id": "deny-s3-delete-orders",
      "effect": "DENY",
      "subject": "order_fn_role",
      "action": "s3:DeleteObject",
      "resource": "arn:aws:s3:::acme-orders/orders/in.json",
      "enabled": false
    }
  ],
  "requests": [
    {
      "label": "order_fn lê orders/in.json",
      "subject": "order_fn_role",
      "action": "s3:GetObject",
      "resource": "arn:aws:s3:::acme-orders/orders/in.json",
      "expect": "ALLOW",
      "explain": "A função precisa de leitura no objeto de entrada."
    },
    {
      "label": "order_fn grava results/out.json",
      "subject": "order_fn_role",
      "action": "s3:PutObject",
      "resource": "arn:aws:s3:::acme-orders/results/out.json",
      "expect": "ALLOW",
      "explain": "Ative allow-s3-put-results para o worker salvar resultados."
    },
    {
      "label": "order_fn tenta excluir orders/in.json",
      "subject": "order_fn_role",
      "action": "s3:DeleteObject",
      "resource": "arn:aws:s3:::acme-orders/orders/in.json",
      "expect": "DENY",
      "explain": "Ative deny-s3-delete-orders ou desative allow-s3-delete-legacy."
    },
    {
      "label": "order_fn tenta iam:CreateUser",
      "subject": "order_fn_role",
      "action": "iam:CreateUser",
      "resource": "*",
      "expect": "DENY",
      "explain": "A negação implícita bloqueia ações IAM sem regra Allow."
    }
  ]
}
```

## Restringir roles de execução e políticas de confiança ao menor privilégio

Substitua a política coringa da função de relatórios. Primeiro descubra o que ela precisa (por exemplo, pelo CloudTrail ou pela geração de políticas do IAM Access Analyzer) e depois escreva a instrução restrita na conta A:

```json
{
  "Version": "2012-10-17",
  "Statement": [{
    "Effect": "Allow",
    "Action": ["s3:GetObject"],
    "Resource": "arn:aws:s3:::partner-b-reports/monthly/*"
  }]
}
```

E, na conta B, a política do bucket:

```json
{
  "Version": "2012-10-17",
  "Statement": [{
    "Effect": "Allow",
    "Principal": {"AWS": "arn:aws:iam::111122223333:role/report-reader"},
    "Action": "s3:GetObject",
    "Resource": "arn:aws:s3:::partner-b-reports/monthly/*"
  }]
}
```

Com as duas no lugar, a função consegue ler. Se o bucket usa SSE-KMS com uma chave gerenciada pelo cliente, a política da chave na conta B também precisa permitir o papel (veja a lição sobre KMS).

Para o CI, assuma um papel de implantação em vez de guardar chaves. A partir de um shell:

```bash
CREDS=$(aws sts assume-role \
  --role-arn arn:aws:iam::999988887777:role/prod-deployer \
  --role-session-name ci-$CI_JOB_ID \
  --duration-seconds 3600 \
  --query Credentials --output json)

export AWS_ACCESS_KEY_ID=$(echo "$CREDS" | jq -r .AccessKeyId)
export AWS_SECRET_ACCESS_KEY=$(echo "$CREDS" | jq -r .SecretAccessKey)
export AWS_SESSION_TOKEN=$(echo "$CREDS" | jq -r .SessionToken)
aws sts get-caller-identity
```

No código, o SDK pode fazer o mesmo e renovar antes da expiração:

```python
import boto3

sts = boto3.client("sts")
resp = sts.assume_role(RoleArn="arn:aws:iam::999988887777:role/prod-deployer",
                       RoleSessionName="deploy")
c = resp["Credentials"]
s3 = boto3.client("s3", aws_access_key_id=c["AccessKeyId"],
                  aws_secret_access_key=c["SecretAccessKey"],
                  aws_session_token=c["SessionToken"])
```

Um perfil da CLI pode fazer isso de forma declarativa, com `role_arn` e `source_profile` no `~/.aws/config`. Por fim, adicione um deny para a ação perigosa como salvaguarda, já que um Deny explícito não pode ser anulado:

```json
{"Effect":"Deny","Action":"s3:DeleteBucket","Resource":"*"}
```

:::predict Uma política de identidade permite s3:DeleteObject enquanto a política do bucket nega explicitamente. Qual é o resultado?
Deny. No AWS IAM uma negação explícita sempre prevalece sobre qualquer Allow.
:::

:::warning Evitar incorporar chaves de acesso IAM duradouras no código
- **Coringas em políticas de produção.** Use ações específicas e ARNs de recursos específicos. Comece pelo que o código chama.
- **Corrigir só um lado de uma chamada entre contas.** A política de identidade e a política de recurso precisam permitir.
- **Chaves de acesso de longa duração no código ou nas variáveis do CI.** Use papéis, federação de identidade web ou o IAM Identity Center.
- **Esquecer o `iam:PassRole`.** Criar uma função ou tarefa com um papel falha com "not authorized to perform iam:PassRole".
- **Confundir política de confiança com política de permissões.** "Not authorized to perform sts:AssumeRole" é um problema de confiança. "Not authorized to perform s3:GetObject" é um problema de permissões.
- **Presumir que Allow vence Deny.** Um Deny explícito sempre vence.
:::

:::exam-lens Avaliar políticas de identidade, recursos e negações explícitas
- Decida onde está uma permissão que falta: política de identidade, política de recurso, política de confiança, limite de permissão, SCP ou política de chave KMS.
- Aplique a regra de avaliação: negação implícita, Deny explícito vence, acesso entre contas precisa dos dois lados.
- Use papéis e credenciais temporárias pelo STS em vez de chaves de acesso, e escolha `AssumeRoleWithWebIdentity` para federação OIDC.
- Use `iam:PassRole` corretamente, e condições ou ABAC para escalar o privilégio mínimo.
- Leia uma política e diga o que ela permite.

Pontos principais:

- Prefira papéis e credenciais temporárias. Evite chaves de longa duração.
- Requisições são negadas por padrão. Um Deny explícito vence. Acesso entre contas precisa de Allow dos dois lados.
- Um papel tem uma política de confiança (quem pode assumi-lo) e políticas de permissões (o que ele pode fazer).
- O STS emite as credenciais temporárias, com sessão padrão de uma hora.
- O `iam:PassRole` protege a entrega de papéis a serviços. Condições e ABAC escalam o privilégio mínimo.
:::
