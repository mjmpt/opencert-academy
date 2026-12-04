---
id: saa-l-1.3b
exam: saa-c03
lang: pt-br
title: "Criptografia de dados em trânsito: TLS, ACM, rotação de chaves e segredos"
summary: "Proteja os dados em movimento com TLS e o AWS Certificate Manager, imponha HTTPS e gerencie a renovação de certificados e a rotação de segredos."
---

## Cenário

Um fornecedor de SaaS atende seus clientes por HTTPS por meio de um Application Load Balancer e do CloudFront. No último trimestre, um certificado vencido tirou a página de login do ar por três horas, porque um desenvolvedor o havia enviado manualmente. A aplicação também se comunica com um banco RDS por uma conexão sem criptografia, e as senhas do banco não foram trocadas desde o lançamento do sistema. A equipe quer certificados que se renovem sozinhos, criptografia em cada salto e segredos que sejam rotacionados.

## O que você precisa saber

### Criptografia em trânsito

Os dados em trânsito atravessam redes entre os usuários e a sua borda, entre as suas camadas e entre o seu site e a AWS. O TLS (Transport Layer Security) oferece confidencialidade, integridade e autenticação do servidor. Planeje a criptografia em quatro caminhos:

1. **Cliente até a borda**: HTTPS no CloudFront, ALB, NLB (listener TLS) ou API Gateway.
2. **Borda até a origem**: CloudFront até o ALB ou o S3 por HTTPS. Defina a política de protocolo da origem como somente HTTPS.
3. **Entre camadas**: aplicação até o banco de dados com TLS, aplicação até o SQS ou o S3 por endpoints HTTPS.
4. **Links híbridos**: a VPN Site-to-Site (IPsec) criptografa o tráfego. O Direct Connect é privado, mas não é criptografado por padrão, então adicione uma VPN sobre ele, ou use MACsec em conexões dedicadas compatíveis.

### AWS Certificate Manager

O ACM provisiona, armazena e renova certificados X.509 para uso com serviços da AWS. Existem dois tipos:

| Tipo | Origem | Renovação | Onde você pode usar |
|---|---|---|---|
| Certificado público emitido pelo ACM | AC confiável pela Amazon | Automática, desde que a validação por DNS ou e-mail continue funcionando | CloudFront, ALB, NLB, API Gateway, App Runner e outros serviços integrados |
| Certificado importado | Sua própria AC ou um fornecedor | Você renova e importa de novo | Os mesmos serviços, mas a renovação é manual |
| Certificado privado (AWS Private CA) | Sua hierarquia de AC privada | Renovação gerenciada para certificados privados emitidos pelo ACM | Cargas de trabalho internas, dispositivos, malhas de serviço |

Os certificados públicos do ACM são gratuitos para os serviços integrados. Eles não podem ser exportados para instalar em uma instância EC2, uma limitação que importa na prova: para um certificado em um servidor web dentro de uma instância, use uma opção exportável (um certificado público exportável pago, onde oferecido, um certificado privado ou um certificado importado) ou então termine o TLS em um balanceador de carga. A **validação por DNS**, com um registro CNAME no Route 53, é a preferida, porque permite que o ACM renove sem ação humana. Para o CloudFront, o certificado deve ser solicitado na região US East (N. Virginia). Para um ALB regional, ele deve estar na mesma Região do balanceador de carga.

### Impondo a criptografia

- **S3**: uma política de bucket com `"Condition": {"Bool": {"aws:SecureTransport": "false"}}` e uma negação explícita bloqueia HTTP simples.
- **CloudFront**: política de protocolo do visualizador "Redirect HTTP to HTTPS" ou "HTTPS only".
- **ALB**: um listener HTTP na porta 80 que redireciona para a 443, e uma política de segurança que desabilita versões antigas de TLS.
- **RDS**: defina o parâmetro que exige SSL (`rds.force_ssl` para PostgreSQL, `require_secure_transport` para MySQL) e baixe o pacote de CA da Região para que os clientes possam verificar o servidor.
- **API Gateway** e URLs de função Lambda aceitam apenas HTTPS.

### Rotação de chaves e certificados

Para chaves gerenciadas pelo cliente no KMS, a rotação automática cria novo material de chave em um cronograma (o padrão é a cada ano, e você pode escolher um período de 90 a 2.560 dias). O ID da chave e o ARN permanecem os mesmos, e o material antigo continua disponível para descriptografar dados mais antigos. A rotação automática se aplica a chaves simétricas com material gerado pelo KMS. Para material de chave importado e chaves assimétricas, a rotação é manual: você cria uma nova chave e aponta um alias para ela. As chaves gerenciadas pela AWS são rotacionadas automaticamente a cada ano, e as chaves de propriedade da AWS seguem o cronograma da AWS.

