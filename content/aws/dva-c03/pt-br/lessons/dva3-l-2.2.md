---
id: dva3-l-2.2
exam: dva-c03
exam_version: DVA-C03, in use beginning 2026-12-01
objective_ids:
- dva3-2.2
lang: pt-br
title: 'AWS KMS: chaves, criptografia de envelope e políticas de chave'
summary: Tipos de chave do KMS, políticas de chave e concessões (grants), as chamadas Encrypt e GenerateDataKey, criptografia de envelope, contexto de criptografia e rotação.
sources:
- url: https://docs.aws.amazon.com/kms/latest/developerguide/concepts.html
  title: AWS Key Management Service concepts
  checked: 2026-12-13
  expect:
  - kms key
  - data key
- url: https://docs.aws.amazon.com/kms/latest/developerguide/kms-cryptography.html
  title: Cryptographic details of AWS KMS
  checked: 2026-12-13
  expect:
  - envelope encryption
- url: https://docs.aws.amazon.com/kms/latest/APIReference/API_Encrypt.html
  title: Encrypt (AWS KMS API reference)
  checked: 2026-12-13
  expect:
  - 4,096 bytes
- url: https://docs.aws.amazon.com/kms/latest/developerguide/key-policies.html
  title: Key policies in AWS KMS
  checked: 2026-12-13
  expect:
  - key policy
- url: https://docs.aws.amazon.com/kms/latest/developerguide/encrypt_context.html
  title: Encryption context (AWS KMS)
  checked: 2026-12-13
  expect:
  - encryption context
- url: https://docs.aws.amazon.com/kms/latest/developerguide/rotate-keys.html
  title: Rotating AWS KMS keys
  checked: 2026-12-13
  expect:
  - rotation period
- url: https://docs.aws.amazon.com/acm/latest/userguide/acm-overview.html
  title: What is AWS Certificate Manager?
  checked: 2026-12-13
  expect:
  - creating, storing, and renewing
  - regional resources
- url: https://docs.aws.amazon.com/privateca/latest/userguide/PcaWelcome.html
  title: What is AWS Private CA?
  checked: 2026-12-13
  expect:
  - private certificate authority
  - private CAs
- url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/ec2-key-pairs.html
  title: Amazon EC2 key pairs and Amazon EC2 instances
  checked: 2026-12-13
  expect:
  - private key
  - no way to recover a private key
- url: https://docs.aws.amazon.com/kms/latest/developerguide/infrastructure-security.html
  title: Infrastructure security in AWS Key Management Service
  checked: 2026-12-13
  expect:
  - requires TLS 1.2
  - recommends TLS 1.3
- url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/UsingEncryptionInTransit.html
  title: Protecting data in transit with encryption (Amazon S3)
  checked: 2026-12-13
  expect:
  - HTTP transmits data in plain text
  - aws:SecureTransport
- url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/UsingClientSideEncryption.html
  title: Protecting data by using client-side encryption (Amazon S3)
  checked: 2026-12-13
  expect:
  - encrypting your data locally
  - Amazon S3 receives your objects already encrypted
- url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/UsingEncryption.html
  title: Protecting data with encryption (Amazon S3)
  checked: 2026-12-13
  expect:
  - Server-side encryption
  - encrypts your objects before saving them
---

:::brief A descriptografia falha porque a política da chave omite a role da aplicação
Uma aplicação de saúde guarda documentos de pacientes no S3 e alguns tokens pequenos no DynamoDB. O auditor faz três perguntas: quem pode descriptografar estes dados, dá para provar que cada descriptografia foi feita por um serviço autorizado, e o que acontece quando uma chave é rotacionada? Um desenvolvedor tentou criptografar um arquivo de 2 MB chamando diretamente a API `Encrypt` do KMS e recebeu um erro. Você vai aprender como funcionam as chaves do KMS, por que dados grandes precisam de criptografia de envelope e como as políticas de chave decidem o acesso.
:::

## Usar chaves AWS KMS, criptografia de envelope e políticas de chave

### Chaves do KMS

