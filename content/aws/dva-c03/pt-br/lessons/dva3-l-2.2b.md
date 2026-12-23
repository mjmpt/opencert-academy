---
id: dva3-l-2.2b
exam: dva-c03
exam_version: DVA-C03, in use beginning 2026-12-01
objective_ids:
- dva3-2.2
lang: pt-br
title: 'Gerenciando dados sensíveis no código: Secrets Manager, Parameter Store e AppConfig'
summary: 'Mantenha senhas, chaves de API e configurações fora do código-fonte: AWS Secrets Manager com rotação, Systems Manager Parameter Store SecureString, AWS AppConfig e cache de segredos no Lambda.'
sources:
- url: https://docs.aws.amazon.com/secretsmanager/latest/userguide/intro.html
  title: What is AWS Secrets Manager?
  checked: 2026-12-13
  expect:
  - secret
  - rotation
- url: https://docs.aws.amazon.com/secretsmanager/latest/userguide/rotating-secrets.html
  title: Rotate AWS Secrets Manager secrets
  checked: 2026-12-13
  expect:
  - rotation
  - lambda
- url: https://docs.aws.amazon.com/systems-manager/latest/userguide/systems-manager-parameter-store.html
  title: AWS Systems Manager Parameter Store
  checked: 2026-12-13
  expect:
  - securestring
  - parameter
- url: https://docs.aws.amazon.com/systems-manager/latest/userguide/parameter-store-advanced-parameters.html
  title: Managing parameter tiers (Parameter Store)
  checked: 2026-12-13
  expect:
  - advanced
- url: https://docs.aws.amazon.com/secretsmanager/latest/userguide/retrieving-secrets_lambda.html
  title: Use AWS Secrets Manager secrets in AWS Lambda functions
  checked: 2026-12-13
  expect:
  - extension
  - cache
- url: https://docs.aws.amazon.com/appconfig/latest/userguide/what-is-appconfig.html
  title: What is AWS AppConfig?
  checked: 2026-12-13
  expect:
  - feature flag
  - rollback
- url: https://docs.aws.amazon.com/AmazonCloudWatch/latest/logs/mask-sensitive-log-data.html
  title: Help protect sensitive log data with masking (CloudWatch Logs)
  checked: 2026-12-13
  expect:
  - audit and mask sensitive data
  - logs:Unmask
  - not masked
---

:::brief A rotação da senha do banco quebra workers com segredos em cache
Uma revisão de segurança de um serviço de pagamentos encontrou três problemas. A senha do banco de dados está em um arquivo `config.py` no repositório. Uma chave de API de um fornecedor externo fica em uma variável de ambiente do Lambda, em texto puro, e não é trocada há dois anos. Uma chave de funcionalidade que ativa um novo fluxo de checkout é um `if` fixo no código, então desligá-la durante um incidente exige uma implantação completa. O chamado pede para tirar os segredos do código, rotacionar a senha do banco de dados automaticamente e permitir alterar a chave de funcionalidade sem uma nova versão. Esta lição trata dos três serviços da AWS que resolvem esses problemas e de como um desenvolvedor lê deles com segurança.
:::

## Comparar Secrets Manager, Parameter Store e AppConfig

### O que conta como dado sensível

Dados sensíveis em código de aplicação incluem credenciais de banco de dados, chaves de API e segredos de cliente OAuth, chaves de assinatura, strings de conexão com senhas embutidas e dados pessoais que a aplicação manipula (nomes, e-mails, dados de cartão). O objetivo do desenvolvedor tem três partes: manter os segredos fora do código-fonte e dos artefatos de build, recuperá-los em tempo de execução com privilégio mínimo e proteger valores sensíveis em logs e saídas (mascaramento e sanitização). Um segredo que foi para o histórico do Git continua lá mesmo depois que um commit posterior o apaga, então a correção para um vazamento é sempre a **rotação**, e não apenas a exclusão.

### AWS Secrets Manager

