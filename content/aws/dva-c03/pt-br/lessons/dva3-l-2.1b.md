---
id: dva3-l-2.1b
exam: dva-c03
exam_version: DVA-C03, in use beginning 2026-12-01
objective_ids:
- dva3-2.1
lang: pt-br
title: 'Amazon Cognito: user pools, identity pools e tokens'
summary: Cadastro e login com user pools, tokens JWT de ID, de acesso e de atualização, federação com provedores de identidade externos e troca de identidades por credenciais da AWS.
sources:
- url: https://docs.aws.amazon.com/apigateway/latest/developerguide/rest-api-jwt-authorizer.html
  title: "Control access to REST APIs using JWT authorizers"
  checked: 2026-12-23
  expect: ["JWT authorizer", "403 Forbidden"]
- url: https://docs.aws.amazon.com/cognito/latest/developerguide/what-is-amazon-cognito.html
  title: What is Amazon Cognito?
  checked: 2026-12-13
  expect:
  - user pools
  - identity pools
- url: https://docs.aws.amazon.com/cognito/latest/developerguide/amazon-cognito-user-pools-using-tokens-with-identity-providers.html
  title: Understanding user pool JSON web tokens (JWTs)
  checked: 2026-12-13
  expect:
  - id token
  - access token
  - refresh token
- url: https://docs.aws.amazon.com/cognito/latest/developerguide/cognito-identity.html
  title: Amazon Cognito identity pools
  checked: 2026-12-13
  expect:
  - identity pools
- url: https://docs.aws.amazon.com/cognito/latest/developerguide/role-based-access-control.html
  title: Role-based access control (Amazon Cognito)
  checked: 2026-12-13
  expect:
  - role
- url: https://docs.aws.amazon.com/apigateway/latest/developerguide/http-api-jwt-authorizer.html
  title: Controlling access to HTTP APIs with JWT authorizers
  checked: 2026-12-13
  expect:
  - jwt
---

:::brief App móvel precisa de login de usuários e credenciais AWS temporárias
Uma startup desenvolve um aplicativo móvel e um painel web. Os usuários precisam se cadastrar com e-mail, opcionalmente entrar com o Google e, depois, chamar uma API atrás do API Gateway. Alguns usuários também enviam fotos diretamente para a pasta deles no S3. A equipe não quer manter um banco de senhas, enviar e-mails de redefinição manualmente nem embutir chaves da AWS no aplicativo. O Amazon Cognito cobre as três coisas, mas as duas metades dele, **user pools** e **identity pools**, costumam ser confundidas.
:::

## Separar user pools e identity pools do Amazon Cognito

### Dois serviços diferentes com o mesmo nome

| | **User pool** | **Identity pool** (identidades federadas) |
|---|---|---|
| Finalidade | **Autenticação**: um diretório de usuários com cadastro e login | **Autorização para a AWS**: troca uma identidade por credenciais temporárias da AWS |
| Saída | **Tokens JWT** (ID, acesso, atualização) | **Credenciais da AWS** (chave de acesso, chave secreta, token de sessão) do STS |
| Usado para | Proteger suas próprias APIs e aplicações | Permitir que um cliente chame serviços da AWS diretamente (S3, DynamoDB, IoT) |
| Fontes de identidade | Usuários locais, provedores sociais (Google, Facebook, Apple, Amazon), provedores de identidade SAML e OIDC | User pools, social, SAML, OIDC, identidades autenticadas pelo desenvolvedor e, opcionalmente, **convidado (não autenticado)** |

A combinação padrão: os usuários fazem login em um **user pool**, depois apresentam o token a um **identity pool**, que devolve credenciais da AWS limitadas por um papel do IAM.

### User pools

Um user pool oferece uma experiência de login hospedada (login gerenciado) e APIs para cadastro, verificação de e-mail ou telefone, política de senhas, autenticação multifator (SMS, e-mail ou TOTP), recuperação de conta, atributos de usuário e grupos. Os **clientes de aplicação** (app clients) são as aplicações que usam o pool, cada uma com suas próprias configurações, fluxos OAuth permitidos, escopos e URLs de callback. Os **gatilhos do Lambda** estendem o fluxo: antes do cadastro, depois da confirmação, antes da geração do token (para adicionar ou alterar claims), autenticação personalizada.

