---
id: dva3-l-2.1c
exam: dva-c03
exam_version: DVA-C03, in use beginning 2026-12-01
objective_ids:
- dva3-2.1
lang: pt-br
title: Acesso programático, Assinatura Versão 4 e padrões de autorização de APIs
summary: Como a CLI e os SDKs se autenticam (perfis, SSO, credenciais de papel, Assinatura Versão 4), e como autorizadores do API Gateway e chamadas entre serviços são protegidos.
sources:
- url: https://docs.aws.amazon.com/IAM/latest/UserGuide/reference_sigv.html
  title: AWS Signature Version 4 for API requests
  checked: 2026-12-13
  expect:
  - signature version 4
- url: https://docs.aws.amazon.com/sdkref/latest/guide/standardized-credentials.html
  title: Credential providers (AWS SDKs and Tools reference guide)
  checked: 2026-12-13
  expect:
  - credential provider chain
- url: https://docs.aws.amazon.com/cli/latest/userguide/cli-configure-role.html
  title: Using an IAM role in the AWS CLI
  checked: 2026-12-13
  expect:
  - role_arn
  - source_profile
- url: https://docs.aws.amazon.com/cli/latest/userguide/cli-configure-sso.html
  title: Configuring IAM Identity Center authentication with the AWS CLI
  checked: 2026-12-13
  expect:
  - sso
- url: https://docs.aws.amazon.com/apigateway/latest/developerguide/apigateway-use-lambda-authorizer.html
  title: Use API Gateway Lambda authorizers
  checked: 2026-12-13
  expect:
  - lambda authorizer
  - token
  - request
- url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/ShareObjectPreSignedURL.html
  title: Sharing objects with presigned URLs (Amazon S3)
  checked: 2026-12-13
  expect:
  - time-limited permission
  - presigned URL
---

:::brief Chamada interna falha com SignatureDoesNotMatch
Um notebook de desenvolvedor, um runner de CI, uma função Lambda e um servidor de lotes local chamam APIs da AWS, cada um com credenciais diferentes. A equipe de segurança encontrou no último trimestre uma chave de acesso commitada em um repositório público e quer que todas as cargas de trabalho passem a usar credenciais de curta duração. Ao mesmo tempo, um parceiro precisa chamar a sua API interna com um formato de token próprio, e dois microsserviços precisam se chamar sem compartilhar uma senha. Você vai associar cada caso ao método de autenticação certo.
:::

## Aplicar assinatura SigV4 e padrões de autorização de APIs

### De onde vêm as credenciais

Acesso programático significa chamar a API da AWS com o SDK, a CLI ou HTTP puro. Toda requisição é **assinada** com credenciais. Os SDKs e a CLI procuram credenciais em uma ordem fixa chamada **cadeia de provedores de credenciais** (credential provider chain). A ordem exata está definida no guia de referência de SDKs e ferramentas, e normalmente cobre:

1. Parâmetros explícitos no código ou na linha de comando (evite).
2. Variáveis de ambiente (`AWS_ACCESS_KEY_ID`, `AWS_SECRET_ACCESS_KEY`, `AWS_SESSION_TOKEN`, `AWS_PROFILE`).
3. Token de identidade web (por exemplo Kubernetes ou GitHub Actions por meio de `AssumeRoleWithWebIdentity`).
4. Os arquivos compartilhados `~/.aws/credentials` e `~/.aws/config` e os **perfis**, incluindo o **IAM Identity Center (SSO)** e perfis de papel.
5. Credenciais de contêiner (papel de tarefa do ECS) e credenciais de **perfil de instância** (EC2).

O Lambda fornece as credenciais do papel de execução da função por variáveis de ambiente, então o SDK simplesmente funciona. A escolha recomendada para cada carga de trabalho:

| Carga de trabalho | Fonte de credenciais |
|---|---|
| Lambda, tarefa ECS, EC2, pod EKS | O papel do IAM anexado (papel de tarefa, perfil de instância, IRSA ou EKS Pod Identity) |
| Desenvolvedor no notebook | IAM Identity Center com `aws sso login`, credenciais temporárias |
| CI/CD (GitHub, GitLab) | Federação OIDC para um papel, sem chave armazenada |
| Servidor local | IAM Roles Anywhere (baseado em certificado), ou, na pior hipótese, uma chave rotacionada e limitada a uma única finalidade |
| Acesso entre contas | `AssumeRole` em um papel da conta de destino |

### Perfis e papéis na CLI

O `~/.aws/config` define perfis nomeados. Um perfil pode assumir um papel por meio de um perfil de origem (source profile) e renovar as credenciais automaticamente:

```ini
[profile dev]
sso_session = corp
sso_account_id = 111122223333
sso_role_name = Developer
region = eu-west-1

[sso-session corp]
sso_start_url = https://example.awsapps.com/start
sso_region = eu-west-1
sso_registration_scopes = sso:account:access

[profile prod-deployer]
role_arn = arn:aws:iam::999988887777:role/prod-deployer
source_profile = dev
role_session_name = laptop
region = eu-west-1
```