O Secrets Manager armazena segredos (texto ou pares chave-valor em JSON), criptografa-os com uma chave do AWS KMS, controla o acesso com IAM e políticas de recurso, e registra cada recuperação no AWS CloudTrail. Seus principais recursos para desenvolvedores são:

- **Rotação**: o Secrets Manager pode rotacionar um segredo de acordo com uma programação. Para credenciais do Amazon RDS, Aurora, Redshift e DocumentDB existem opções de rotação gerenciada. Para outros segredos, a rotação executa uma **função Lambda de rotação** que você escreve ou obtém dos modelos da AWS. A função segue quatro etapas: criar uma nova versão do segredo, configurá-la no banco de dados ou serviço, testá-la e, por fim, mover o rótulo `AWSCURRENT` para a nova versão.
- **Versões e rótulos de estágio**: cada segredo tem versões. `AWSCURRENT` marca a versão que os clientes devem usar, `AWSPREVIOUS` a versão anterior a ela, e `AWSPENDING` a versão que está sendo rotacionada. Clientes que sempre pedem `AWSCURRENT` recebem o novo valor sem mudança de código.
- **O acesso entre contas** funciona com uma política de recurso no segredo, mais uma chave do KMS gerenciada pelo cliente cuja política de chave permite a outra conta (a chave gerenciada pela AWS não pode ser compartilhada).
- **Recuperação**: `GetSecretValue` pelo SDK. Para evitar uma chamada de API por requisição, guarde o valor em cache: as bibliotecas de cache do SDK da AWS, ou a **AWS Parameters and Secrets Lambda Extension**, que roda dentro do ambiente de execução do Lambda e entrega os valores em cache por um endpoint HTTP local.

### Systems Manager Parameter Store

O Parameter Store guarda valores de configuração em uma hierarquia, como `/payments/prod/db/host`. Os tipos de parâmetro são `String`, `StringList` e `SecureString`. Um valor **SecureString** é criptografado com uma chave do KMS, e você o lê já descriptografado com `GetParameter --with-decryption`, o que exige as permissões `ssm:GetParameter` e `kms:Decrypt`. Os parâmetros vêm em dois níveis: **Standard** (sem custo extra, valores menores) e **Advanced** (valores maiores, políticas de parâmetro como expiração, e cobrança por parâmetro). O Parameter Store não tem rotação integrada. Equipes costumam guardar configurações que não são segredos no Parameter Store, e segredos que precisam de rotação no Secrets Manager. Modelos do CloudFormation podem referenciar os dois com referências dinâmicas (`{{resolve:ssm:<parameter-name>}}` e `{{resolve:secretsmanager:<secret-name>}}`), o que mantém os valores fora do texto do modelo.

### AWS AppConfig

O AWS AppConfig, um recurso do Systems Manager, implanta **configuração de aplicação e chaves de funcionalidade** em aplicações em execução, sem uma implantação de código. Você cria uma aplicação, um ambiente (por exemplo `prod`) e um perfil de configuração (chaves de funcionalidade ou JSON ou YAML livre). Uma **estratégia de implantação** controla a velocidade com que a nova configuração chega aos clientes (por exemplo, linear em 10 minutos com tempo de observação), e o AppConfig pode reverter automaticamente se um alarme do CloudWatch disparar durante a implantação. Validadores (um esquema JSON ou uma função Lambda) rejeitam uma configuração ruim antes de ela ser enviada. As aplicações buscam a configuração pela API de dados do AppConfig, ou, no Lambda, pela extensão Lambda do AppConfig, que a guarda em cache.

### Como escolher entre eles

| Necessidade | Melhor opção | Motivo |
|---|---|---|
| Senha de banco de dados que precisa rotacionar | Secrets Manager | Rotação integrada com Lambda, rótulos de estágio |
| Chave de API de terceiros compartilhada por vários serviços | Secrets Manager | Política de recurso, acesso entre contas, trilha de auditoria |
| Configurações que não são segredos (nomes de host, nomes de tabela) | Parameter Store String | Hierarquia, sem custo extra no nível Standard |
| Valor secreto sem necessidade de rotação, com custo baixo | Parameter Store SecureString | Criptografia com KMS, controle com IAM |
| Chaves de funcionalidade e interruptores em tempo de execução | AWS AppConfig | Liberação gradual, validação, reversão por alarme |
| Valor necessário só no momento da implantação em um modelo | Referência dinâmica do CloudFormation | Valor nunca armazenado no modelo |

