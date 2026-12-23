---
id: dva3-l-2.2
exam: dva-c03
exam_version: DVA-C03, in use beginning 2026-12-01
objective_ids:
- dva3-2.2
lang: es
title: 'AWS KMS: claves, cifrado de sobre y políticas de clave'
summary: Tipos de clave de KMS, políticas de clave y concesiones (grants), las llamadas Encrypt y GenerateDataKey, el cifrado de sobre, el contexto de cifrado y la rotación.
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

:::brief El descifrado falla porque la política de clave omite el rol de la aplicación
Una aplicación de tecnología sanitaria guarda documentos de pacientes en S3 y algunos tokens pequeños en DynamoDB. El auditor hace tres preguntas: quién puede descifrar estos datos, si puede demostrar que cada descifrado lo hizo un servicio autorizado y qué ocurre cuando se rota una clave. Un desarrollador intentó cifrar un archivo de 2 MB llamando directamente a la API `Encrypt` de KMS y recibió un error. Aprenderá cómo funcionan las claves de KMS, por qué los datos grandes necesitan cifrado de sobre y cómo las políticas de clave deciden quién tiene acceso.
:::

## Usar claves AWS KMS, cifrado de sobre y políticas de clave

### Claves de KMS

AWS Key Management Service (KMS) crea y controla claves criptográficas. El recurso principal es la **clave de KMS** (antes llamada customer master key, CMK). El material de la clave nunca sale de KMS sin cifrar: envía los datos a KMS para cifrarlos o descifrarlos, y KMS comprueba los permisos y registra la llamada en CloudTrail.

| Tipo | Quién la gestiona | Notas |
|---|---|---|
| **Claves propiedad de AWS** | AWS, compartidas entre cuentas | Invisibles para usted, sin coste, sin control de auditoría |
| **Claves administradas por AWS** (`aws/s3`, `aws/dynamodb`) | AWS, en su cuenta | Las crea un servicio la primera vez que usa el cifrado, AWS las rota según un calendario fijo y su política de clave no se puede editar |
| **Claves administradas por el cliente** | Usted | Controla la política de clave, la rotación, la habilitación y deshabilitación, los alias y la eliminación. Pequeño coste mensual más cargos por solicitud |

Tipos de clave: **simétricas** (AES-256-GCM, la opción por defecto, usada por la mayoría de servicios, una única clave para cifrar y descifrar) y **asimétricas** (pares de claves RSA o de curva elíptica para firmar y verificar, o para cifrar fuera de AWS, donde la clave pública puede descargarse). Las claves también pueden ser claves **HMAC**. Se hace referencia a una clave mediante su ARN, su id de clave o un **alias** (`alias/app-data`), y un alias permite cambiar la clave subyacente sin modificar el código.

### Cifrado directo y el límite de 4 KB

Para una **clave simétrica de KMS**, la operación `Encrypt` acepta hasta **4.096 bytes** de texto plano. Las claves asimétricas tienen límites distintos según el tipo de clave y el algoritmo. Para datos mayores, elija un método adecuado de cifrado del lado del cliente o del servicio. El cifrado de sobre con `GenerateDataKey` es un patrón común; servicios de AWS como S3 también pueden aplicar cifrado del lado del servidor.

### Cifrado de sobre

El **cifrado de sobre** (envelope encryption) cifra sus datos con una **clave de datos** y después cifra esa clave de datos con una clave de KMS. Pasos:

1. Llame a `GenerateDataKey` con el id de la clave de KMS. KMS devuelve la clave de datos **dos veces**: una copia **en texto plano** y una copia **cifrada con la clave de KMS**.
2. Cifre sus datos localmente con la clave de datos en texto plano (por ejemplo, AES-256).
3. **Descarte** de la memoria la clave en texto plano. Guarde la **clave de datos cifrada** junto al texto cifrado.
4. Para descifrar: envíe la clave de datos cifrada a `Decrypt`, reciba la clave en texto plano y descifre los datos localmente.

Por qué importa: los datos grandes nunca viajan a KMS, el rendimiento es bueno, cada objeto puede tener su propia clave y solo la clave pequeña queda protegida por KMS. Los servicios de AWS lo hacen por usted (S3 SSE-KMS, EBS, RDS, DynamoDB). El **AWS Encryption SDK** y el AWS Database Encryption SDK lo implementan en su aplicación. `GenerateDataKeyWithoutPlaintext` devuelve solo la copia cifrada, para claves que va a necesitar más adelante.

### Políticas de clave y control de acceso

Cada clave de KMS tiene exactamente una **política de clave**, que es una política basada en recursos. El acceso a una clave de KMS se controla **principalmente mediante la política de clave**. Las políticas de IAM solo pueden conceder permisos de KMS **si la política de clave lo permite**, normalmente mediante una instrucción que da acceso al principal raíz de la cuenta (así las políticas de IAM pueden surtir efecto). Una instrucción con principales concretos es el enfoque más estricto. Por tanto, un rol con `kms:Decrypt` en su política de IAM sigue fallando con `AccessDeniedException` si la política de clave no permite a la cuenta o al rol usar las políticas de IAM, o no lo nombra. Una separación de funciones habitual distingue a los administradores de claves (crear, rotar, deshabilitar) de los usuarios de claves (`Encrypt`, `Decrypt`, `GenerateDataKey`).