`aws sso login --profile dev` abre o navegador para o login. Depois disso, `aws s3 ls --profile prod-deployer` assume o papel de forma transparente. `aws configure list` mostra de onde a CLI obteve as credenciais, e `aws sts get-caller-identity` mostra quem ela identificou.

### Assinatura Versão 4 (SigV4)

A AWS autentica cada requisição de API por uma **assinatura** calculada com uma chave derivada da sua chave secreta, da data, da região e do serviço. A assinatura cobre o método HTTP, o caminho, os cabeçalhos, a query string e um hash do corpo. A requisição a carrega no cabeçalho `Authorization` (ou em parâmetros de query para URLs pré-assinadas). Fatos importantes:

- A **própria chave secreta nunca é enviada**.
- Uma assinatura vale por pouco tempo (requisições com mais de cerca de cinco minutos são rejeitadas), então a **diferença de relógio** (clock skew) a quebra.
- Os SDKs assinam por você. Você assina manualmente apenas em clientes HTTP personalizados, por exemplo para chamar um endpoint do API Gateway **autorizado por IAM** ou um domínio do OpenSearch a partir de um código que não usa um SDK da AWS.
- Credenciais temporárias acrescentam um cabeçalho `X-Amz-Security-Token`.

### Autorizar chamadas à sua própria API (API Gateway)

| Mecanismo | Use quando | O que o chamador envia |
|---|---|---|
| **Autorização IAM** | Os chamadores são principais da AWS (outros serviços, ferramentas internas) | Uma requisição assinada com SigV4. A política IAM do chamador precisa de `execute-api:Invoke` |
| **Autorizador de user pool do Cognito / autorizador JWT** | Usuários finais de um user pool ou de um provedor OIDC | `Authorization: Bearer <token>` |
| **Autorizador Lambda** | Tokens personalizados, chaves de API em banco de dados, identidade de terceiros, qualquer lógica que você precise escrever | Um token (tipo `TOKEN`) ou parâmetros da requisição (tipo `REQUEST`) |
| **Política de recurso** | Restringir por IP de origem, endpoint de VPC ou conta | não se aplica |
| **Chaves de API com planos de uso** | Medir e limitar a taxa de clientes, **não** autenticação | `x-api-key` |

Um **autorizador Lambda** executa o seu código antes do back-end. Ele recebe o token (ou o contexto da requisição), valida-o e devolve uma **política do IAM** que permite ou nega `execute-api:Invoke` no recurso, além de um mapa de **contexto** opcional passado ao back-end. O API Gateway pode fazer **cache** da política por um TTL, com chave no token (ou em parâmetros selecionados da requisição), o que economiza invocações. Uma política restrita demais e armazenada em cache pode negar indevidamente chamadas posteriores a outros caminhos, então inclua o padrão de recurso correto.

### Autenticação entre serviços em microsserviços

Serviços que se chamam não devem compartilhar senhas estáticas. Padrões comuns:

- **IAM com SigV4**: o papel do chamador assina as requisições, e a API do destinatário (API Gateway, URL de função Lambda com autenticação `AWS_IAM`, VPC Lattice) verifica o IAM. Não há segredos para rotacionar.
- **Tokens de curta duração**: um serviço obtém um JWT de um provedor de identidade (por exemplo o Cognito com o fluxo de credenciais de cliente e escopos personalizados) e o envia como token bearer.
- **mTLS** (TLS mútuo), quando os dois lados apresentam certificados (veja as lições de criptografia).
- **Propagar a identidade do usuário final** (um JWT ou claims assinadas) além da identidade do serviço chamador, para que o serviço downstream faça autorização refinada sobre o usuário.

### Autorização na camada da aplicação

Autenticação diz quem você é. **Autorização** diz o que você pode fazer. Além das verificações do IAM e do gateway, a aplicação precisa aplicar **regras refinadas**: este usuário pode editar apenas os próprios pedidos, este gerente pode aprovar até um limite. Ferramentas típicas: papéis e grupos vindos das claims do token, verificações por item contra os dados (comparar o `sub` do token com o id do dono do registro), ou um motor de políticas como o Amazon Verified Permissions com políticas Cedar. Nunca confie em um identificador enviado no corpo da requisição quando o token já informa quem é o usuário.

### URLs pré-assinadas para acesso temporário a objetos

Quando um cliente precisa baixar um relatório privado sem receber credenciais da AWS, gere uma URL pré-assinada do S3 para aquele objeto e operação. Ela concede acesso temporário usando as permissões de quem a assinou. Qualquer pessoa que obtenha a URL pode usá-la enquanto estiver válida. Envie-a por HTTPS, não a registre em logs e defina uma validade curta. A URL não ignora a política do bucket, negações explícitas nem as permissões de quem a assinou. No CloudFront, use uma URL ou cookie assinado quando precisar controlar o acesso à distribuição.

```bash
aws s3 presign s3://reports-prod/monthly/report.csv --expires-in 900
```

- **Esperar um `~/.aws/credentials` no Lambda.** Ele não existe. O papel é a credencial.