### Variáveis de ambiente e seus limites

As variáveis de ambiente do Lambda são criptografadas em repouso com uma chave do KMS, mas qualquer pessoa com permissão para ver a configuração da função pode lê-las, e elas aparecem em ferramentas que exportam as configurações da função. Elas servem para configurações que não são segredos, como o nome de uma tabela. Para um segredo, guarde uma **referência** (o nome ou o ARN do segredo) na variável de ambiente e busque o valor em tempo de execução.

### Mantendo dados sensíveis fora dos logs

Logs estruturados ajudam na depuração, mas uma linha de log que imprime uma requisição inteira pode vazar tokens, senhas ou dados pessoais. Mascare campos antes de registrar (por exemplo, mantenha apenas os quatro últimos dígitos de um cartão), nunca registre o cabeçalho `Authorization`, e use **políticas de proteção de dados** do CloudWatch Logs para detectar e mascarar padrões de dados sensíveis nos grupos de logs. Não devolva stack traces com segredos para clientes da API.

### Mascarar dados sensíveis nos logs

Trate logs como outro armazenamento de dados. Remova dados pessoais e de saúde desnecessários antes de registrá-los. As políticas de proteção de dados do CloudWatch Logs podem auditar e mascarar identificadores gerenciados ou personalizados selecionados nos eventos ingeridos. O mascaramento ocorre nos pontos de saída compatíveis, enquanto principais com `logs:Unmask` podem ver os dados originais. A política não mascara eventos ingeridos antes de sua configuração, e a detecção depende dos identificadores e padrões selecionados. Mantenha a minimização na aplicação e o controle de acesso.

- Aplicação: omitir ou redigir campos antes de registrar
- CloudWatch Logs: auditar e mascarar identificadores selecionados na ingestão
- IAM: limitar logs:Unmask a responsáveis aprovados

## Fazer cache de segredos com cuidado e renovar em falha de autenticação

A equipe corrige cada problema encontrado.

**1. Mover a senha do banco de dados para o Secrets Manager com rotação.**

```bash
aws secretsmanager create-secret \
  --name payments/prod/db \
  --secret-string '{"username":"app","password":"<generated>","host":"payments.cluster-abc.eu-west-1.rds.amazonaws.com"}'

aws secretsmanager rotate-secret \
  --secret-id payments/prod/db \
  --rotation-lambda-arn arn:aws:lambda:eu-west-1:111122223333:function:rds-rotation \
  --rotation-rules '{"ScheduleExpression":"rate(30 days)"}'
```

O perfil de execução da função recebe apenas esta permissão (mais `kms:Decrypt` na chave, se ela for gerenciada pelo cliente):

```json
{
  "Effect": "Allow",
  "Action": "secretsmanager:GetSecretValue",
  "Resource": "arn:aws:secretsmanager:eu-west-1:111122223333:secret:payments/prod/db-*"
}
```

**2. Ler a partir do Lambda com cache.** Com a AWS Parameters and Secrets Lambda Extension adicionada como layer, a função lê pelo endpoint local, e a extensão atualiza o cache de acordo com o tempo de vida (TTL):

```python
import json, os, urllib.request

PORT = os.environ.get("PARAMETERS_SECRETS_EXTENSION_HTTP_PORT", "2773")
URL = f"http://localhost:{PORT}/secretsmanager/get?secretId=payments/prod/db"

def get_db_secret():
    req = urllib.request.Request(URL)
    req.add_header("X-Aws-Parameters-Secrets-Token", os.environ["AWS_SESSION_TOKEN"])
    with urllib.request.urlopen(req) as r:
        return json.loads(json.loads(r.read())["SecretString"])
```