Las **concesiones** (grants) son una forma programática, temporal y acotada de delegar el uso de una clave en un principal (los servicios de AWS usan concesiones, por ejemplo EBS al adjuntar un volumen cifrado). Una concesión puede retirarse o revocarse.

Las **claves de condición** como `kms:ViaService` (la clave solo puede usarse a través de un servicio determinado, como S3 en una Región) y `kms:EncryptionContext:*` restringen el uso.

### Contexto de cifrado

Un **contexto de cifrado** es un conjunto de pares clave-valor no secretos que pasa en `Encrypt` y `Decrypt`. Queda vinculado criptográficamente al texto cifrado (como datos adicionales autenticados), de modo que el descifrado falla si no se proporciona **el mismo** contexto. Aparece en los registros de CloudTrail y puede usarse en condiciones de política. Úselo para atar el texto cifrado a su finalidad, por ejemplo `{"tenant":"acme","table":"patients"}`, de forma que un texto cifrado copiado de un registro o de un inquilino distinto no pueda descifrarse para otro.

### Rotación, deshabilitación y eliminación

- La **rotación automática** de una clave simétrica administrada por el cliente crea nuevo material de clave según un calendario (el periodo de rotación, un año por defecto y configurable) manteniendo el mismo id y el mismo ARN de clave. El material antiguo se conserva para descifrar datos antiguos, así que **no** hay que volver a cifrar. También está disponible la **rotación bajo demanda**. Las claves administradas por AWS rotan automáticamente según el calendario de AWS.
- Las claves asimétricas, las claves HMAC y las claves con material importado no admiten rotación automática.
- **Deshabilitar** una clave bloquea su uso de inmediato y es reversible. La **eliminación** se programa con un periodo de espera de 7 a 30 días y, transcurrido ese plazo, es irreversible, de modo que todos los datos cifrados con esa clave quedan ilegibles. Deshabilite primero.

### Claves multi-Región

Las claves multi-Región tienen el mismo id y el mismo material en varias Regiones, así que los datos cifrados en una Región pueden descifrarse en otra (tablas globales, recuperación ante desastres). Se gestionan como claves primarias y réplicas.

### Certificados para endpoints de aplicaciones

AWS Certificate Manager (ACM) solicita, almacena y renueva certificados públicos o privados para servicios de AWS integrados. Un certificado público de ACM es regional. Para CloudFront, solicítelo o impórtelo en US East (N. Virginia). Use AWS Private CA cuando la organización necesite certificados X.509 privados, por ejemplo, para servicios internos o identidad de dispositivos. Antes de solicitarlo, el desarrollador identifica el servicio del endpoint y la región, y verifica que los nombres del certificado coincidan con los del endpoint.

- Endpoint público -> certificado público de ACM -> servicio de AWS integrado
- Servicio interno o dispositivo -> AWS Private CA -> certificado X.509 privado

- **Limitación de tasa por un volumen alto de llamadas directas a KMS.** Guarda en caché las claves de datos o usa las Bucket Keys de S3 para SSE-KMS para reducir el número de solicitudes.

### Generar y proteger claves SSH de desarrollo

Para una conexión de desarrollo, genere el par de claves localmente y comparta solo la clave pública. Trate la clave privada como una credencial. No la incluya en el repositorio, en tickets ni en el código de la aplicación. EC2 guarda la clave pública en una instancia Linux al iniciarla; AWS no conserva la clave privada, por lo que no se puede recuperar si se pierde. Para acceso administrado, compare los pares de claves SSH con Systems Manager Session Manager.

```bash
ssh-keygen -t ed25519 -f ./dev-test-key
```

### Elegir cifrado del lado del cliente o del servicio

Con el cifrado del lado del servidor, Amazon S3 recibe el objeto y lo cifra en el destino antes de guardarlo. El servicio lo descifra al leerlo con autorización. SSE-S3 es el valor predeterminado para objetos nuevos; SSE-KMS añade controles de política de clave de KMS e IAM. Elíjalo cuando el manejo de objetos de S3 y sus controles de acceso cumplan la política de datos. Con cifrado del lado del cliente, la aplicación cifra los datos antes de enviarlos a S3. S3 recibe texto cifrado y no realiza ese cifrado ni descifrado. Elíjalo si la aplicación debe controlar el cifrado antes de la carga y puede proteger las claves del cliente. El S3 Encryption Client puede cifrar y descifrar objetos durante PutObject y GetObject. Es posible combinar ambos enfoques.

### Cifrar datos en tránsito

El cifrado en reposo no protege una solicitud enviada por una conexión sin cifrar. AWS KMS requiere TLS 1.2 y recomienda TLS 1.3. Para S3, envíe los datos mediante HTTPS, que protege la conexión con TLS. Una política del bucket puede denegar solicitudes cuando la condición `aws:SecureTransport` es false. Use HTTPS/TLS tanto para cargar como para descargar, y trate esta protección por separado de SSE-KMS y del cifrado del lado del cliente.