O AWS Key Management Service (KMS) cria e controla chaves criptográficas. O principal recurso é a **chave do KMS** (antes chamada de customer master key, CMK). O material da chave nunca sai do KMS sem criptografia: você envia os dados ao KMS para criptografá-los ou descriptografá-los, e o KMS verifica as permissões e registra a chamada no CloudTrail.

| Tipo | Quem gerencia | Observações |
|---|---|---|
| **Chaves de propriedade da AWS** | A AWS, compartilhadas entre contas | Invisíveis para você, gratuitas, sem controle de auditoria |
| **Chaves gerenciadas pela AWS** (`aws/s3`, `aws/dynamodb`) | A AWS, na sua conta | Criadas por um serviço quando você usa criptografia pela primeira vez, rotacionadas pela AWS em um cronograma fixo, política de chave não editável |
| **Chaves gerenciadas pelo cliente** | Você | Você controla a política de chave, a rotação, ativar e desativar, aliases e exclusão. Pequeno custo mensal mais cobrança por requisição |

Tipos de chave: **simétrica** (AES-256-GCM, o padrão, usada pela maioria dos serviços, uma chave para criptografar e descriptografar) e **assimétrica** (pares de chaves RSA ou de curva elíptica para assinar e verificar, ou para criptografar fora da AWS, em que a chave pública pode ser baixada). As chaves também podem ser chaves **HMAC**. Você se refere a uma chave pelo ARN, pelo id da chave ou por um **alias** (`alias/app-data`), e um alias permite trocar a chave subjacente sem mudar o código.

### Criptografia direta e o limite de 4 KB

Para uma **chave simétrica do KMS**, a operação `Encrypt` aceita até **4.096 bytes** de texto simples. Chaves assimétricas têm limites diferentes conforme o tipo de chave e o algoritmo. Para dados maiores, escolha uma abordagem adequada de criptografia no cliente ou no serviço. Criptografia de envelope com `GenerateDataKey` é um padrão comum, e serviços da AWS como o S3 podem fazer criptografia no servidor.

### Criptografia de envelope

A **criptografia de envelope** criptografa os seus dados com uma **chave de dados** (data key) e depois criptografa essa chave de dados com uma chave do KMS. Passos:

1. Chame `GenerateDataKey` com o id da chave do KMS. O KMS devolve a chave de dados **duas vezes**: uma cópia em **texto puro** e uma cópia **criptografada sob a chave do KMS**.
2. Criptografe os seus dados localmente com a chave de dados em texto puro (por exemplo AES-256).
3. **Descarte** a chave em texto puro da memória. Guarde a **chave de dados criptografada** junto com o texto cifrado.
4. Para descriptografar: envie a chave de dados criptografada ao `Decrypt`, receba a chave em texto puro e descriptografe os dados localmente.

Por que isso importa: os dados grandes nunca trafegam até o KMS, o desempenho é bom, cada objeto pode ter a sua própria chave, e só a chave pequena é protegida pelo KMS. Os serviços da AWS fazem isso por você (SSE-KMS do S3, EBS, RDS, DynamoDB). O **AWS Encryption SDK** e o AWS Database Encryption SDK implementam isso na sua aplicação. O `GenerateDataKeyWithoutPlaintext` devolve apenas a cópia criptografada, para chaves que você vai precisar mais tarde.

### Políticas de chave e controle de acesso

Cada chave do KMS tem exatamente uma **política de chave**, uma política baseada em recurso. O acesso a uma chave do KMS é controlado **principalmente pela política de chave**. Políticas do IAM só podem conceder permissões do KMS **se a política de chave permitir**, normalmente por meio de uma instrução que dá acesso ao principal root da conta (isso faz as políticas do IAM terem efeito). Uma instrução com os principais específicos é a abordagem mais restritiva. Por isso, um papel com `kms:Decrypt` na sua política do IAM ainda falha com `AccessDeniedException` se a política de chave não permitir a conta ou o papel usar políticas do IAM, ou não citar esse papel. A separação de funções típica: os administradores de chaves (criar, rotacionar, desativar) são diferentes dos usuários de chaves (`Encrypt`, `Decrypt`, `GenerateDataKey`).

As **concessões** (grants) são uma forma programática, temporária e restrita de delegar o uso de uma chave a um principal (serviços da AWS usam concessões, por exemplo o EBS ao anexar um volume criptografado). Uma concessão pode ser aposentada ou revogada.