Sem a extensão, a mesma ideia funciona com o SDK: chame `get_secret_value` uma vez fora do handler e busque o valor de novo quando houver falha de autenticação, para que uma rotação não quebre a função em execução.

**3. Substituir a variável com a chave de API em texto puro.** A chave passa para o Secrets Manager. A variável de ambiente do Lambda passa a guardar apenas `API_KEY_SECRET=payments/prod/partner-key`. A chave antiga é revogada com o fornecedor, porque ela foi exposta.

**4. Mover a chave de funcionalidade para o AppConfig.** Um perfil de chave de funcionalidade `checkout` guarda `{"newFlow": {"enabled": false}}`. A equipe implanta a mudança para `true` com uma estratégia linear e um alarme do CloudWatch na taxa de erros do checkout. Se o alarme disparar, o AppConfig reverte a chave sem uma nova versão de código.

**5. Configurações que não são segredos.** Os nomes de tabela e a URL base da API do fornecedor vão para o Parameter Store em `/payments/prod/`, lidos uma vez no cold start com `get_parameters_by_path`.

:::predict Qual serviço AWS adiciona rotação automática integrada e gestão entre contas para segredos?
O AWS Secrets Manager fornece fluxos de rotação integrados (via Lambda) junto com criptografia KMS e políticas de recursos.
:::

:::warning Evitar segredos em texto claro em variáveis de ambiente sem revisão
- **Apagar do código um segredo vazado sem rotacioná-lo.** Ele continua no histórico do repositório e nos artefatos de build antigos. Rotacione primeiro e depois faça a limpeza.
- **Buscar o segredo a cada requisição.** Isso aumenta a latência, o custo e o risco de throttling. Guarde-o em cache com o cache do SDK ou a extensão do Lambda, e busque de novo em caso de falha.
- **Conceder `secretsmanager:*` em `*`.** Restrinja o perfil ao ARN do segredo e apenas a `GetSecretValue`. Adicione `kms:Decrypt` somente para a chave que protege o segredo.
- **Compartilhar um segredo entre contas com a chave gerenciada pela AWS.** O acesso entre contas exige uma chave do KMS gerenciada pelo cliente.
- **Ler um SecureString sem descriptografar.** A chamada devolve o texto cifrado, a menos que você passe `WithDecryption`, e o perfil também precisa de `kms:Decrypt`.
- **Registrar eventos inteiros.** Tokens e dados pessoais acabam no CloudWatch Logs. Mascare os campos e use políticas de proteção de dados.
:::

:::exam-lens Escolher Secrets Manager versus Parameter Store versus AppConfig
- Escolha o Secrets Manager quando o cenário mencionar rotação, credenciais do RDS ou segredos entre contas; escolha o Parameter Store para configuração hierárquica e valores SecureString de baixo custo.
- Escolha o AppConfig para chaves de funcionalidade e mudanças de configuração sem nova implantação, com liberação gradual e reversão.
- Saiba como uma função Lambda lê segredos de forma eficiente (cache, extensão) e quais permissões de IAM e KMS ela precisa.
- Reconheça que variáveis de ambiente servem para configurações que não são segredos, e que segredos no código ou em variáveis devem ser movidos e rotacionados.
- Saiba como manter dados sensíveis fora dos logs e das respostas.

Pontos principais:

- Segredos ficam no Secrets Manager ou no Parameter Store SecureString, nunca no código, em modelos ou em variáveis de ambiente simples.
- O Secrets Manager adiciona rotação por meio de uma função Lambda, rótulos de estágio e compartilhamento entre contas com uma chave gerenciada pelo cliente.
- O Parameter Store guarda configuração hierárquica nos níveis Standard ou Advanced; SecureString usa o KMS.
- O AppConfig implanta chaves de funcionalidade e configurações de forma gradual, com validação e reversão baseada em alarme.
- Guarde segredos em cache em tempo de execução e conceda apenas `GetSecretValue` e `kms:Decrypt` nos recursos específicos.
- Mascare valores sensíveis nos logs e rotacione qualquer segredo que tenha vazado.
:::
