---
id: saa-l-1.1b
exam: saa-c03
lang: pt-br
title: "Funções, STS e acesso entre contas: controle de acesso baseado em funções"
summary: "Use funções do IAM, o AWS STS, a troca de funções, IDs externos e políticas baseadas em recurso para dar acesso temporário e restrito dentro e entre contas."
---

## Cenário

Um varejista mantém as cargas de trabalho de produção em uma conta da AWS e a equipe de análise de dados em outra. A equipe de análise precisa de acesso de leitura a um bucket S3 de produção e a uma tabela do DynamoDB, e um fornecedor terceirizado de monitoramento precisa de acesso somente leitura às métricas do CloudWatch. A configuração atual tem um usuário do IAM para cada analista em produção, com chaves compartilhadas em um canal de chat. A equipe de segurança quer que todo acesso seja temporário, auditável e removível em uma única etapa.

## O que você precisa saber

### O que é uma função

Uma função do IAM tem dois tipos de política. A **política de permissões** diz o que a função pode fazer. A **política de confiança** (uma política baseada em recurso na própria função) diz quem pode assumi-la. Uma função não tem senha nem chaves de acesso de longo prazo. Um principal que assume a função chama o AWS Security Token Service (STS), e o STS devolve credenciais temporárias: um ID de chave de acesso, uma chave de acesso secreta e um token de sessão, válidos por um tempo limitado. A duração padrão de uma sessão do `AssumeRole` é de uma hora, e a duração máxima da sessão da função pode ser configurada (até 12 horas).

O principal que assume uma função pode ser um usuário ou uma função do IAM na mesma conta, um principal de outra conta, um serviço da AWS (por exemplo, o serviço Lambda ou o EC2) ou um provedor de identidade externo, por meio de federação.

### Operações do STS que você deve reconhecer

| API | Usada para |
|---|---|
| `AssumeRole` | Um principal da sua conta ou de outra conta assume uma função. É a chamada comum para acesso entre contas. |
| `AssumeRoleWithSAML` | Um usuário autenticado por um provedor de identidade SAML 2.0 assume uma função. |
| `AssumeRoleWithWebIdentity` | Um usuário autenticado por um provedor de identidade web (por exemplo, OIDC) assume uma função. O Amazon Cognito encapsula isso para aplicativos móveis e web. |
| `GetSessionToken` | Um usuário do IAM obtém credenciais temporárias, muitas vezes para comprovar o MFA. |
| `GetFederationToken` | Um broker personalizado obtém credenciais para um usuário federado. |

### Funções de serviço, perfis de instância e funções vinculadas a serviço

Uma **função de serviço** é uma função que um serviço da AWS assume para agir na sua conta, por exemplo, uma função que o CloudFormation usa para criar recursos. Um **perfil de instância** é o contêiner que passa uma função para uma instância do EC2, de modo que a aplicação lê as credenciais no serviço de metadados da instância e nunca armazena chaves. As funções Lambda têm uma função de execução. As tarefas do ECS têm uma função de tarefa. Uma **função vinculada a serviço** é predefinida por um serviço, é criada para você, e você não pode alterar as permissões dela. Os pods do EKS podem obter funções para contas de serviço, então cada carga de trabalho tem as próprias permissões.

### Acesso entre contas com funções

Há duas maneiras de permitir que outra conta use um recurso.

1. **Função na conta do recurso.** A conta de produção cria uma função cuja política de confiança indica a conta de análise (ou uma função específica dela). Os analistas assumem essa função, e a política de permissões limita o que eles podem ler. A política baseada em identidade deles na conta de análise também precisa permitir `sts:AssumeRole` sobre o ARN dessa função. Ao assumir a função, eles abrem mão das permissões originais durante a sessão e usam apenas as permissões da função.
2. **Política baseada em recurso.** Alguns serviços permitem informar diretamente um principal de outra conta na política do recurso (política de bucket do S3, política de fila do SQS, política de chave do KMS, política de tópico do SNS, política de recurso do Lambda). O chamador mantém a própria identidade e as próprias permissões. Em uma requisição entre contas, os dois lados precisam permitir: a política do recurso na conta dona e uma política baseada em identidade na conta do chamador.

As funções são adequadas quando uma pessoa ou uma ferramenta precisa de vários serviços na outra conta. As políticas baseadas em recurso são adequadas para um único recurso que muitas contas usam, ou para serviços em que o chamador deve manter a própria identidade, por exemplo, um bucket do S3 que recebe logs de várias contas.

### Terceiros e o problema do delegado confuso