**Chaves de condição** como `kms:ViaService` (a chave só pode ser usada por meio de um determinado serviço, como o S3 em uma região) e `kms:EncryptionContext:*` restringem o uso.

### Contexto de criptografia

Um **contexto de criptografia** é um conjunto de pares chave-valor não secretos que você passa no `Encrypt` e no `Decrypt`. Ele fica vinculado criptograficamente ao texto cifrado (como dado adicional autenticado), então a descriptografia falha a menos que o **mesmo** contexto seja fornecido. Ele aparece nos logs do CloudTrail e pode ser usado em condições de política. Use-o para amarrar o texto cifrado à sua finalidade, por exemplo `{"tenant":"acme","table":"patients"}`, de modo que um texto cifrado copiado de um registro ou de um tenant não possa ser descriptografado para outro.

### Rotação, desativação e exclusão

- A **rotação automática** de uma chave simétrica gerenciada pelo cliente cria novo material de chave em um cronograma (o período de rotação, um ano por padrão e configurável), mantendo o mesmo id e o mesmo ARN da chave. O material antigo é mantido para descriptografar dados antigos, então você **não** recriptografa nada. A **rotação sob demanda** também está disponível. As chaves gerenciadas pela AWS rotacionam automaticamente, no cronograma da AWS.
- Chaves assimétricas, chaves HMAC e chaves com material importado não suportam rotação automática.
- **Desativar** uma chave bloqueia o uso imediatamente e pode ser revertido. A **exclusão** é agendada com um período de espera de 7 a 30 dias e, depois disso, é irreversível, então todos os dados sob essa chave se tornam ilegíveis. Desative primeiro.

### Chaves multirregionais

As chaves multirregionais têm o mesmo id e o mesmo material em várias regiões, então dados criptografados em uma região podem ser descriptografados em outra (tabelas globais, recuperação de desastres). Elas são gerenciadas como chaves primárias e réplicas.

### Certificados para endpoints de aplicações

O AWS Certificate Manager (ACM) solicita, armazena e renova certificados públicos ou privados para serviços integrados da AWS. Um certificado público do ACM é regional. Para o CloudFront, solicite-o ou importe-o na região Leste dos EUA (Norte da Virgínia). Use o AWS Private CA quando a organização precisar de certificados X.509 privados, por exemplo, para serviços internos ou identidade de dispositivos. Antes da solicitação, identifique o serviço e a região do endpoint e confira se os nomes do certificado correspondem aos nomes do endpoint.

- Endpoint público -> certificado público do ACM -> serviço integrado da AWS
- Serviço interno ou dispositivo -> AWS Private CA -> certificado X.509 privado

- **Limitação de taxa em chamadas diretas de alto volume ao KMS.** Guarde as chaves de dados em cache, ou use Bucket Keys do S3 para SSE-KMS, para reduzir o volume de requisições.

### Gerar e proteger chaves SSH de desenvolvimento

Para uma conexão de desenvolvimento, gere o par de chaves localmente e compartilhe somente a chave pública. Trate a chave privada como uma credencial. Não a envie ao repositório, a tickets nem ao código da aplicação. O EC2 armazena a chave pública em uma instância Linux na inicialização; a AWS não guarda a chave privada e não é possível recuperá-la se for perdida. Para acesso gerenciado, compare os pares de chaves SSH com o Systems Manager Session Manager.

```bash
ssh-keygen -t ed25519 -f ./dev-test-key
```

### Escolher criptografia no cliente ou no serviço

Na criptografia no servidor, o Amazon S3 recebe o objeto e o criptografa no destino antes de gravá-lo. O serviço descriptografa em uma leitura autorizada. SSE-S3 é o padrão para novos objetos; SSE-KMS acrescenta controles de política de chave do KMS e IAM. Escolha quando o tratamento de objetos e os controles de acesso do S3 atendem à política de dados. Na criptografia no cliente, a aplicação criptografa os dados antes de enviá-los ao S3. O S3 recebe texto cifrado e não realiza essa criptografia ou descriptografia. Escolha quando a aplicação precisa controlar a criptografia antes do envio e pode proteger o fluxo da chave do cliente. O S3 Encryption Client pode criptografar e descriptografar objetos durante PutObject e GetObject. É possível combinar as abordagens.

