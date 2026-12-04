---
id: dva-l-2.2
exam: dva-c02
lang: pt-br
title: "AWS KMS: chaves, criptografia de envelope e políticas de chave"
summary: "Tipos de chave do KMS, políticas de chave e concessões (grants), as chamadas Encrypt e GenerateDataKey, criptografia de envelope, contexto de criptografia e rotação."
---

## Cenário

Uma aplicação de saúde guarda documentos de pacientes no S3 e alguns tokens pequenos no DynamoDB. O auditor faz três perguntas: quem pode descriptografar estes dados, dá para provar que cada descriptografia foi feita por um serviço autorizado, e o que acontece quando uma chave é rotacionada? Um desenvolvedor tentou criptografar um arquivo de 2 MB chamando diretamente a API `Encrypt` do KMS e recebeu um erro. Você vai aprender como funcionam as chaves do KMS, por que dados grandes precisam de criptografia de envelope e como as políticas de chave decidem o acesso.

## O que você precisa saber

### Chaves do KMS

O AWS Key Management Service (KMS) cria e controla chaves criptográficas. O principal recurso é a **chave do KMS** (antes chamada de customer master key, CMK). O material da chave nunca sai do KMS sem criptografia: você envia os dados ao KMS para criptografá-los ou descriptografá-los, e o KMS verifica as permissões e registra a chamada no CloudTrail.

| Tipo | Quem gerencia | Observações |
|---|---|---|
| **Chaves de propriedade da AWS** | A AWS, compartilhadas entre contas | Invisíveis para você, gratuitas, sem controle de auditoria |
| **Chaves gerenciadas pela AWS** (`aws/s3`, `aws/dynamodb`) | A AWS, na sua conta | Criadas por um serviço quando você usa criptografia pela primeira vez, rotacionadas pela AWS em um cronograma fixo, política de chave não editável |
| **Chaves gerenciadas pelo cliente** | Você | Você controla a política de chave, a rotação, ativar e desativar, aliases e exclusão. Pequeno custo mensal mais cobrança por requisição |

Tipos de chave: **simétrica** (AES-256-GCM, o padrão, usada pela maioria dos serviços, uma chave para criptografar e descriptografar) e **assimétrica** (pares de chaves RSA ou de curva elíptica para assinar e verificar, ou para criptografar fora da AWS, em que a chave pública pode ser baixada). As chaves também podem ser chaves **HMAC**. Você se refere a uma chave pelo ARN, pelo id da chave ou por um **alias** (`alias/app-data`), e um alias permite trocar a chave subjacente sem mudar o código.

### Criptografia direta e o limite de 4 KB

O `kms:Encrypt` criptografa até **4.096 bytes** de texto puro diretamente. Isso cabe em uma senha ou em um token pequeno, não em um documento. Para dados maiores você usa a criptografia de envelope.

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

## Como funciona na prática

Crie uma chave gerenciada pelo cliente e um alias, depois use-os com a CLI v2:

```bash
KEY=$(aws kms create-key --description "patient docs" \
  --query KeyMetadata.KeyId --output text)
aws kms create-alias --alias-name alias/patient-docs --target-key-id "$KEY"
aws kms enable-key-rotation --key-id "$KEY"

# segredo pequeno, criptografia direta (máximo de 4.096 bytes)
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

# criptografar
dk = kms.generate_data_key(KeyId="alias/patient-docs", KeySpec="AES_256",
                           EncryptionContext=ctx)
nonce = os.urandom(12)
ciphertext = AESGCM(dk["Plaintext"]).encrypt(nonce, open("big.pdf", "rb").read(), None)
blob = {"edk": dk["CiphertextBlob"], "nonce": nonce, "data": ciphertext}
del dk["Plaintext"]                                   # descarta a chave em texto puro

# descriptografar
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

## Armadilhas comuns

- **Chamar `Encrypt` em cargas grandes.** O limite é de 4.096 bytes. Use `GenerateDataKey` e criptografia de envelope.
- **Manter a chave de dados em texto puro.** Use-a e depois descarte-a. Guarde apenas a chave criptografada.
- **O IAM permite, mas a política de chave não.** O KMS avalia primeiro a política de chave. Adicione o principal ou a instrução do root.
- **Excluir uma chave que ainda protege dados.** Os dados ficam irrecuperáveis. Desative primeiro, espere e só então exclua.
- **Contexto de criptografia diferente na descriptografia.** Falha por design. Guarde ou reconstrua o mesmo contexto.
- **Esperar que a rotação recriptografe os dados.** Não recriptografa. O material antigo continua disponível para descriptografia.
- **Limitação de taxa em chamadas diretas de alto volume ao KMS.** Guarde as chaves de dados em cache, ou use Bucket Keys do S3 para SSE-KMS, para reduzir o volume de requisições.

## Foco do exame

- Escolha entre chaves de propriedade da AWS, gerenciadas pela AWS e gerenciadas pelo cliente, a partir das necessidades de controle e de auditoria.
- Explique a criptografia de envelope e identifique quando o `GenerateDataKey` é obrigatório (dados acima de 4 KB).
- Diagnostique `AccessDeniedException` entre a política do IAM e a política de chave.
- Use o contexto de criptografia para amarrar o texto cifrado a uma finalidade, e aplique rotação, desativação e exclusão agendada corretamente.
- Use `kms:ViaService` e concessões para limitar o uso de chaves.

## Resumo

- O KMS mantém o material da chave dentro do serviço. Chaves gerenciadas pelo cliente dão o maior controle.
- O `Encrypt` lida com até 4.096 bytes. Dados maiores usam criptografia de envelope com uma chave de dados.
- A política de chave é o controle de acesso principal e precisa permitir o acesso baseado em IAM quando ele for usado.
- O contexto de criptografia adiciona metadados autenticados e registrados, que precisam coincidir na descriptografia.
- A rotação mantém o id da chave e o material antigo. A exclusão tem período de espera de 7 a 30 dias.