Quando um fornecedor assume uma função na sua conta, existe um risco chamado **delegado confuso** (confused deputy): outro cliente do mesmo fornecedor poderia enganar o fornecedor para usar o ARN da função dele contra a sua conta. A defesa é o **ID externo** (external ID). Você gera um valor único, adiciona uma condição `sts:ExternalId` à política de confiança e entrega esse valor ao fornecedor. O fornecedor deve apresentá-lo ao assumir a função. No mesmo espírito, use as condições `aws:SourceArn` e `aws:SourceAccount` quando um serviço da AWS agir em seu nome.

### Troca de funções no console

Um usuário que entrou com uma conta pode trocar para uma função em outra conta. O console mostra a função ativa no banner, e o usuário pode voltar. O CloudTrail registra as chamadas `AssumeRole` com a identidade original, então você pode rastrear quem fez o quê. Definir um nome de sessão ou exigir `sts:SourceIdentity` ajuda a manter esse rastro claro.

### Limitando quem pode assumir uma função

As condições da política de confiança podem exigir MFA (`aws:MultiFactorAuthPresent`), limitar à sua organização (`aws:PrincipalOrgID`) e restringir a principais nomeados. Prefira nomear uma função ou uma organização, e evite confiar na raiz inteira de uma conta, a menos que você também controle o que os administradores dessa conta delegam.

## Como funciona na prática

Objetivo: os analistas da conta `222233334444` leem o bucket `orders-prod` da conta de produção `111122223333`.

Política de confiança da função de produção `AnalyticsReadOnly`:

```json
{
  "Version": "2012-10-17",
  "Statement": [{
    "Effect": "Allow",
    "Principal": { "AWS": "arn:aws:iam::222233334444:role/AnalystsFederated" },
    "Action": "sts:AssumeRole",
    "Condition": { "Bool": { "aws:MultiFactorAuthPresent": "true" } }
  }]
}
```

Política de permissões da mesma função:

```json
{
  "Version": "2012-10-17",
  "Statement": [{
    "Effect": "Allow",
    "Action": ["s3:GetObject", "s3:ListBucket"],
    "Resource": ["arn:aws:s3:::orders-prod", "arn:aws:s3:::orders-prod/*"]
  }]
}
```

Um analista então executa:

```bash
aws sts assume-role \
  --role-arn arn:aws:iam::111122223333:role/AnalyticsReadOnly \
  --role-session-name asmith-q3-report
```

A resposta contém credenciais temporárias que expiram. Para remover o acesso, exclua a relação de confiança ou a função. Não existe chave em lugar nenhum, então não há nada para procurar.

Para o fornecedor de monitoramento, crie uma função com `CloudWatchReadOnlyAccess` e uma política de confiança que indique a conta do fornecedor, com uma condição `StringEquals` sobre `sts:ExternalId`. Envie o ID externo por um canal seguro e nunca o reutilize entre fornecedores.

## Armadilhas comuns

- **Ter só metade da permissão entre contas.** Uma política de confiança da função sem um allow na conta do chamador (ou uma política de bucket sem um allow para o chamador) ainda falha. Verifique os dois lados.
- **Chaves para terceiros.** Não crie usuários do IAM para fornecedores. Use uma função com ID externo.
- **Sessões longas por padrão.** Mantenha as sessões curtas, a menos que um trabalho realmente precise de mais tempo, e lembre que sessões de funções encadeadas são limitadas a uma hora.
- **Confiar com folga demais na conta root de outra conta.** Qualquer administrador dessa conta pode então delegar acesso. Nomeie uma função específica sempre que puder.
- **Confundir confiança com permissões.** A política de confiança decide quem pode assumir. A política de permissões decide o que a sessão pode fazer.
- **Copiar credenciais de instância à mão.** Use o perfil de instância. Nunca copie credenciais de uma função para um arquivo.

## Foco do exame

- Escolha funções com credenciais temporárias em vez de usuários do IAM para cargas de trabalho, acesso entre contas e terceiros.
- Explique a política de confiança versus a política de permissões, e quando um ID externo é obrigatório.
- Escolha entre uma função entre contas e uma política baseada em recurso.
- Identifique a chamada do STS que corresponde a SAML, identidade web e acesso comum entre contas.
- Projete um controle de acesso baseado em funções que possa ser auditado pelo CloudTrail.

## Resumo

- Uma função tem uma política de confiança (quem) e permissões (o quê). O STS emite credenciais temporárias.
- O EC2 usa perfis de instância, o Lambda usa funções de execução, o ECS usa funções de tarefa.
- O acesso entre contas funciona por meio de uma função que pode ser assumida ou de uma política baseada em recurso, e as duas contas precisam permitir.
- Use um ID externo para terceiros, para evitar o problema do delegado confuso.
- Condições na política de confiança (MFA, ID da organização, ARN de origem) restringem quem pode assumir uma função.
- O acesso temporário pode ser removido em uma única etapa, e o CloudTrail registra cada assunção.