### Criptografar dados em trânsito

A criptografia em repouso não protege uma solicitação enviada por uma conexão sem criptografia. O AWS KMS exige TLS 1.2 e recomenda TLS 1.3. Para o S3, envie dados por HTTPS, que protege a conexão com TLS. Uma política de bucket pode negar solicitações quando a condição `aws:SecureTransport` é false. Use HTTPS/TLS tanto no upload quanto no download e trate essa proteção separadamente de SSE-KMS ou da criptografia no cliente.

```oca-lab
{
  "id": "dva3-l-2-2-kms-policy",
  "type": "policy",
  "title": "Controle de acesso a chaves KMS e criptografia de envelope",
  "prompt": "Configure as regras mínimas para app_role gerar chaves de dados e descriptografar, negando o agendamento de exclusão da chave.",
  "trademark": "Simulação no navegador baseada na documentação oficial da AWS. Amazon Web Services e AWS são marcas comerciais da Amazon.com, Inc. ou de suas afiliadas. A OpenCert Academy não tem vínculo com a AWS.",
  "rules": [
    {
      "id": "allow-app-gen-datakey",
      "effect": "ALLOW",
      "subject": "app_role",
      "action": "kms:GenerateDataKey",
      "resource": "arn:aws:kms:us-east-1:111122223333:key/orders-cmk",
      "enabled": true
    },
    {
      "id": "allow-app-decrypt",
      "effect": "ALLOW",
      "subject": "app_role",
      "action": "kms:Decrypt",
      "resource": "arn:aws:kms:us-east-1:111122223333:key/orders-cmk",
      "enabled": false
    },
    {
      "id": "deny-app-schedule-delete",
      "effect": "DENY",
      "subject": "app_role",
      "action": "kms:ScheduleKeyDeletion",
      "resource": "arn:aws:kms:us-east-1:111122223333:key/orders-cmk",
      "enabled": false
    }
  ],
  "requests": [
    {
      "label": "app_role chama kms:GenerateDataKey",
      "subject": "app_role",
      "action": "kms:GenerateDataKey",
      "resource": "arn:aws:kms:us-east-1:111122223333:key/orders-cmk",
      "expect": "ALLOW",
      "explain": "Gerar chaves de dados viabiliza a criptografia de envelope local."
    },
    {
      "label": "app_role chama kms:Decrypt",
      "subject": "app_role",
      "action": "kms:Decrypt",
      "resource": "arn:aws:kms:us-east-1:111122223333:key/orders-cmk",
      "expect": "ALLOW",
      "explain": "Ative allow-app-decrypt para a aplicação abrir chaves de dados."
    },
    {
      "label": "app_role tenta kms:ScheduleKeyDeletion",
      "subject": "app_role",
      "action": "kms:ScheduleKeyDeletion",
      "resource": "arn:aws:kms:us-east-1:111122223333:key/orders-cmk",
      "expect": "DENY",
      "explain": "Roles de aplicação nunca devem agendar exclusão da chave."
    }
  ]
}
```

## Separar geração de chaves de dados de permissões administrativas da chave

Crie uma chave gerenciada pelo cliente e um alias, depois use-os com a CLI v2:

```bash
KEY=$(aws kms create-key --description "patient docs" \
  --query KeyMetadata.KeyId --output text)
aws kms create-alias --alias-name alias/patient-docs --target-key-id "$KEY"
aws kms enable-key-rotation --key-id "$KEY"

# small secret, direct encrypt (max 4,096 bytes)
aws kms encrypt --key-id alias/patient-docs \
  --plaintext fileb://token.txt \
  --encryption-context tenant=acme \
  --query CiphertextBlob --output text | base64 --decode > token.enc
```

Criptografia de envelope para um arquivo grande em Python, usando a biblioteca `cryptography` para o passo local em AES:

```python
import os, boto3
from cryptography.hazmat.primitives.ciphers.aead import AESGCM

kms = boto3.client("kms")
ctx = {"tenant": "acme", "doc": "contract-7"}

# encrypt
dk = kms.generate_data_key(KeyId="alias/patient-docs", KeySpec="AES_256",
                           EncryptionContext=ctx)
nonce = os.urandom(12)
ciphertext = AESGCM(dk["Plaintext"]).encrypt(nonce, open("big.pdf", "rb").read(), None)
blob = {"edk": dk["CiphertextBlob"], "nonce": nonce, "data": ciphertext}
del dk["Plaintext"]                                   # drop the plaintext key

# decrypt
key = kms.decrypt(CiphertextBlob=blob["edk"], EncryptionContext=ctx)["Plaintext"]
plain = AESGCM(key).decrypt(blob["nonce"], blob["data"], None)
```

Se a segunda chamada de `decrypt` usar um `EncryptionContext` diferente, o KMS a recusa com `InvalidCiphertextException`. A instrução da política de chave para o papel da aplicação, limitada ao uso pelo S3:

```json
{
  "Sid": "AllowAppUse",
  "Effect": "Allow",
  "Principal": {"AWS": "arn:aws:iam::111122223333:role/patient-api"},
  "Action": ["kms:Decrypt", "kms:GenerateDataKey"],
  "Resource": "*",
  "Condition": {"StringEquals": {"kms:ViaService": "s3.eu-west-1.amazonaws.com"}}
}
```

As respostas para o auditor: quem pode descriptografar fica visível na política de chave somada ao IAM, cada chamada é registrada no CloudTrail com o principal e o contexto de criptografia, e a rotação altera apenas o material da chave, então nada é recriptografado.

:::predict Como a criptografia de envelope protege um arquivo de 50 MB usando AWS KMS?
O KMS gera uma chave de dados, o app criptografa o arquivo localmente, salva a chave criptografada junto ao dado e descarta a chave em texto claro.
:::

:::warning Evitar enviar cargas maiores que 4 KB diretamente para KMS Encrypt
- **Tratar o limite de 4.096 bytes como universal.** Ele se aplica a chaves simétricas do KMS. Confira o limite documentado para cada chave e algoritmo assimétrico. Para objetos grandes, escolha criptografia no serviço ou uma biblioteca de criptografia da aplicação. Criptografia de envelope com `GenerateDataKey` é uma opção.
- **Manter a chave de dados em texto puro.** Use-a e depois descarte-a. Guarde apenas a chave criptografada.
- **O IAM permite, mas a política de chave não.** O KMS avalia primeiro a política de chave. Adicione o principal ou a instrução do root.
- **Excluir uma chave que ainda protege dados.** Os dados ficam irrecuperáveis. Desative primeiro, espere e só então exclua.
- **Contexto de criptografia diferente na descriptografia.** Falha por design. Guarde ou reconstrua o mesmo contexto.
- **Esperar que a rotação recriptografe os dados.** Não recriptografa. O material antigo continua disponível para descriptografia.
:::

:::exam-lens Avaliar políticas de chave KMS junto com políticas IAM
- Escolha entre chaves de propriedade da AWS, gerenciadas pela AWS e gerenciadas pelo cliente, a partir das necessidades de controle e de auditoria.
- Explique a criptografia de envelope e identifique quando `GenerateDataKey` é uma opção adequada para chaves de dados gerenciadas pela aplicação.
- Diagnostique `AccessDeniedException` entre a política do IAM e a política de chave.
- Use o contexto de criptografia para amarrar o texto cifrado a uma finalidade, e aplique rotação, desativação e exclusão agendada corretamente.
- Use `kms:ViaService` e concessões para limitar o uso de chaves.

Pontos principais:

- O KMS mantém o material da chave dentro do serviço. Chaves gerenciadas pelo cliente dão o maior controle.
- O `Encrypt` lida com até 4.096 bytes. Dados maiores usam criptografia de envelope com uma chave de dados.
- A política de chave é o controle de acesso principal e precisa permitir o acesso baseado em IAM quando ele for usado.
- O contexto de criptografia adiciona metadados autenticados e registrados, que precisam coincidir na descriptografia.
- A rotação mantém o id da chave e o material antigo. A exclusão tem período de espera de 7 a 30 dias.
:::