### Segredos: Secrets Manager e Parameter Store

Senhas e chaves de API não devem ficar no código, em AMIs ou em arquivos de ambiente. O **AWS Secrets Manager** armazena segredos criptografados com o KMS, controla o acesso com o IAM e políticas de recurso, replica segredos entre Regiões e os rotaciona em um cronograma com uma função Lambda. Ele tem modelos de rotação prontos para Amazon RDS, Aurora, Redshift e DocumentDB. O **Parameter Store** do Systems Manager armazena configurações e segredos como String, StringList ou SecureString (KMS), com um nível padrão gratuito, mas não tem rotação nativa. Escolha o Secrets Manager quando a rotação e a replicação entre Regiões forem importantes, e o Parameter Store para configurações simples com custo menor.

## Como funciona na prática

Correção para o fornecedor de SaaS:

1. Solicite um certificado público no ACM para `app.example.com` usando validação por DNS. No Route 53, escolha "Create records in Route 53" para que o registro de validação fique disponível permanentemente.
2. Anexe o certificado ao listener HTTPS do ALB (e um segundo certificado em `us-east-1` para o CloudFront).
3. Defina a política de visualizador do CloudFront para redirecionar para HTTPS e a política de origem para somente HTTPS.
4. Ative a imposição de SSL no grupo de parâmetros do RDS e atualize a string de conexão da aplicação para verificar o certificado do servidor.
5. Mova a senha do banco para o Secrets Manager. Ative a rotação a cada 30 dias usando o modelo do RDS, e faça a aplicação buscar o segredo na inicialização.
6. Adicione um alarme do Amazon EventBridge ou do CloudWatch sobre a métrica `DaysToExpiry` do ACM para os certificados importados.

```bash
aws acm request-certificate --domain-name app.example.com --validation-method DNS
aws secretsmanager rotate-secret --secret-id prod/app/db --rotation-lambda-arn arn:aws:lambda:eu-west-1:111122223333:function:SecretsManagerRDSRotation --rotation-rules AutomaticallyAfterDays=30
```

O código da aplicação busca o valor atual, para que continue funcionando após cada rotação:

```python
import boto3, json
secret = boto3.client("secretsmanager").get_secret_value(SecretId="prod/app/db")
creds = json.loads(secret["SecretString"])
```

## Armadilhas comuns

- **Enviar certificados manualmente.** Eles vencem. Use certificados públicos do ACM com validação por DNS.
- **Solicitar o certificado do CloudFront na Região errada.** Ele precisa estar em US East (N. Virginia).
- **Tentar exportar um certificado público do ACM para um servidor EC2.** Termine o TLS em um balanceador de carga ou use um certificado que você possa instalar.
- **Supor que o Direct Connect é criptografado.** Ele é privado, não criptografado.
- **Deixar senhas de banco codificadas no código.** Elas não podem ser rotacionadas sem reimplantações. Use o Secrets Manager.
- **Esquecer de atualizar os clientes após a rotação.** As aplicações devem buscar o segredo novamente e não guardá-lo em cache para sempre.

## Foco do exame

- Escolha o ACM para certificados gerenciados e conheça a regra de Região do CloudFront.
- Imponha HTTPS na borda, nas políticas do S3 e nas conexões com o banco de dados.
- Adicione criptografia aos links híbridos (VPN sobre o Direct Connect).
- Escolha o Secrets Manager para rotação automática e o Parameter Store para configurações simples.
- Distinga a rotação automática e a manual de chaves do KMS.

## Resumo

- Criptografe cada salto: cliente até a borda, borda até a origem, camada até camada e links híbridos.
- O ACM emite e renova certificados para serviços integrados. A validação por DNS mantém as renovações automáticas.
- Imponha TLS com regras de listener, políticas de visualizador, `aws:SecureTransport` e parâmetros do banco.
- Chaves gerenciadas pelo cliente no KMS podem rotacionar automaticamente. Chaves importadas e assimétricas rotacionam manualmente.
- O Secrets Manager rotaciona e replica segredos. O Parameter Store é mais leve e não tem rotação nativa.
- O Direct Connect precisa de uma camada extra se a criptografia for exigida.