Federação: você pode conectar um provedor de identidade externo (Google, SAML para um diretório corporativo, qualquer provedor OIDC). O usuário faz login no provedor, e o Cognito emite **os próprios tokens**, então a sua aplicação valida apenas um tipo de token.

### Tokens

Depois de um login bem-sucedido, o user pool devolve três JSON Web Tokens:

- **Token de ID**: claims sobre o **usuário** (e-mail, nome, `cognito:groups`). Ele prova quem fez login. Use-o no cliente ou para montar um perfil.
- **Token de acesso**: autoriza chamadas às APIs. Ele carrega escopos, grupos e um `client_id`. É o que um servidor de recursos deve aceitar.
- **Token de atualização**: um token de longa duração usado para obter novos tokens de ID e de acesso sem um novo login. Ele nunca é enviado às APIs.

Um JWT tem três partes em base64url: cabeçalho, payload (claims como `iss`, `sub`, `aud`, `exp`, `token_use`) e assinatura. Para **validar** um token, confira a assinatura com as chaves públicas publicadas pelo user pool (JWKS), o horário `exp`, o emissor (`iss`), que deve corresponder ao seu pool, e se `token_use` e o público (audience) ou o id do cliente são os esperados. O API Gateway faz isso por você quando você configura um autorizador. As durações dos tokens são configuráveis por cliente de aplicação, e os tokens de atualização duram muito mais do que os tokens de acesso e de ID.

### Proteger uma API com tokens

- **API REST**: adicione um **autorizador de user pool do Cognito** ao método. O API Gateway valida o token e passa as claims para o back-end no contexto da requisição (`event.requestContext.authorizer.claims`).
- **API HTTP**: adicione um **autorizador JWT** que aponta para a URL do emissor e para o público. Funciona com o Cognito e com qualquer provedor OIDC.
- Em uma API REST, um autorizador JWT também pode validar tokens de um provedor OIDC configurado. Defina o emissor e os públicos permitidos e exija um escopo OAuth no método. Um token expirado retorna 401. Um token válido sem o escopo exigido retorna 403.
- **Escopos refinados**: o método pode exigir escopos OAuth específicos.
- Um **autorizador Lambda** é a alternativa quando você precisa implementar uma lógica personalizada (veja a próxima lição).

### Identity pools: credenciais da AWS para clientes

Um identity pool mapeia cada identidade para um **papel do IAM**: um papel para usuários **autenticados** e outro para **convidados**. Regras podem escolher papéis diferentes conforme uma claim ou grupo do token (`cognito:preferred_role`). Os papéis guardam a política que limita o que o cliente pode fazer. Variáveis de política tornam a política específica por usuário:

```json
{
  "Effect": "Allow",
  "Action": ["s3:GetObject", "s3:PutObject"],
  "Resource": "arn:aws:s3:::user-photos/${cognito-identity.amazonaws.com:sub}/*"
}
```

Assim, cada usuário só consegue alcançar o prefixo do S3 com o nome do seu id de identidade.

### Cognito versus papéis do IAM versus IAM Identity Center

Use o **Cognito** para os clientes da sua aplicação. Use o **IAM Identity Center** (e a federação a partir do seu diretório corporativo) para a sua própria equipe fazer login no console e na CLI da AWS. Não crie um usuário do IAM para cada cliente.

- **Guardar o token de atualização de forma insegura.** Ele vale tanto quanto uma senha. Use o armazenamento seguro da plataforma.

## Validar claims e escopos JWT na API do backend

Crie um pool e um cliente de aplicação com a AWS CLI v2:

```bash
aws cognito-idp create-user-pool --pool-name shop-users \
  --auto-verified-attributes email \
  --policies 'PasswordPolicy={MinimumLength=12,RequireNumbers=true,RequireSymbols=true}'

aws cognito-idp create-user-pool-client --user-pool-id eu-west-1_AbC123 \
  --client-name web --no-generate-secret \
  --explicit-auth-flows ALLOW_USER_SRP_AUTH ALLOW_REFRESH_TOKEN_AUTH
```