```oca-lab
{
  "id": "dva3-l-2-2-kms-policy",
  "type": "policy",
  "title": "Control de acceso a claves KMS y cifrado de sobre",
  "prompt": "Configure las reglas mínimas para que app_role genere claves de datos y descifre, denegando la programación de borrado de la clave.",
  "trademark": "Simulación en navegador basada en la documentación oficial de AWS. Amazon Web Services y AWS son marcas comerciales de Amazon.com, Inc. o sus afiliadas. OpenCert Academy no está afiliada a AWS.",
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
      "label": "app_role llama a kms:GenerateDataKey",
      "subject": "app_role",
      "action": "kms:GenerateDataKey",
      "resource": "arn:aws:kms:us-east-1:111122223333:key/orders-cmk",
      "expect": "ALLOW",
      "explain": "Generar claves de datos habilita el cifrado de sobre local."
    },
    {
      "label": "app_role llama a kms:Decrypt",
      "subject": "app_role",
      "action": "kms:Decrypt",
      "resource": "arn:aws:kms:us-east-1:111122223333:key/orders-cmk",
      "expect": "ALLOW",
      "explain": "Active allow-app-decrypt para que la app descifre claves de datos."
    },
    {
      "label": "app_role intenta kms:ScheduleKeyDeletion",
      "subject": "app_role",
      "action": "kms:ScheduleKeyDeletion",
      "resource": "arn:aws:kms:us-east-1:111122223333:key/orders-cmk",
      "expect": "DENY",
      "explain": "Los roles de aplicación nunca deben programar el borrado de su clave."
    }
  ]
}
```

## Separar la generación de claves de datos de la administración de claves

Cree una clave administrada por el cliente y un alias, y después úsela con la CLI v2:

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

Cifrado de sobre para un archivo grande en Python, usando `cryptography` para el paso AES local:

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

Si la segunda llamada a `decrypt` usa un `EncryptionContext` distinto, KMS la rechaza con `InvalidCiphertextException`. La instrucción de la política de clave para el rol de la aplicación, limitada al uso con S3, es:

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

Las respuestas para el auditor son estas: quién puede descifrar se ve en la política de clave junto con IAM, cada llamada queda registrada en CloudTrail con el principal y el contexto de cifrado, y la rotación solo cambia el material de la clave, así que no hay nada que volver a cifrar.

:::predict ¿Cómo cifra AWS KMS un archivo de 50 MB mediante cifrado de sobre (envelope encryption)?
KMS genera una clave de datos, la aplicación cifra el archivo localmente con ella, almacena la clave cifrada junto al texto cifrado y descarta la clave en texto claro.
:::

:::warning Evitar pasar cargas mayores de 4 KB directamente a KMS Encrypt
- **Tratar el límite de 4.096 bytes como universal.** Se aplica a claves simétricas de KMS. Compruebe el límite documentado para cada clave y algoritmo asimétrico. Para objetos grandes, elija cifrado del servicio o una biblioteca de cifrado de aplicaciones. El cifrado de sobre con `GenerateDataKey` es una opción.
- **Conservar la clave de datos en texto plano.** Úsela y descártela. Guarde solo la clave cifrada.
- **IAM lo permite, pero la política de clave no.** KMS evalúa primero la política de clave. Añada el principal o la instrucción de la cuenta raíz.
- **Eliminar una clave que todavía protege datos.** Los datos quedan irrecuperables. Deshabilite primero, espere y después elimine.
- **Usar un contexto de cifrado distinto al descifrar.** Falla por diseño. Guarde o reconstruya el mismo contexto.
- **Esperar que la rotación vuelva a cifrar los datos.** No lo hace. El material antiguo sigue disponible para descifrar.
:::

:::exam-lens Evaluar políticas de clave KMS junto con políticas IAM
- Elija entre claves propiedad de AWS, administradas por AWS y administradas por el cliente según las necesidades de control y auditoría.
- Explique el cifrado de sobre y cuándo `GenerateDataKey` es una opción adecuada para claves de datos administradas por la aplicación.
- Diagnostique un `AccessDeniedException` entre la política de IAM y la política de clave.
- Use el contexto de cifrado para vincular el texto cifrado a una finalidad, y aplique correctamente la rotación, la deshabilitación y la eliminación programada.
- Use `kms:ViaService` y las concesiones para limitar el uso de la clave.

Puntos clave:

- KMS mantiene el material de las claves dentro del servicio. Las claves administradas por el cliente ofrecen el máximo control.
- Para claves simétricas de KMS, `Encrypt` admite hasta 4.096 bytes. Para objetos más grandes, elija un diseño adecuado, como cifrado del lado del servicio o cifrado de sobre administrado por la aplicación.
- La política de clave es el control de acceso principal y debe permitir el acceso basado en IAM cuando se use.
- El contexto de cifrado añade metadatos autenticados y registrados que deben coincidir al descifrar.
- La rotación conserva el id de la clave y el material antiguo. La eliminación tiene un periodo de espera de 7 a 30 días.
:::