## Depurar desvio de relógio, cabeçalhos canônicos e erros IAM

Corrija o problema da chave armazenada passo a passo.

1. Código do Lambda e do ECS: apague quaisquer chaves e confie no papel. O código é apenas `boto3.client("s3")`.
2. Notebooks: `aws configure sso`, depois `aws sso login`. Nenhuma chave de longa duração no disco.
3. CI: crie um provedor de identidade OIDC e um papel cuja política de confiança aceite o token do pipeline, depois assuma o papel. Para o GitHub Actions, a política de confiança fica assim:

```json
{
  "Effect": "Allow",
  "Principal": {"Federated": "arn:aws:iam::111122223333:oidc-provider/token.actions.githubusercontent.com"},
  "Action": "sts:AssumeRoleWithWebIdentity",
  "Condition": {
    "StringEquals": {"token.actions.githubusercontent.com:aud": "sts.amazonaws.com"},
    "StringLike": {"token.actions.githubusercontent.com:sub": "repo:acme/shop:ref:refs/heads/main"}
  }
}
```

4. A chave vazada: **desative e exclua** a chave, revise no CloudTrail o uso dela e rotacione tudo o que ela podia alcançar.

Para o token personalizado do parceiro, escreva um autorizador Lambda (tipo REQUEST ou TOKEN):

```python
def handler(event, context):
    token = event["authorizationToken"]            # TOKEN authorizer
    valid, partner = check_partner_token(token)    # your validation
    effect = "Allow" if valid else "Deny"
    return {
        "principalId": partner or "anonymous",
        "policyDocument": {
            "Version": "2012-10-17",
            "Statement": [{"Action": "execute-api:Invoke", "Effect": effect,
                           "Resource": event["methodArn"].split("/")[0] + "/*"}],
        },
        "context": {"partnerId": partner or ""},   # visible to the backend
    }
```

Para os dois microsserviços, dê a cada um um papel e use autorização IAM no destinatário. O código do chamador assina automaticamente quando você usa um auxiliar de assinatura:

```python
import boto3, requests
from requests_aws4auth import AWS4Auth

c = boto3.Session().get_credentials().get_frozen_credentials()
auth = AWS4Auth(c.access_key, c.secret_key, "eu-west-1", "execute-api",
                session_token=c.token)
r = requests.get("https://abc123.execute-api.eu-west-1.amazonaws.com/prod/internal", auth=auth)
```

A política de recurso do destinatário ou a política do papel do chamador precisa permitir `execute-api:Invoke` nessa API.

:::predict Por que o SDK da AWS normalmente evita erros SignatureDoesNotMatch causados por formatação manual?
O SDK calcula automaticamente a requisição canônica, cabeçalhos assinados, região, serviço e timestamp conforme o Signature Version 4.
:::

:::warning Evitar implementar SigV4 manualmente quando o SDK oficial resolve
- **Chaves em repositórios, imagens e variáveis de CI.** Migre para papéis, SSO e OIDC. Use varredura de segredos e rotacione imediatamente qualquer chave exposta.
- **Tratar chaves de API como segurança.** Elas só identificam clientes para limitação de taxa.
- **Autorizador Lambda com política em cache restrita demais.** Chamadas posteriores a outras rotas são negadas durante o TTL do cache. Devolva uma política que cubra a API, ou faça a chave do cache corretamente.
- **Região ou nome de serviço errados na assinatura.** As assinaturas falham com `SignatureDoesNotMatch` ou `InvalidSignatureException`. Verifique relógio, região e serviço.
- **Não validar nada sobre o usuário no back-end.** Um token válido, sozinho, não significa que o usuário pode alterar este registro.
- **Usar um único papel compartilhado por todos os serviços.** Uma violação em um serviço expõe todos. Dê a cada serviço o seu próprio papel de privilégio mínimo.
:::

:::exam-lens Escolher IAM, JWT, autorizador Lambda ou política de recurso
- Escolha a fonte de credenciais para cada carga de trabalho e nomeie a cadeia de provedores de credenciais.
- Configure perfis da CLI para papéis e SSO, e use `get-caller-identity` para depurar.
- Explique a SigV4 no nível de "requisição assinada, segredo nunca enviado, validade curta, cabeçalho de token temporário".
- Escolha a autorização certa do API Gateway: IAM, Cognito ou JWT, autorizador Lambda, política de recurso. Saiba que chaves de API não são autenticação.
- Projete a autenticação entre serviços sem segredos compartilhados, e aplique autorização na camada da aplicação sobre os dados.

Pontos principais:

- Cargas de trabalho usam papéis. Pessoas usam SSO. O CI usa federação OIDC. Evite chaves de longa duração.
- O SDK e a CLI seguem uma cadeia de provedores de credenciais e assinam cada requisição com SigV4.
- O API Gateway oferece autorizadores IAM, Cognito e JWT, autorizadores Lambda, políticas de recurso e planos de uso.
- Autorizadores Lambda devolvem uma política do IAM e um contexto, e podem usar cache.
- O código da aplicação ainda aplica autorização refinada, por registro.
:::
