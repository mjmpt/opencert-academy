---
id: saa-l-1.3b
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-1.3]
lang: pt-br
title: "Criptografia de dados em trânsito: TLS, ACM, rotação de chaves e segredos"
summary: "Proteja dados em movimento com TLS e AWS Certificate Manager, imponha HTTPS e gerencie renovação de certificados e rotação de segredos."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/acm/latest/userguide/acm-overview.html
    title: "What is AWS Certificate Manager?"
    checked: 2026-12-23
    expect: ["certificate"]
  - url: https://docs.aws.amazon.com/kms/latest/developerguide/rotate-keys.html
    title: "Rotate AWS KMS keys"
    checked: 2026-12-23
    expect: ["rotat"]
  - url: https://docs.aws.amazon.com/secretsmanager/latest/userguide/intro.html
    title: "What is AWS Secrets Manager?"
    checked: 2026-12-23
    expect: ["secrets manager", "rotation"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/access-control-block-public-access.html
    title: "Blocking public access to your Amazon S3 storage"
    checked: 2026-12-23
    expect: ["block public access"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/acm/describe-certificate.html
    title: "Describe an ACM certificate with AWS CLI"
    checked: 2026-12-23
    expect: ["describe-certificate", "renewaleligibility"]
  - url: https://docs.aws.amazon.com/acm/latest/userguide/managed-renewal.html
    title: "Managed certificate renewal in AWS Certificate Manager"
    checked: 2026-12-23
    expect: ["managed renewal", "imported"]
  - url: https://docs.aws.amazon.com/acm/latest/userguide/export-public-certificate.html
    title: "Export an AWS Certificate Manager public certificate"
    checked: 2026-12-23
    expect: ["public certificate", "export"]
  - url: https://docs.aws.amazon.com/AmazonCloudFront/latest/DeveloperGuide/cnames-and-https-requirements.html
    title: "TLS certificate requirements for CloudFront"
    checked: 2026-12-23
    expect: ["us-east-1", "certificate"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Cenário

Um fornecedor SaaS atende clientes por HTTPS por meio de um Application Load Balancer e do CloudFront. No trimestre passado, um certificado expirado deixou a página de login fora do ar por três horas porque um desenvolvedor o havia enviado manualmente. A aplicação também fala com um banco de dados RDS por uma conexão sem criptografia, e as senhas do banco não mudam desde o lançamento do sistema. A equipe quer certificados que se renovem sozinhos, criptografia em cada salto e segredos com rotação automática.

## O que você precisa saber

### Criptografia em trânsito

Dados em trânsito atravessam redes entre os usuários e sua borda, entre suas camadas e entre seu site e a AWS. O TLS (Transport Layer Security) fornece confidencialidade, integridade e autenticação do servidor. Planeje a criptografia em quatro caminhos:

1. **Cliente para a borda**: HTTPS no CloudFront, ALB, NLB (listener TLS) ou API Gateway.
2. **Borda para a origem**: CloudFront para ALB ou S3 por HTTPS. Defina a política de protocolo de origem como HTTPS only.
3. **Entre camadas**: aplicação para banco de dados com TLS, aplicação para SQS ou S3 via endpoints HTTPS.
4. **Links híbridos**: Site-to-Site VPN (IPsec) criptografa o tráfego. O Direct Connect é privado, mas não é criptografado por padrão, então adicione uma VPN sobre ele ou use MACsec em conexões dedicadas compatíveis.

### AWS Certificate Manager

O ACM provisiona, armazena e renova certificados X.509 para uso com serviços da AWS. As opções incluem as escolhas abaixo.

| Tipo | Origem | Renovação | Onde você pode usar |
|---|---|---|---|
| Certificado público emitido pelo ACM | CA confiável da Amazon | Automática para certificados elegíveis validados por DNS | CloudFront, ALB, NLB, API Gateway, App Runner e outros serviços integrados |
| Certificado importado | Sua própria CA ou fornecedor | Você renova e reimporta | Mesmos serviços, mas a renovação é manual |
| Certificado privado (AWS Private CA) | Sua hierarquia de CA privada | Renovação gerenciada para certificados privados emitidos pelo ACM | Cargas de trabalho internas, dispositivos, malhas de serviços |

Certificados públicos do ACM são gratuitos para serviços integrados. Selecione a opção paga de certificado público exportável no momento da solicitação quando ele precisar ser instalado em infraestrutura gerenciada pelo cliente. O ACM pode renovar um certificado exportável elegível validado por DNS. Seu pipeline de implantação ainda precisa instalar o certificado renovado no servidor. Um certificado importado exige um processo separado de renovação e reimportação. A **validação DNS** com registro CNAME no Route 53 é preferida, pois permite ao ACM renovar sem ação humana. Para o CloudFront, o certificado deve ser solicitado em US East (N. Virginia). Para um ALB regional, ele deve estar na mesma Região do balanceador.

### Imposição de criptografia

- **S3**: uma política de bucket com `"Condition": {"Bool": {"aws:SecureTransport": "false"}}` e um Deny explícito bloqueia HTTP simples.
- **CloudFront**: política de protocolo do visualizador "Redirect HTTP to HTTPS" ou "HTTPS only".
- **ALB**: um listener HTTP na porta 80 que redireciona para 443 e uma política de segurança que desativa versões antigas do TLS.
- **RDS**: defina o parâmetro que exige SSL (`rds.force_ssl` para PostgreSQL, `require_secure_transport` para MySQL) e baixe o pacote CA da Região para que clientes verifiquem o servidor.
- **API Gateway** e URLs de função Lambda aceitam apenas HTTPS.

### Rotação de chaves e certificados

Para chaves KMS gerenciadas pelo cliente, a rotação automática cria novo material de chave em um cronograma (o padrão é anual, e você pode escolher de 90 a 2.560 dias). O ID da chave e o ARN permanecem os mesmos e o material antigo continua disponível para descriptografar dados anteriores. A rotação automática aplica-se a chaves simétricas com material gerado pelo KMS. Para chaves assimétricas, faça rotação manual criando uma nova chave e atualizando chamadores ou aliases conforme apropriado. Chaves simétricas elegíveis com material importado aceitam rotação sob demanda após importar novo material. Chaves gerenciadas pela AWS rotacionam automaticamente todos os anos, e chaves pertencentes à AWS conforme o cronograma da AWS.

### Segredos: Secrets Manager e Parameter Store

Senhas e chaves de API não pertencem a código, AMIs ou arquivos de ambiente. O **AWS Secrets Manager** armazena segredos criptografados com KMS, controla acesso com políticas do IAM e de recursos, replica segredos entre Regiões e faz rotação agendada usando rotação gerenciada compatível ou função Lambda. Ele possui modelos integrados de rotação para Amazon RDS, Aurora, Redshift e DocumentDB. O **Systems Manager Parameter Store** armazena configuração e segredos como String, StringList ou SecureString (KMS), com camada padrão gratuita, mas sem rotação nativa. Escolha Secrets Manager quando rotação e replicação entre Regiões importam, e Parameter Store para configuração simples a menor custo.

## Como funciona na prática

Correção para o fornecedor SaaS:

1. Solicite um certificado público no ACM para `app.example.com` usando validação DNS. No Route 53, escolha "Create records in Route 53" para que o registro de validação exista permanentemente.
2. Anexe o certificado ao listener HTTPS do ALB (e um segundo certificado em `us-east-1` ao CloudFront).
3. Defina a política de visualizador do CloudFront para redirecionar para HTTPS e a política de origem como HTTPS only.
4. Ative a imposição de SSL no grupo de parâmetros do RDS e atualize a string de conexão da aplicação para verificar o certificado do servidor.
5. Mova a senha do banco para o Secrets Manager. Habilite rotação a cada 30 dias usando o modelo RDS e faça a aplicação atualizar o segredo quando as credenciais mudarem.
6. Adicione um alarme do CloudWatch usando a métrica `DaysToExpiry` do ACM para certificados importados. Atribua um responsável pelo acompanhamento antes de encerrar a janela de mudança.

Adaptado do exemplo `describe-certificate` da AWS CLI. Substitua por um ARN de certificado da sua conta de treinamento e use uma função somente leitura com `acm:DescribeCertificate` nesse ARN. A consulta projeta apenas metadados do certificado.

```bash
aws acm describe-certificate \
  --region us-east-1 \
  --certificate-arn arn:aws:acm:us-east-1:111122223333:certificate/11111111-2222-4333-8444-555555555555 \
  --query 'Certificate.{Domain:DomainName,Type:Type,Status:Status,Expires:NotAfter,Renewal:RenewalEligibility}' \
  --output json
```

Registre a data de expiração e compare o ARN do certificado com o realmente anexado à distribuição do CloudFront. Verifique o listener de origem separadamente em sua Região. Um certificado público de outro emissor pode ainda aparecer como `ISSUED` no ACM enquanto permanece inelegível para renovação gerenciada pelo ACM. Um inventário de certificados e um alerta de vencimento são úteis nos dois casos.

Em um ensaio de treinamento, a verificação pública do visualizador passa, mas a sonda serviço para banco informa que não consegue verificar o nome do servidor. Mantenha o listener existente e ajuste o cliente de banco com o endpoint RDS e o pacote de confiança corretos. Depois repita a sonda a partir da sub-rede da aplicação antes de habilitar TLS obrigatório para toda a frota.

## Armadilhas comuns

- **Enviar certificados manualmente.** Eles expiram. Use certificados públicos do ACM com validação DNS.
- **Solicitar o certificado do CloudFront na Região errada.** Ele precisa estar em US East (N. Virginia).
- **Ignorar a opção de exportação na emissão.** Selecione previamente um certificado exportável para servidor autogerenciado ou use listener integrado ao ACM.
- **Assumir que o Direct Connect é criptografado.** Ele é privado, não criptografado.
- **Deixar senhas de banco no código.** Não podem rotacionar sem nova implantação. Use Secrets Manager.
- **Esquecer de atualizar clientes após rotação.** Aplicações devem buscar o segredo novamente e não guardá-lo em cache para sempre.

## Foco do exame

- Escolha o ACM para certificados gerenciados e conheça a regra de Região do CloudFront.
- Imponha HTTPS na borda, em políticas do S3 e em conexões de banco de dados.
- Adicione criptografia a links híbridos (VPN sobre Direct Connect).
- Escolha Secrets Manager para rotação automática e Parameter Store para configuração simples.
- Distinga rotação automática e manual do KMS.

## Resumo

- Criptografe cada salto: cliente para borda, borda para origem, camada para camada e links híbridos.
- O ACM emite e renova certificados para serviços integrados. A validação DNS mantém renovações automáticas.
- Imponha TLS com regras de listener, políticas de visualizador, `aws:SecureTransport` e parâmetros de banco de dados.
- Chaves KMS gerenciadas pelo cliente podem rotacionar automaticamente. Chaves assimétricas exigem substituição manual. Material simétrico importado elegível aceita rotação sob demanda.
- Secrets Manager rotaciona e replica segredos. Parameter Store é mais leve e sem rotação nativa.
- Direct Connect precisa de camada extra se criptografia for exigida.