Aplicações móveis e de navegador são **clientes públicos**: não conseguem guardar um segredo, então crie-as sem segredo de cliente e use o fluxo de código de autorização com PKCE. Aplicações do lado do servidor podem usar um segredo de cliente.

Faça o login de um usuário com o SDK (fluxo SRP, de senha remota segura, em que usuário e senha nunca trafegam em texto puro):

```python
import boto3
idp = boto3.client("cognito-idp")

resp = idp.initiate_auth(
    ClientId="3abc...", AuthFlow="USER_PASSWORD_AUTH",
    AuthParameters={"USERNAME": "ana@example.com", "PASSWORD": "••••"},
)
tokens = resp["AuthenticationResult"]     # IdToken, AccessToken, RefreshToken, ExpiresIn
```

(O fluxo `USER_PASSWORD_AUTH` precisa estar ativado no cliente de aplicação. Prefira SRP ou a interface de login hospedada.) Chame a API com o token de acesso:

```bash
curl -H "Authorization: Bearer $ACCESS_TOKEN" https://api.example.com/orders
```

Para uma API REST com autorizador do Cognito, o API Gateway rejeita um token ausente, expirado ou inválido com `401` antes de a sua função rodar. Dentro da função, leia o usuário a partir das claims:

```python
def handler(event, context):
    claims = event["requestContext"]["authorizer"]["claims"]
    user_id = claims["sub"]                       # stable unique id of the user
    groups = claims.get("cognito:groups", "")
    ...
```

Quando o token de acesso expira, o cliente usa o token de atualização com `AuthFlow="REFRESH_TOKEN_AUTH"` para obter outro. Para uploads diretos no S3, a aplicação envia o token de ID ao identity pool (`GetId`, depois `GetCredentialsForIdentity`) e recebe credenciais da AWS de curta duração, limitadas pelo papel por usuário descrito acima.

:::predict Um app web precisa autenticar usuários para chamar o API Gateway e fazer upload direto no S3 com credenciais IAM temporárias. Quais recursos do Cognito são necessários?
Use um user pool do Cognito para login e JWTs, e um identity pool para trocá-los por credenciais IAM temporárias.
:::

:::warning Evitar confundir tokens de autenticação com credenciais IAM temporárias
- **Misturar os dois pools.** Se você precisa de um JWT para a sua API, precisa de um user pool. Se precisa de credenciais da AWS em um cliente, precisa de um identity pool.
- **Enviar o token de ID a um servidor de recursos** que espera um token de acesso (ou o contrário). Verifique `token_use`.
- **Confiar em um token sem validá-lo.** Sempre verifique assinatura, expiração, emissor e público, ou deixe o API Gateway fazer isso.
- **Colocar um segredo de cliente em um aplicativo móvel ou de navegador.** Qualquer pessoa pode extraí-lo. Use um cliente público com PKCE.
- **Papel autenticado amplo demais.** Uma política única com `s3:*` sobre os dados de todos os usuários. Use variáveis de identidade para limitar o escopo.
- **Ativar acesso de convidado por padrão.** Permita identidades não autenticadas só quando necessário, e dê a esse papel quase nenhuma permissão.
:::

:::exam-lens Escolher user pool, identity pool ou ambos conforme o fluxo
- Decida entre user pool (autenticar, JWTs) e identity pool (credenciais da AWS), e como eles se combinam.
- Nomeie os três tokens e para que serve cada um. Saiba qual token uma API valida.
- Use autorizadores do Cognito (REST) ou autorizadores JWT (HTTP) para proteger APIs.
- Federe provedores sociais, SAML ou OIDC em um user pool.
- Limite os papéis do identity pool por usuário com variáveis de política.

Pontos principais:

- User pools autenticam usuários e emitem JWTs de ID, de acesso e de atualização.
- Identity pools trocam uma identidade por credenciais temporárias da AWS controladas por papéis do IAM.
- O API Gateway pode validar tokens do Cognito e de outros emissores JWT, então o seu código recebe claims verificadas.
- Clientes públicos usam PKCE e nenhum segredo. Tokens de atualização ficam no cliente.
- Use o Cognito para os clientes da aplicação e o IAM Identity Center para a sua equipe.
:::
